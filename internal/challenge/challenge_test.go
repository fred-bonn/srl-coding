package challenge

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/fred-bonn/srlcode/internal/challengegen"
	"github.com/fred-bonn/srlcode/internal/database"
	"github.com/fred-bonn/srlcode/internal/testdb"
)

type fakeGen struct {
	calls    int
	existing []string
	fail     bool
}

func (f *fakeGen) GenerateChallenge(ctx context.Context, topic string, existing []string) (challengegen.Challenge, error) {
	f.calls++
	f.existing = existing
	if f.fail {
		return challengegen.Challenge{}, errors.New("generation failed")
	}
	return challengegen.Challenge{
		Assignment:   "generated " + topic,
		StartCode:    "start",
		TestCode:     "test",
		SolutionCode: "solution",
		Difficulty:   5,
	}, nil
}

type fixture struct {
	db        *testdb.DB
	topicID   uuid.UUID
	userID    uuid.UUID
	easy, mid database.Challenge
	gen       *fakeGen
	picker    *Picker
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	db := testdb.New()
	ctx := context.Background()

	topic, err := db.CreateTopic(ctx, "loops")
	if err != nil {
		t.Fatalf("creating topic: %v", err)
	}
	f := &fixture{db: db, topicID: topic.ID}
	for _, spec := range []struct {
		assignment string
		difficulty int32
		target     *database.Challenge
	}{
		{"easy assignment", 2, &f.easy},
		{"mid assignment", 5, &f.mid},
	} {
		challenge, err := db.CreateChallenge(ctx, database.CreateChallengeParams{
			TopicID:      topic.ID,
			Assignment:   spec.assignment,
			StartCode:    "start",
			TestCode:     "test",
			SolutionCode: "solution",
			Difficulty:   spec.difficulty,
		})
		if err != nil {
			t.Fatalf("creating challenge: %v", err)
		}
		*spec.target = challenge
	}

	user, err := db.CreateUser(ctx, database.CreateUserParams{Email: "user@example.com", PasswordHash: "hash"})
	if err != nil {
		t.Fatalf("creating user: %v", err)
	}
	f.userID = user.ID

	// The topic's lesson challenge sets the learner's level prior. It sits
	// in a topic of its own so the pool under test holds only easy and mid.
	lessonTopic, err := db.CreateTopic(ctx, "lesson")
	if err != nil {
		t.Fatalf("creating lesson topic: %v", err)
	}
	lessonChallenge, err := db.CreateChallenge(ctx, database.CreateChallengeParams{
		TopicID:      lessonTopic.ID,
		Assignment:   "lesson",
		StartCode:    "start",
		TestCode:     "test",
		SolutionCode: "solution",
		Difficulty:   5,
	})
	if err != nil {
		t.Fatalf("creating lesson challenge: %v", err)
	}
	if err := db.CreateLesson(ctx, database.CreateLessonParams{
		ID:           "python-001-loops",
		LessonNumber: 1,
		TopicID:      topic.ID,
		ChallengeID:  lessonChallenge.ID,
		Content:      "content",
	}); err != nil {
		t.Fatalf("creating lesson: %v", err)
	}

	f.gen = &fakeGen{}
	f.picker = NewPicker(db, f.gen)
	return f
}

func (f *fixture) completeAttempts(t *testing.T, challengeID uuid.UUID, correct []bool) {
	t.Helper()
	ctx := context.Background()
	for _, pass := range correct {
		attempt, err := f.db.CreateAttempt(ctx, database.CreateAttemptParams{
			UserID:      f.userID,
			ChallengeID: challengeID,
			Code:        "code",
		})
		if err != nil {
			t.Fatalf("creating attempt: %v", err)
		}
		if _, err := f.db.CompleteAttempt(ctx, database.CompleteAttemptParams{
			ID:      attempt.ID,
			Correct: sql.NullBool{Bool: pass, Valid: true},
		}); err != nil {
			t.Fatalf("completing attempt: %v", err)
		}
	}
}

func TestMatchPrefersClosestToLevel(t *testing.T) {
	f := newFixture(t)
	// Fresh learner: level prior is the lesson difficulty, 5.
	id, err := f.picker.ReviewChallenge(context.Background(), f.userID, f.topicID)
	if err != nil {
		t.Fatalf("picking: %v", err)
	}
	if id != f.mid.ID {
		t.Fatalf("expected the difficulty-5 challenge, got %s", id)
	}
}

func TestMatchUsesObservedStats(t *testing.T) {
	f := newFixture(t)
	// Everyone fails the difficulty-5 challenge: its estimated
	// difficulty rises above 5, making the easy one the better match.
	other, err := f.db.CreateUser(context.Background(), database.CreateUserParams{Email: "other@example.com", PasswordHash: "hash"})
	if err != nil {
		t.Fatalf("creating other user: %v", err)
	}
	ctx := context.Background()
	for i := 0; i < 10; i++ {
		attempt, err := f.db.CreateAttempt(ctx, database.CreateAttemptParams{UserID: other.ID, ChallengeID: f.mid.ID, Code: "code"})
		if err != nil {
			t.Fatalf("creating attempt: %v", err)
		}
		if _, err := f.db.CompleteAttempt(ctx, database.CompleteAttemptParams{
			ID:      attempt.ID,
			Correct: sql.NullBool{Bool: false, Valid: true},
		}); err != nil {
			t.Fatalf("completing attempt: %v", err)
		}
	}

	id, err := f.picker.ReviewChallenge(ctx, f.userID, f.topicID)
	if err != nil {
		t.Fatalf("picking: %v", err)
	}
	if id != f.easy.ID {
		t.Fatalf("expected the easy challenge once the mid one measures harder, got %s", id)
	}
}

func TestNewChanceGenerates(t *testing.T) {
	f := newFixture(t)
	f.picker.NewChance = 1

	id, err := f.picker.ReviewChallenge(context.Background(), f.userID, f.topicID)
	if err != nil {
		t.Fatalf("picking: %v", err)
	}
	if id == f.easy.ID || id == f.mid.ID {
		t.Fatalf("expected a generated challenge, got pool id %s", id)
	}
	if f.gen.calls != 1 {
		t.Fatalf("expected one generation call, got %d", f.gen.calls)
	}
	// The generator must have been told what to be distinct from:
	// the pool's assignments, most recent first.
	if len(f.gen.existing) != 2 || f.gen.existing[0] != "mid assignment" || f.gen.existing[1] != "easy assignment" {
		t.Fatalf("unexpected avoid list: %v", f.gen.existing)
	}
}

func TestNewChanceZeroNeverGenerates(t *testing.T) {
	f := newFixture(t)
	_, err := f.picker.ReviewChallenge(context.Background(), f.userID, f.topicID)
	if err != nil {
		t.Fatalf("picking: %v", err)
	}
	if f.gen.calls != 0 {
		t.Fatalf("pool challenges available, generator should not have run, got %d calls", f.gen.calls)
	}
}

func TestGenerationFailureFallsBackToPool(t *testing.T) {
	f := newFixture(t)
	f.gen.fail = true
	f.picker.NewChance = 1

	id, err := f.picker.ReviewChallenge(context.Background(), f.userID, f.topicID)
	if err != nil {
		t.Fatalf("picking: %v", err)
	}
	if id != f.mid.ID {
		t.Fatalf("expected the pool match after failed generation, got %s", id)
	}
}

func TestReuseSeenWithoutGenerator(t *testing.T) {
	f := newFixture(t)
	// Both pool challenges seen by the learner, no generator available.
	f.completeAttempts(t, f.easy.ID, []bool{true})
	f.completeAttempts(t, f.mid.ID, []bool{true})
	picker := NewPicker(f.db, nil)

	id, err := picker.ReviewChallenge(context.Background(), f.userID, f.topicID)
	if err != nil {
		t.Fatalf("picking: %v", err)
	}
	if id != f.easy.ID && id != f.mid.ID {
		t.Fatalf("expected a reused seen challenge, got %s", id)
	}
}

func TestEmptyPoolWithoutGenerator(t *testing.T) {
	db := testdb.New()
	ctx := context.Background()
	topic, err := db.CreateTopic(ctx, "empty")
	if err != nil {
		t.Fatalf("creating topic: %v", err)
	}
	user, err := db.CreateUser(ctx, database.CreateUserParams{Email: "u@example.com", PasswordHash: "h"})
	if err != nil {
		t.Fatalf("creating user: %v", err)
	}

	_, err = NewPicker(db, nil).ReviewChallenge(ctx, user.ID, topic.ID)
	if err == nil || err.Error() != "no challenges for topic and no generator configured" {
		t.Fatalf("expected the no-challenges error, got %v", err)
	}
}
