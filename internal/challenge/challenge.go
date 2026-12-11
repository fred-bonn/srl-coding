// Package challenge picks challenges for topic reviews. Unseen
// challenges are matched to the learner's level, with a chance of
// generating a fresh one even when the pool has plenty — so the pool
// keeps growing with real usage.
package challenge

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"math/rand"

	"github.com/google/uuid"

	"github.com/fred-bonn/srlcode/internal/challengegen"
	"github.com/fred-bonn/srlcode/internal/database"
	"github.com/fred-bonn/srlcode/internal/difficulty"
)

type Picker struct {
	db  database.Querier
	gen challengegen.Generator

	// NewChance is the probability of generating a fresh challenge even
	// when the pool has unseen ones. Zero disables it.
	NewChance float64
}

func NewPicker(db database.Querier, gen challengegen.Generator) *Picker {
	return &Picker{db: db, gen: gen}
}

// ReviewChallenge returns the ID of a challenge to review topicID with.
func (p *Picker) ReviewChallenge(ctx context.Context, userID, topicID uuid.UUID) (uuid.UUID, error) {
	unseen, err := p.db.ListUnseenChallengesForTopic(ctx, database.ListUnseenChallengesForTopicParams{
		UserID:  userID,
		TopicID: topicID,
	})
	if err != nil {
		return uuid.Nil, fmt.Errorf("listing unseen challenges: %w", err)
	}
	if p.gen != nil && len(unseen) > 0 && rand.Float64() < p.NewChance {
		if id, err := p.generate(ctx, topicID); err == nil {
			return id, nil
		}
		// Generation failed; fall back to the pool.
	}
	if len(unseen) > 0 {
		return p.match(ctx, userID, topicID, unseen)
	}
	if p.gen != nil {
		return p.generate(ctx, topicID)
	}

	// No generator configured: fall back to reusing a seen challenge.
	seen, err := p.db.ListChallengesForTopic(ctx, topicID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("listing challenges: %w", err)
	}
	if len(seen) == 0 {
		return uuid.Nil, fmt.Errorf("no challenges for topic and no generator configured")
	}
	return p.match(ctx, userID, topicID, seen)
}

// match picks the candidate whose estimated difficulty is closest to
// the learner's level; exact ties break randomly.
func (p *Picker) match(ctx context.Context, userID, topicID uuid.UUID, candidates []database.Challenge) (uuid.UUID, error) {
	stats, err := p.db.ListChallengeStatsForTopic(ctx, topicID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("listing challenge stats: %w", err)
	}
	statOf := make(map[uuid.UUID]database.ListChallengeStatsForTopicRow, len(stats))
	for _, stat := range stats {
		statOf[stat.ID] = stat
	}
	level, err := p.level(ctx, userID, topicID)
	if err != nil {
		return uuid.Nil, err
	}

	var best []uuid.UUID
	bestGap := math.MaxFloat64
	for _, candidate := range candidates {
		stat := statOf[candidate.ID]
		gap := math.Abs(difficulty.Challenge(float64(candidate.Difficulty), int(stat.Attempts), stat.PassRate) - level)
		switch {
		case gap < bestGap:
			best, bestGap = []uuid.UUID{candidate.ID}, gap
		case gap == bestGap:
			best = append(best, candidate.ID)
		}
	}
	return best[rand.Intn(len(best))], nil
}

// level estimates the learner's level: the topic's lesson difficulty as
// the prior, blended with the average difficulty they have completed.
func (p *Picker) level(ctx context.Context, userID, topicID uuid.UUID) (float64, error) {
	prior := 5.0
	lesson, lessonErr := p.db.GetLessonByTopic(ctx, topicID)
	if lessonErr != nil && !errors.Is(lessonErr, sql.ErrNoRows) {
		return 0, fmt.Errorf("loading lesson: %w", lessonErr)
	}
	if lessonErr == nil {
		if challenge, err := p.db.GetChallenge(ctx, lesson.ChallengeID); err == nil {
			prior = float64(challenge.Difficulty)
		}
	}
	stats, err := p.db.GetUserAttemptStats(ctx, userID)
	if err != nil {
		return 0, fmt.Errorf("loading user stats: %w", err)
	}
	return difficulty.Level(prior, int(stats.Attempts), stats.AvgDifficulty), nil
}

func (p *Picker) generate(ctx context.Context, topicID uuid.UUID) (uuid.UUID, error) {
	topic, err := p.db.GetTopic(ctx, topicID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("loading topic: %w", err)
	}
	existing, err := p.db.ListChallengesForTopic(ctx, topicID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("listing challenges: %w", err)
	}
	// Most recent first, capped so the prompt stays small.
	avoid := make([]string, 0, len(existing))
	for i, challenge := range existing {
		if i >= 8 {
			break
		}
		avoid = append(avoid, challenge.Assignment)
	}
	generated, err := p.gen.GenerateChallenge(ctx, topic.Name, avoid)
	if err != nil {
		return uuid.Nil, fmt.Errorf("generating challenge: %w", err)
	}
	stored, err := p.db.CreateChallenge(ctx, database.CreateChallengeParams{
		Assignment:   generated.Assignment,
		StartCode:    generated.StartCode,
		TestCode:     generated.TestCode,
		SolutionCode: generated.SolutionCode,
		Difficulty:   int32(generated.Difficulty),
	})
	if err != nil {
		return uuid.Nil, fmt.Errorf("storing challenge: %w", err)
	}
	for _, name := range generated.Topics {
		linked, err := p.db.CreateTopic(ctx, name)
		if err != nil {
			return uuid.Nil, fmt.Errorf("creating topic %s: %w", name, err)
		}
		if err := p.db.EnsureChallengeTopic(ctx, database.EnsureChallengeTopicParams{
			ChallengeID: stored.ID,
			TopicID:     linked.ID,
		}); err != nil {
			return uuid.Nil, fmt.Errorf("linking challenge to topic %s: %w", name, err)
		}
	}
	return stored.ID, nil
}
