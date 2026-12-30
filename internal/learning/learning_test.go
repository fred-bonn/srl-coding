package learning

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/fred-bonn/srlcode/internal/challenge"
	"github.com/fred-bonn/srlcode/internal/challengegen"
	"github.com/fred-bonn/srlcode/internal/database"
	"github.com/fred-bonn/srlcode/internal/runner"
	"github.com/fred-bonn/srlcode/internal/srs"
	"github.com/fred-bonn/srlcode/internal/testdb"
)

type fixture struct {
	svc         *Service
	db          *testdb.DB
	user        database.User
	topicIDs    []uuid.UUID
	challengeOf map[uuid.UUID]uuid.UUID // topic → intro challenge
	clock       time.Time
	run         *fakeRunner
}

type fakeRunner struct{ pass bool }

func (f *fakeRunner) Run(ctx context.Context, userID uuid.UUID, code, testCode string) (runner.Result, error) {
	return runner.Result{Passed: f.pass, Output: "fake test output"}, nil
}

func newFixture(t *testing.T, isTest bool) *fixture {
	t.Helper()
	db := testdb.New()
	ctx := context.Background()

	var topicIDs []uuid.UUID
	challengeOf := map[uuid.UUID]uuid.UUID{}
	for i := 1; i <= 3; i++ {
		digit := string(rune('0' + i))
		topic, err := db.CreateTopic(ctx, "topic"+digit)
		if err != nil {
			t.Fatalf("creating topic: %v", err)
		}
		challenge, err := db.CreateChallenge(ctx, database.CreateChallengeParams{
			TopicID:      topic.ID,
			Assignment:   "assignment " + digit,
			StartCode:    "start " + digit,
			TestCode:     "test",
			SolutionCode: "solution",
			Difficulty:   1,
		})
		if err != nil {
			t.Fatalf("creating challenge: %v", err)
		}
		topicIDs = append(topicIDs, topic.ID)
		challengeOf[topic.ID] = challenge.ID
		id := "python-00" + digit + "-topic"
		if err := db.CreateLesson(ctx, database.CreateLessonParams{
			ID:           id,
			LessonNumber: int32(i),
			TopicID:      topic.ID,
			ChallengeID:  challenge.ID,
			Content:      "content " + digit,
		}); err != nil {
			t.Fatalf("creating lesson: %v", err)
		}
	}

	user, err := db.CreateUser(ctx, database.CreateUserParams{Email: "user@example.com", PasswordHash: "hash"})
	if err != nil {
		t.Fatalf("creating user: %v", err)
	}

	f := &fixture{
		db:          db,
		user:        user,
		topicIDs:    topicIDs,
		challengeOf: challengeOf,
		clock:       time.Date(2026, 11, 25, 10, 0, 0, 0, time.UTC),
		run:         &fakeRunner{pass: true},
	}
	f.svc = New(db, srs.Fixed{}, challenge.NewPicker(db, nil), f.run, func(id uuid.UUID) bool { return isTest })
	f.svc.now = func() time.Time { return f.clock }
	return f
}

func (f *fixture) view(t *testing.T) TodayView {
	t.Helper()
	view, err := f.svc.Today(context.Background(), f.user.ID)
	if err != nil {
		t.Fatalf("Today: %v", err)
	}
	return view
}

// doDay finishes one day's work by submitting every attempt the day
// arrives with; submitting the lesson's challenge completes the lesson.
// It must not re-poll: polling jumps the test user to the next work day.
func (f *fixture) doDay(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	view := f.view(t)
	for _, attempt := range view.OpenAttempts {
		if _, err := f.svc.SubmitAttempt(ctx, f.user.ID, uuid.MustParse(attempt.ID), "solution", 60); err != nil {
			t.Fatalf("submitting attempt %s: %v", attempt.ID, err)
		}
	}
}

func TestSubmittingIntroCompletesLesson(t *testing.T) {
	f := newFixture(t, false)
	ctx := context.Background()
	f.view(t) // introduces the lesson's topic and pre-starts its attempt

	lesson, err := f.db.GetCurrentLesson(ctx, f.user.ID)
	if err != nil {
		t.Fatalf("current lesson: %v", err)
	}
	attempt, err := f.svc.StartAttempt(ctx, f.user.ID, lesson.ChallengeID)
	if err != nil {
		t.Fatalf("starting intro attempt: %v", err)
	}
	if _, err := f.svc.SubmitAttempt(ctx, f.user.ID, uuid.MustParse(attempt.ID), "solution", 60); err != nil {
		t.Fatalf("submitting intro: %v", err)
	}

	next, err := f.db.GetCurrentLesson(ctx, f.user.ID)
	if err != nil {
		t.Fatalf("next lesson: %v", err)
	}
	if next.ID == lesson.ID {
		t.Fatalf("submitting the lesson's challenge should complete the lesson, still on %s", lesson.ID)
	}
}

func TestTodayIntroducesLessonTopic(t *testing.T) {
	f := newFixture(t, false)
	view := f.view(t)
	if view.Lesson == nil || view.Lesson.ID != "python-001-topic" {
		t.Fatalf("expected lesson 1, got %+v", view.Lesson)
	}
	if view.Lesson.Content != "content 1" || view.Lesson.Assignment != "assignment 1" {
		t.Fatalf("lesson content should come from the database, got %+v", view.Lesson)
	}
	if len(view.Queue) != 1 || view.Queue[0].TopicID != f.topicIDs[0].String() {
		t.Fatalf("expected lesson 1 topic in queue, got %+v", view.Queue)
	}
	if view.DoneForToday {
		t.Fatal("fresh user should have work")
	}
}

func TestTodayPreparesAttempts(t *testing.T) {
	f := newFixture(t, false)
	view := f.view(t)
	if len(view.OpenAttempts) != 1 {
		t.Fatalf("expected a ready attempt for the due topic, got %+v", view.OpenAttempts)
	}
	if view.OpenAttempts[0].ChallengeID != f.challengeOf[f.topicIDs[0]].String() {
		t.Fatalf("expected the intro challenge's attempt, got %s", view.OpenAttempts[0].ChallengeID)
	}
}

func TestRealUserDoneForToday(t *testing.T) {
	f := newFixture(t, false)
	f.doDay(t)

	view := f.view(t)
	if view.Lesson != nil {
		t.Fatalf("lesson should be done for today, got %+v", view.Lesson)
	}
	if len(view.Queue) != 0 {
		t.Fatalf("queue should be empty, got %+v", view.Queue)
	}
	if !view.DoneForToday {
		t.Fatal("expected done for today")
	}
	if view.CurriculumDone {
		t.Fatal("the curriculum is not done yet")
	}
}

func TestRealUserNextDayNewLessonAndReviews(t *testing.T) {
	f := newFixture(t, false)
	f.doDay(t)
	f.clock = f.clock.AddDate(0, 0, 1)

	view := f.view(t)
	if view.Lesson == nil || view.Lesson.ID != "python-002-topic" {
		t.Fatalf("expected lesson 2 on the next day, got %+v", view.Lesson)
	}
	// The day-2 queue holds lesson 2's fresh topic and lesson 1's topic,
	// which is due for review after its one-day interval.
	queue := map[string]bool{}
	for _, item := range view.Queue {
		queue[item.TopicID] = true
	}
	if !queue[f.topicIDs[0].String()] || !queue[f.topicIDs[1].String()] {
		t.Fatalf("expected topics 1 and 2 in queue, got %+v", view.Queue)
	}
}

func TestTestUserJumpsBreakpoints(t *testing.T) {
	f := newFixture(t, true)

	f.doDay(t)
	view := f.view(t)
	if view.Lesson == nil || view.Lesson.ID != "python-002-topic" {
		t.Fatalf("test user should jump straight to lesson 2, got %+v", view.Lesson)
	}
	if view.DoneForToday {
		t.Fatal("jumped day should have work")
	}

	f.doDay(t)
	view = f.view(t)
	if view.Lesson == nil || view.Lesson.ID != "python-003-topic" {
		t.Fatalf("test user should jump straight to lesson 3, got %+v", view.Lesson)
	}
}

func TestTestUserReviewsContinueAfterCurriculum(t *testing.T) {
	f := newFixture(t, true)
	for i := 0; i < 3; i++ {
		f.doDay(t)
	}
	view := f.view(t)
	if view.Lesson != nil {
		t.Fatalf("curriculum should be done, got %+v", view.Lesson)
	}
	if view.DoneForToday {
		t.Fatal("reviews should continue after the curriculum")
	}
	// Lesson 3's topic was introduced on the last day: due the next.
	if len(view.Queue) != 1 || view.Queue[0].TopicID != f.topicIDs[2].String() {
		t.Fatalf("expected lesson 3's topic due for review, got %+v", view.Queue)
	}
}

func TestReviewSchedulingRecordsDueDate(t *testing.T) {
	f := newFixture(t, false)
	f.doDay(t)

	var due time.Time
	for _, ut := range f.db.UserTopics {
		if ut.TopicID == f.topicIDs[0] {
			due = ut.DueAt
		}
	}
	want := f.clock.Add(24 * time.Hour) // fixed ladder, streak of 1
	if !due.Equal(want) {
		t.Fatalf("topic due at %v, want %v", due, want)
	}
}

func TestStartAttemptIdempotent(t *testing.T) {
	f := newFixture(t, false)
	ctx := context.Background()
	view := f.view(t)
	challengeID := uuid.MustParse(view.Lesson.ChallengeID)

	first, err := f.svc.StartAttempt(ctx, f.user.ID, challengeID)
	if err != nil {
		t.Fatalf("first start: %v", err)
	}
	second, err := f.svc.StartAttempt(ctx, f.user.ID, challengeID)
	if err != nil {
		t.Fatalf("second start: %v", err)
	}
	if first.ID != second.ID {
		t.Fatalf("expected same open attempt, got %v and %v", first.ID, second.ID)
	}
	if first.Code == "" {
		t.Fatal("attempt should start from the challenge's starter code")
	}
}

func TestStartAttemptNotAssigned(t *testing.T) {
	f := newFixture(t, false)
	ctx := context.Background()

	// A challenge that is neither the current lesson's nor linked to a
	// topic due today.
	challenge, err := f.db.CreateChallenge(ctx, database.CreateChallengeParams{
		Assignment: "other", StartCode: "x", TestCode: "x", SolutionCode: "x", Difficulty: 1,
	})
	if err != nil {
		t.Fatalf("creating challenge: %v", err)
	}

	_, err = f.svc.StartAttempt(ctx, f.user.ID, challenge.ID)
	if !errors.Is(err, ErrNotAssigned) {
		t.Fatalf("unassigned challenge = %v, want ErrNotAssigned", err)
	}
}

func TestSaveCodeAndResume(t *testing.T) {
	f := newFixture(t, false)
	ctx := context.Background()
	view := f.view(t)

	attempt, err := f.svc.StartAttempt(ctx, f.user.ID, uuid.MustParse(view.Lesson.ChallengeID))
	if err != nil {
		t.Fatalf("starting attempt: %v", err)
	}
	if err := f.svc.SaveCode(ctx, f.user.ID, uuid.MustParse(attempt.ID), "print('my solution')"); err != nil {
		t.Fatalf("saving code: %v", err)
	}

	resumed, err := f.svc.StartAttempt(ctx, f.user.ID, uuid.MustParse(view.Lesson.ChallengeID))
	if err != nil {
		t.Fatalf("resuming attempt: %v", err)
	}
	if resumed.Code != "print('my solution')" {
		t.Fatalf("resumed code = %q, want saved code", resumed.Code)
	}

	today := f.view(t)
	if len(today.OpenAttempts) != 1 || today.OpenAttempts[0].Code != "print('my solution')" {
		t.Fatalf("open attempts should show saved code, got %+v", today.OpenAttempts)
	}
}

func TestRunAttemptSavesCodeAndReports(t *testing.T) {
	f := newFixture(t, false)
	ctx := context.Background()
	view := f.view(t)

	attempt, err := f.svc.StartAttempt(ctx, f.user.ID, uuid.MustParse(view.Lesson.ChallengeID))
	if err != nil {
		t.Fatalf("starting attempt: %v", err)
	}
	id := uuid.MustParse(attempt.ID)

	report, err := f.svc.RunAttempt(ctx, f.user.ID, id, "print('wip')")
	if err != nil {
		t.Fatalf("running attempt: %v", err)
	}
	if !report.Passed || report.Output != "fake test output" {
		t.Fatalf("unexpected report: %+v", report)
	}

	saved, err := f.db.GetAttempt(ctx, id)
	if err != nil {
		t.Fatalf("loading attempt: %v", err)
	}
	if saved.Code != "print('wip')" {
		t.Fatalf("run should persist the shipped code, got %q", saved.Code)
	}
	if saved.Correct.Valid {
		t.Fatal("run must not complete the attempt")
	}
	if saved.RunCount != 1 {
		t.Fatalf("run should be counted, got %d", saved.RunCount)
	}
}

func TestSubmitAttemptRevealsSolution(t *testing.T) {
	f := newFixture(t, false)
	ctx := context.Background()
	view := f.view(t)

	attempt, err := f.svc.StartAttempt(ctx, f.user.ID, uuid.MustParse(view.Lesson.ChallengeID))
	if err != nil {
		t.Fatalf("starting attempt: %v", err)
	}
	id := uuid.MustParse(attempt.ID)
	if _, err := f.svc.RunAttempt(ctx, f.user.ID, id, "solution"); err != nil {
		t.Fatalf("running attempt: %v", err)
	}
	report, err := f.svc.SubmitAttempt(ctx, f.user.ID, id, "solution", 60)
	if err != nil {
		t.Fatalf("submitting attempt: %v", err)
	}
	if !report.Passed {
		t.Fatalf("expected pass: %+v", report)
	}
	if report.SolutionCode != "solution" {
		t.Fatalf("expected the solution code, got %q", report.SolutionCode)
	}

	saved, err := f.db.GetAttempt(ctx, id)
	if err != nil {
		t.Fatalf("loading attempt: %v", err)
	}
	if saved.RunCount != 1 {
		t.Fatalf("submit must not count as a run, got %d", saved.RunCount)
	}
}

func TestSubmitAttemptFailureRecordsIncorrect(t *testing.T) {
	f := newFixture(t, false)
	f.run.pass = false
	ctx := context.Background()
	view := f.view(t)

	attempt, err := f.svc.StartAttempt(ctx, f.user.ID, uuid.MustParse(view.Lesson.ChallengeID))
	if err != nil {
		t.Fatalf("starting attempt: %v", err)
	}
	id := uuid.MustParse(attempt.ID)
	report, err := f.svc.SubmitAttempt(ctx, f.user.ID, id, "wrong", 30)
	if err != nil {
		t.Fatalf("submitting attempt: %v", err)
	}
	if report.Passed {
		t.Fatal("expected fail")
	}

	saved, err := f.db.GetAttempt(ctx, id)
	if err != nil {
		t.Fatalf("loading attempt: %v", err)
	}
	if !saved.Correct.Valid || saved.Correct.Bool {
		t.Fatalf("expected correct=false recorded, got %+v", saved.Correct)
	}

	// A failed lesson submit does not punish the schedule: the topic
	// stays due today, so the lesson can be retried.
	var due time.Time
	for _, ut := range f.db.UserTopics {
		if ut.TopicID == f.topicIDs[0] {
			due = ut.DueAt
		}
	}
	if !due.Equal(dayStart(f.clock)) {
		t.Fatalf("topic due at %v, want %v (unchanged, due today)", due, dayStart(f.clock))
	}
}

func TestFailedLessonSubmitRetriesSameDay(t *testing.T) {
	f := newFixture(t, false)
	f.run.pass = false
	ctx := context.Background()
	view := f.view(t)

	intro := view.OpenAttempts[0]
	report, err := f.svc.SubmitAttempt(ctx, f.user.ID, uuid.MustParse(intro.ID), "wrong", 30)
	if err != nil {
		t.Fatalf("submitting intro: %v", err)
	}
	if report.Passed {
		t.Fatal("expected fail")
	}
	if report.SolutionCode == "" {
		t.Fatal("a failed submit still reveals the reference solution")
	}

	// The lesson is not completed by a failed submit.
	lesson, err := f.db.GetCurrentLesson(ctx, f.user.ID)
	if err != nil {
		t.Fatalf("current lesson: %v", err)
	}
	if lesson.ID != "python-001-topic" {
		t.Fatalf("lesson should still be current, got %s", lesson.ID)
	}

	// The retry re-serves the lesson's own challenge.
	retry := f.view(t)
	if len(retry.OpenAttempts) != 1 {
		t.Fatalf("expected one retry attempt, got %+v", retry.OpenAttempts)
	}
	if retry.OpenAttempts[0].ChallengeID != intro.ChallengeID {
		t.Fatalf("retry should serve the lesson's challenge, got %s", retry.OpenAttempts[0].ChallengeID)
	}
	if retry.OpenAttempts[0].ID == intro.ID {
		t.Fatal("the retry should be a fresh attempt, not the closed one")
	}

	// A passing retry completes the lesson.
	f.run.pass = true
	if _, err := f.svc.SubmitAttempt(ctx, f.user.ID, uuid.MustParse(retry.OpenAttempts[0].ID), "solution", 60); err != nil {
		t.Fatalf("submitting retry: %v", err)
	}
	next, err := f.db.GetCurrentLesson(ctx, f.user.ID)
	if err != nil {
		t.Fatalf("next lesson: %v", err)
	}
	if next.ID == lesson.ID {
		t.Fatal("a passing retry should complete the lesson")
	}
}

func TestSubmitAttemptTwice(t *testing.T) {
	f := newFixture(t, false)
	ctx := context.Background()
	view := f.view(t)

	attempt, err := f.svc.StartAttempt(ctx, f.user.ID, uuid.MustParse(view.Lesson.ChallengeID))
	if err != nil {
		t.Fatalf("starting attempt: %v", err)
	}
	id := uuid.MustParse(attempt.ID)
	if _, err := f.svc.SubmitAttempt(ctx, f.user.ID, id, "solution", 60); err != nil {
		t.Fatalf("first submit: %v", err)
	}
	_, err = f.svc.SubmitAttempt(ctx, f.user.ID, id, "solution", 60)
	if !errors.Is(err, ErrAttemptClosed) {
		t.Fatalf("second submit = %v, want ErrAttemptClosed", err)
	}
	_, err = f.svc.RunAttempt(ctx, f.user.ID, id, "solution")
	if !errors.Is(err, ErrAttemptClosed) {
		t.Fatalf("run after submit = %v, want ErrAttemptClosed", err)
	}
}

func TestAttemptOwnership(t *testing.T) {
	f := newFixture(t, false)
	ctx := context.Background()
	view := f.view(t)

	attempt, err := f.svc.StartAttempt(ctx, f.user.ID, uuid.MustParse(view.Lesson.ChallengeID))
	if err != nil {
		t.Fatalf("starting attempt: %v", err)
	}

	other, err := f.db.CreateUser(ctx, database.CreateUserParams{Email: "other@example.com", PasswordHash: "hash"})
	if err != nil {
		t.Fatalf("creating other user: %v", err)
	}
	err = f.svc.SaveCode(ctx, other.ID, uuid.MustParse(attempt.ID), "print('hi')")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("foreign save = %v, want ErrNotFound", err)
	}
	_, err = f.svc.RunAttempt(ctx, other.ID, uuid.MustParse(attempt.ID), "print('hi')")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("foreign run = %v, want ErrNotFound", err)
	}
	_, err = f.svc.SubmitAttempt(ctx, other.ID, uuid.MustParse(attempt.ID), "print('hi')", 60)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("foreign submit = %v, want ErrNotFound", err)
	}
}

func TestTopicAttemptIntroUsesLessonChallenge(t *testing.T) {
	f := newFixture(t, false)
	f.view(t) // introduces the lesson's topic, like a client would
	attempt, err := f.svc.StartTopicAttempt(context.Background(), f.user.ID, f.topicIDs[0])
	if err != nil {
		t.Fatalf("starting topic attempt: %v", err)
	}
	if attempt.ChallengeID != f.challengeOf[f.topicIDs[0]].String() {
		t.Fatalf("first introduction should serve the lesson's static challenge, got %s", attempt.ChallengeID)
	}
}

func TestTopicAttemptResumesOpen(t *testing.T) {
	f := newFixture(t, false)
	ctx := context.Background()
	f.view(t)

	first, err := f.svc.StartTopicAttempt(ctx, f.user.ID, f.topicIDs[0])
	if err != nil {
		t.Fatalf("starting topic attempt: %v", err)
	}
	if err := f.svc.SaveCode(ctx, f.user.ID, uuid.MustParse(first.ID), "print('wip')"); err != nil {
		t.Fatalf("saving code: %v", err)
	}

	resumed, err := f.svc.StartTopicAttempt(ctx, f.user.ID, f.topicIDs[0])
	if err != nil {
		t.Fatalf("resuming topic attempt: %v", err)
	}
	if resumed.ID != first.ID || resumed.Code != "print('wip')" {
		t.Fatalf("expected the open attempt with saved code, got %+v", resumed)
	}
}

func TestTopicAttemptNotDue(t *testing.T) {
	f := newFixture(t, false)
	_, err := f.svc.StartTopicAttempt(context.Background(), f.user.ID, f.topicIDs[2])
	if !errors.Is(err, ErrNotAssigned) {
		t.Fatalf("topic not due today = %v, want ErrNotAssigned", err)
	}
}

func TestTopicAttemptReusesSeenChallengeWithoutGenerator(t *testing.T) {
	f := newFixture(t, false)
	ctx := context.Background()
	f.doDay(t)
	f.clock = f.clock.AddDate(0, 0, 1)

	attempt, err := f.svc.StartTopicAttempt(ctx, f.user.ID, f.topicIDs[0])
	if err != nil {
		t.Fatalf("starting review attempt: %v", err)
	}
	if attempt.ChallengeID != f.challengeOf[f.topicIDs[0]].String() {
		t.Fatalf("without a generator the seen challenge should be reused, got %s", attempt.ChallengeID)
	}
	if attempt.Assignment != "assignment 1" {
		t.Fatalf("expected a fresh attempt on the reused challenge, got %q", attempt.Assignment)
	}
}

type fakeGenerator struct{}

func (fakeGenerator) GenerateChallenge(ctx context.Context, topic string, existing []string) (challengegen.Challenge, error) {
	return challengegen.Challenge{
		Assignment:   "generated " + topic,
		StartCode:    "start",
		TestCode:     "test",
		SolutionCode: "solution",
		Difficulty:   5,
	}, nil
}

func TestTopicAttemptGeneratesChallenge(t *testing.T) {
	f := newFixture(t, false)
	ctx := context.Background()
	f.svc.picker = challenge.NewPicker(f.db, fakeGenerator{})
	f.doDay(t)
	f.clock = f.clock.AddDate(0, 0, 1)

	attempt, err := f.svc.StartTopicAttempt(ctx, f.user.ID, f.topicIDs[0])
	if err != nil {
		t.Fatalf("starting review attempt: %v", err)
	}
	if attempt.ChallengeID == f.challengeOf[f.topicIDs[0]].String() {
		t.Fatal("review should serve a generated challenge, not the intro challenge")
	}
	if attempt.Assignment != "generated topic1" {
		t.Fatalf("expected the generated assignment, got %q", attempt.Assignment)
	}

	challengeID := uuid.MustParse(attempt.ChallengeID)
	stored, ok := f.db.Challenges[challengeID]
	if !ok {
		t.Fatal("generated challenge was not stored")
	}
	if stored.TopicID != f.topicIDs[0] {
		t.Fatal("generated challenge was not linked to the topic")
	}
}
