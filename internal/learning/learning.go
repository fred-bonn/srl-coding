// Package learning runs the daily loop: the current lesson, the queue of
// due topics, and the attempt lifecycle. Test users live on a per-user
// clock offset that jumps a day at each breakpoint; real users wait for
// the calendar. All timestamps are recorded in user time.
package learning

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/fred-bonn/srlcode/internal/challenge"
	"github.com/fred-bonn/srlcode/internal/database"
	"github.com/fred-bonn/srlcode/internal/runner"
	"github.com/fred-bonn/srlcode/internal/srs"
)

var (
	ErrNotAssigned            = errors.New("challenge is not part of today's work")
	ErrNotFound               = errors.New("not found")
	ErrAttemptClosed          = errors.New("attempt already completed")
	ErrLessonAlreadyDoneToday = errors.New("lesson already completed today")
	ErrCurriculumDone         = errors.New("all lessons completed")
)

type Service struct {
	db     database.Querier
	sched  srs.Scheduler
	picker *challenge.Picker
	run    runner.Runner
	isTest func(uuid.UUID) bool
	now    func() time.Time

	mu     sync.Mutex
	offset map[uuid.UUID]int
}

func New(db database.Querier, sched srs.Scheduler, picker *challenge.Picker, run runner.Runner, isTest func(uuid.UUID) bool) *Service {
	return &Service{
		db:     db,
		sched:  sched,
		picker: picker,
		run:    run,
		isTest: isTest,
		now:    time.Now,
		offset: map[uuid.UUID]int{},
	}
}

type LessonView struct {
	ID          string `json:"id"`
	Number      int    `json:"number"`
	Content     string `json:"content"`
	Assignment  string `json:"assignment"`
	ChallengeID string `json:"challenge_id"`
}

type QueueItem struct {
	TopicID string `json:"topic_id"`
	Name    string `json:"name"`
}

type AttemptView struct {
	ID            string `json:"id"`
	ChallengeID   string `json:"challenge_id"`
	Assignment    string `json:"assignment"`
	Code          string `json:"code"`
	LessonContent string `json:"lesson_content"`
}

type TodayView struct {
	Lesson       *LessonView   `json:"lesson"`
	Queue        []QueueItem   `json:"queue"`
	OpenAttempts []AttemptView `json:"open_attempts"`
	DoneForToday bool          `json:"done_for_today"`
}

func (s *Service) userNow(userID uuid.UUID) time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.now().Add(time.Duration(s.offset[userID]) * 24 * time.Hour)
}

func (s *Service) advanceDay(userID uuid.UUID) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.offset[userID]++
}

func dayStart(t time.Time) time.Time {
	year, month, day := t.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, t.Location())
}

func endOfDay(t time.Time) time.Time {
	return dayStart(t).AddDate(0, 0, 1)
}

// maxJumps bounds the test-user day search: over a year of days, so any
// reachable review day is found, while a user without any topics cannot
// loop forever.
const maxJumps = 400

func (s *Service) Today(ctx context.Context, userID uuid.UUID) (TodayView, error) {
	for jumps := 0; ; jumps++ {
		now := s.userNow(userID)
		view, work, err := s.today(ctx, userID, now)
		if err != nil {
			return TodayView{}, err
		}
		view.DoneForToday = !work
		if work || !s.isTest(userID) || jumps >= maxJumps {
			return view, nil
		}
		// Breakpoint reached: the test user jumps to the next day.
		s.advanceDay(userID)
	}
}

func (s *Service) today(ctx context.Context, userID uuid.UUID, now time.Time) (TodayView, bool, error) {
	lesson, lessonErr := s.db.GetCurrentLesson(ctx, userID)
	if lessonErr != nil && !errors.Is(lessonErr, sql.ErrNoRows) {
		return TodayView{}, false, fmt.Errorf("loading current lesson: %w", lessonErr)
	}
	completedToday, err := s.db.HasCompletedLessonToday(ctx, database.HasCompletedLessonTodayParams{
		UserID:      userID,
		CompletedAt: dayStart(now),
	})
	if err != nil {
		return TodayView{}, false, fmt.Errorf("checking lesson progress: %w", err)
	}

	view := TodayView{Queue: []QueueItem{}, OpenAttempts: []AttemptView{}}
	showLesson := lessonErr == nil && !completedToday
	if showLesson {
		challenge, err := s.db.GetChallenge(ctx, lesson.ChallengeID)
		if err != nil {
			return TodayView{}, false, fmt.Errorf("loading lesson challenge: %w", err)
		}
		if err := s.db.EnsureUserTopic(ctx, database.EnsureUserTopicParams{
			UserID:  userID,
			TopicID: lesson.TopicID,
			DueAt:   dayStart(now),
		}); err != nil {
			return TodayView{}, false, fmt.Errorf("introducing lesson topic: %w", err)
		}
		view.Lesson = &LessonView{
			ID:          lesson.ID,
			Number:      int(lesson.LessonNumber),
			Content:     lesson.Content,
			Assignment:  challenge.Assignment,
			ChallengeID: lesson.ChallengeID.String(),
		}
	}

	due, err := s.db.ListDueUserTopics(ctx, database.ListDueUserTopicsParams{
		UserID: userID,
		DueAt:  endOfDay(now),
	})
	if err != nil {
		return TodayView{}, false, fmt.Errorf("listing due topics: %w", err)
	}
	for _, topic := range due {
		view.Queue = append(view.Queue, QueueItem{TopicID: topic.ID.String(), Name: topic.Name})
	}

	// Every due topic gets a ready attempt, so clients receive the day
	// fully assembled. A topic whose challenge cannot be picked yet is
	// skipped; it stays in the queue.
	for _, topic := range due {
		_, err := s.db.GetOpenAttemptByTopic(ctx, database.GetOpenAttemptByTopicParams{
			UserID:  userID,
			TopicID: topic.ID,
		})
		if err == nil {
			continue
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return TodayView{}, false, fmt.Errorf("loading open attempt: %w", err)
		}
		_, _ = s.StartTopicAttempt(ctx, userID, topic.ID)
	}

	open, err := s.db.ListOpenAttempts(ctx, userID)
	if err != nil {
		return TodayView{}, false, fmt.Errorf("listing open attempts: %w", err)
	}
	for _, attempt := range open {
		// The lesson that introduced the attempt's topic, for clients
		// that offer it as an expandable refresher.
		lessonContent := ""
		if lesson, lessonErr := s.db.GetLessonByTopic(ctx, attempt.TopicID); lessonErr == nil {
			lessonContent = lesson.Content
		} else if !errors.Is(lessonErr, sql.ErrNoRows) {
			return TodayView{}, false, fmt.Errorf("loading topic lesson: %w", lessonErr)
		}
		view.OpenAttempts = append(view.OpenAttempts, AttemptView{
			ID:            attempt.ID.String(),
			ChallengeID:   attempt.ChallengeID.String(),
			Assignment:    attempt.Assignment,
			Code:          attempt.Code,
			LessonContent: lessonContent,
		})
	}

	work := view.Lesson != nil || len(view.Queue) > 0
	return view, work, nil
}

func (s *Service) StartAttempt(ctx context.Context, userID, challengeID uuid.UUID) (AttemptView, error) {
	open, err := s.db.GetOpenAttemptByChallenge(ctx, database.GetOpenAttemptByChallengeParams{
		UserID:      userID,
		ChallengeID: challengeID,
	})
	if err == nil {
		return s.attemptView(ctx, open)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return AttemptView{}, fmt.Errorf("loading open attempt: %w", err)
	}

	now := s.userNow(userID)
	challenge, err := s.db.GetChallenge(ctx, challengeID)
	if errors.Is(err, sql.ErrNoRows) {
		return AttemptView{}, ErrNotFound
	}
	if err != nil {
		return AttemptView{}, fmt.Errorf("loading challenge: %w", err)
	}
	if err := s.checkAssigned(ctx, userID, challengeID, now); err != nil {
		return AttemptView{}, err
	}

	attempt, err := s.db.CreateAttempt(ctx, database.CreateAttemptParams{
		UserID:      userID,
		ChallengeID: challengeID,
		Code:        challenge.StartCode,
		StartedAt:   now,
	})
	if err != nil {
		return AttemptView{}, fmt.Errorf("creating attempt: %w", err)
	}
	return s.attemptView(ctx, attempt)
}

// StartTopicAttempt presents a challenge for a topic due today: the
// lesson's static challenge on first introduction, otherwise a challenge
// picked by the challenge package. An open attempt for the topic is
// resumed instead.
func (s *Service) StartTopicAttempt(ctx context.Context, userID, topicID uuid.UUID) (AttemptView, error) {
	now := s.userNow(userID)
	due, err := s.db.ListDueUserTopics(ctx, database.ListDueUserTopicsParams{
		UserID: userID,
		DueAt:  endOfDay(now),
	})
	if err != nil {
		return AttemptView{}, fmt.Errorf("listing due topics: %w", err)
	}
	isDue := false
	for _, topic := range due {
		if topic.ID == topicID {
			isDue = true
			break
		}
	}
	if !isDue {
		return AttemptView{}, ErrNotAssigned
	}

	open, err := s.db.GetOpenAttemptByTopic(ctx, database.GetOpenAttemptByTopicParams{
		UserID:  userID,
		TopicID: topicID,
	})
	if err == nil {
		return s.attemptView(ctx, open)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return AttemptView{}, fmt.Errorf("loading open attempt: %w", err)
	}

	// First introduction always serves the lesson's static challenge.
	lesson, lessonErr := s.db.GetLessonByTopic(ctx, topicID)
	if lessonErr != nil && !errors.Is(lessonErr, sql.ErrNoRows) {
		return AttemptView{}, fmt.Errorf("loading lesson: %w", lessonErr)
	}
	if lessonErr == nil {
		history, err := s.db.ListCompletedTopicReviews(ctx, database.ListCompletedTopicReviewsParams{
			UserID:  userID,
			TopicID: topicID,
		})
		if err != nil {
			return AttemptView{}, fmt.Errorf("listing review history: %w", err)
		}
		if len(history) == 0 {
			return s.StartAttempt(ctx, userID, lesson.ChallengeID)
		}
	}

	challengeID, err := s.picker.ReviewChallenge(ctx, userID, topicID)
	if err != nil {
		return AttemptView{}, fmt.Errorf("picking challenge: %w", err)
	}
	return s.StartAttempt(ctx, userID, challengeID)
}

// checkAssigned rejects challenges that are neither the current lesson's
// nor linked to a topic that is due today.
func (s *Service) checkAssigned(ctx context.Context, userID, challengeID uuid.UUID, now time.Time) error {
	lesson, err := s.db.GetCurrentLesson(ctx, userID)
	if err == nil && lesson.ChallengeID == challengeID {
		return nil
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("loading current lesson: %w", err)
	}

	due, err := s.db.ListDueUserTopics(ctx, database.ListDueUserTopicsParams{
		UserID: userID,
		DueAt:  endOfDay(now),
	})
	if err != nil {
		return fmt.Errorf("listing due topics: %w", err)
	}
	dueIDs := make(map[uuid.UUID]struct{}, len(due))
	for _, topic := range due {
		dueIDs[topic.ID] = struct{}{}
	}
	challenge, err := s.db.GetChallenge(ctx, challengeID)
	if err != nil {
		return fmt.Errorf("loading challenge: %w", err)
	}
	if _, ok := dueIDs[challenge.TopicID]; ok {
		return nil
	}
	return ErrNotAssigned
}

func (s *Service) attemptView(ctx context.Context, attempt database.UserReview) (AttemptView, error) {
	challenge, err := s.db.GetChallenge(ctx, attempt.ChallengeID)
	if err != nil {
		return AttemptView{}, fmt.Errorf("loading challenge: %w", err)
	}
	return AttemptView{
		ID:          attempt.ID.String(),
		ChallengeID: attempt.ChallengeID.String(),
		Assignment:  challenge.Assignment,
		Code:        attempt.Code,
	}, nil
}

func (s *Service) openAttempt(ctx context.Context, userID, attemptID uuid.UUID) (database.UserReview, error) {
	attempt, err := s.db.GetAttempt(ctx, attemptID)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && attempt.UserID != userID) {
		return database.UserReview{}, ErrNotFound
	}
	if err != nil {
		return database.UserReview{}, fmt.Errorf("loading attempt: %w", err)
	}
	if attempt.Correct.Valid {
		return database.UserReview{}, ErrAttemptClosed
	}
	return attempt, nil
}

func (s *Service) SaveCode(ctx context.Context, userID, attemptID uuid.UUID, code string) error {
	if _, err := s.openAttempt(ctx, userID, attemptID); err != nil {
		return err
	}
	return s.saveCode(ctx, attemptID, code)
}

func (s *Service) saveCode(ctx context.Context, attemptID uuid.UUID, code string) error {
	rows, err := s.db.SaveAttemptCode(ctx, database.SaveAttemptCodeParams{ID: attemptID, Code: code})
	if err != nil {
		return fmt.Errorf("saving code: %w", err)
	}
	if rows == 0 {
		return ErrAttemptClosed
	}
	return nil
}

type RunReport struct {
	Passed  bool   `json:"passed"`
	Output  string `json:"output"`
	Timeout bool   `json:"timeout"`
}

type SubmitReport struct {
	RunReport
	SolutionCode string `json:"solution_code"`
}

// RunAttempt executes code against the challenge's private tests and
// reports the result as debug feedback. The attempt stays open.
func (s *Service) RunAttempt(ctx context.Context, userID, attemptID uuid.UUID, code string) (RunReport, error) {
	attempt, err := s.openAttempt(ctx, userID, attemptID)
	if err != nil {
		return RunReport{}, err
	}
	challenge, err := s.db.GetChallenge(ctx, attempt.ChallengeID)
	if err != nil {
		return RunReport{}, fmt.Errorf("loading challenge: %w", err)
	}
	if err := s.saveCode(ctx, attemptID, code); err != nil {
		return RunReport{}, err
	}
	result, err := s.run.Run(ctx, userID, code, challenge.TestCode)
	if err != nil {
		return RunReport{}, fmt.Errorf("running tests: %w", err)
	}
	rows, err := s.db.IncrementAttemptRuns(ctx, attemptID)
	if err != nil {
		return RunReport{}, fmt.Errorf("recording run: %w", err)
	}
	if rows == 0 {
		return RunReport{}, ErrAttemptClosed
	}
	return RunReport(result), nil
}

// SubmitAttempt executes code against the challenge's private tests and
// finishes the attempt accordingly: correct is derived from the test
// result, the topic is rescheduled, and the solution code is revealed.
func (s *Service) SubmitAttempt(ctx context.Context, userID, attemptID uuid.UUID, code string, durationSeconds int32) (SubmitReport, error) {
	attempt, err := s.openAttempt(ctx, userID, attemptID)
	if err != nil {
		return SubmitReport{}, err
	}
	challenge, err := s.db.GetChallenge(ctx, attempt.ChallengeID)
	if err != nil {
		return SubmitReport{}, fmt.Errorf("loading challenge: %w", err)
	}
	if err := s.saveCode(ctx, attemptID, code); err != nil {
		return SubmitReport{}, err
	}
	result, err := s.run.Run(ctx, userID, code, challenge.TestCode)
	if err != nil {
		return SubmitReport{}, fmt.Errorf("running tests: %w", err)
	}

	now := s.userNow(userID)
	rows, err := s.db.CompleteAttempt(ctx, database.CompleteAttemptParams{
		ID:              attemptID,
		Correct:         sql.NullBool{Bool: result.Passed, Valid: true},
		DurationSeconds: sql.NullInt32{Int32: durationSeconds, Valid: true},
		CompletedAt:     sql.NullTime{Time: now, Valid: true},
	})
	if err != nil {
		return SubmitReport{}, fmt.Errorf("completing attempt: %w", err)
	}
	if rows == 0 {
		return SubmitReport{}, ErrAttemptClosed
	}
	if err := s.scheduleTopic(ctx, userID, challenge.TopicID, now); err != nil {
		return SubmitReport{}, err
	}
	return SubmitReport{RunReport: RunReport(result), SolutionCode: challenge.SolutionCode}, nil
}

func (s *Service) scheduleTopic(ctx context.Context, userID, topicID uuid.UUID, now time.Time) error {
	rows, err := s.db.ListCompletedTopicReviews(ctx, database.ListCompletedTopicReviewsParams{
		UserID:  userID,
		TopicID: topicID,
	})
	if err != nil {
		return fmt.Errorf("listing review history: %w", err)
	}
	history := make([]srs.Review, 0, len(rows))
	for _, row := range rows {
		history = append(history, srs.Review{Correct: row.Correct.Bool, ReviewedAt: row.CompletedAt.Time})
	}
	if err := s.db.SetUserTopicDue(ctx, database.SetUserTopicDueParams{
		UserID:  userID,
		TopicID: topicID,
		DueAt:   s.sched.NextDue(history, now),
	}); err != nil {
		return fmt.Errorf("recording due date: %w", err)
	}
	return nil
}

func (s *Service) CompleteLesson(ctx context.Context, userID uuid.UUID) error {
	now := s.userNow(userID)
	completedToday, err := s.db.HasCompletedLessonToday(ctx, database.HasCompletedLessonTodayParams{
		UserID:      userID,
		CompletedAt: dayStart(now),
	})
	if err != nil {
		return fmt.Errorf("checking lesson progress: %w", err)
	}
	if completedToday {
		return ErrLessonAlreadyDoneToday
	}
	lesson, err := s.db.GetCurrentLesson(ctx, userID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrCurriculumDone
	}
	if err != nil {
		return fmt.Errorf("loading current lesson: %w", err)
	}
	return s.db.CompleteLesson(ctx, database.CompleteLessonParams{
		UserID:      userID,
		LessonID:    lesson.ID,
		CompletedAt: now,
	})
}
