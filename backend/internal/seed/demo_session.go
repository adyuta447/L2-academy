package seed

import (
	"context"
	"fmt"
	"time"

	"github.com/l2-academy/backend/internal/models"
	"github.com/l2-academy/backend/internal/repositories"
	"github.com/l2-academy/backend/internal/services"
	"gorm.io/gorm"
)

// demoCorrect is how many questions of each section the demo attempt answers correctly; the rest stay blank.
// With the estimate tables that is 53/54/53, a total of 533 and a B1 placement, matching the demo learner's lessons.
var demoCorrect = [3]int{30, 25, 30}

// seedDemoSession gives siswa1 one finished attempt two days ago, played through the real attempt service so the
// result, evaluation, history, dashboard level and admin statistics all have something true to show.
// It does nothing if siswa1 already has a finished attempt. Never runs in production.
func seedDemoSession(ctx context.Context, tx *gorm.DB, opts Options) error {
	var user models.User
	if err := tx.Where("email = ?", "siswa1@l2-academy.test").Take(&user).Error; err != nil {
		return fmt.Errorf("find siswa1: %w", err)
	}

	var done int64
	if err := tx.Model(&models.TryoutToeflItpSession{}).Where("user_id = ? AND status = 'completed'", user.ID).Count(&done).Error; err != nil {
		return fmt.Errorf("count finished attempts: %w", err)
	}
	if done > 0 {
		return nil
	}

	clock := opts.now().AddDate(0, 0, -2)
	svc := &services.TryoutToeflItpService{Store: repositories.New(tx), Now: func() time.Time { return clock }, Location: opts.location()}

	token, _, err := svc.Start(ctx, user.ID, itp01Code)
	if err != nil {
		return fmt.Errorf("start demo attempt: %w", err)
	}

	for position := 1; position <= 3; position++ {
		var section struct{ ID uint }
		if err := tx.Raw(`SELECT s.id FROM tryout_sections s JOIN tryouts t ON t.id = s.tryout_id WHERE t.code = ? AND s.position = ?`, itp01Code, position).Scan(&section).Error; err != nil {
			return fmt.Errorf("find section %d: %w", position, err)
		}

		var questions []struct {
			ID        uint
			AnswerKey string
		}
		err := tx.Raw(`SELECT id, answer_key FROM questions WHERE section_id = ? ORDER BY position, id LIMIT ?`, section.ID, demoCorrect[position-1]).Scan(&questions).Error
		if err != nil {
			return fmt.Errorf("load section %d questions: %w", position, err)
		}

		clock = clock.Add(10 * time.Minute)
		for i, q := range questions {
			key := q.AnswerKey
			if _, err := svc.SaveAnswer(ctx, user.ID, token, services.Answer{QuestionID: q.ID, Answer: &key, TimeSpentSeconds: 30}, i); err != nil {
				return fmt.Errorf("answer %d of section %d: %w", i, position, err)
			}
		}

		if position == 3 {
			clock = clock.Add(10 * time.Minute)
			if _, err := svc.Finish(ctx, user.ID, token, nil); err != nil {
				return fmt.Errorf("finish demo attempt: %w", err)
			}

			break
		}

		// Leave the section, take the break, start the next one.
		clock = clock.Add(5 * time.Minute)
		if _, err := svc.NextSection(ctx, user.ID, token, section.ID, nil); err != nil {
			return fmt.Errorf("leave section %d: %w", position, err)
		}
		clock = clock.Add(time.Minute)
		if _, err := svc.NextSection(ctx, user.ID, token, section.ID, nil); err != nil {
			return fmt.Errorf("start section %d: %w", position+1, err)
		}
	}

	return nil
}
