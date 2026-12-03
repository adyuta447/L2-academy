package seed

import (
	"errors"
	"fmt"

	"github.com/l2-academy/backend/internal/models"
	"gorm.io/gorm"
)

// demoPretestKey names siswa1's seeded sitting, so re-seeding does not add another.
const demoPretestKey = "00000000-0000-4000-8000-000000000001"

// demoPretestRules are placeholders for development. The L2 team has to supply the approved mapping.
var demoPretestRules = []models.LevelRule{{Level: "A2", MinPercent: 25}, {Level: "B1", MinPercent: 50}, {Level: "B2", MinPercent: 75}, {Level: "C1", MinPercent: 100}}

// seedDemoPretest creates a four-question placement test and gives siswa1 a B1 result. Never runs in production.
func seedDemoPretest(tx *gorm.DB, opts Options) error {
	var set models.PracticeSet
	err := tx.Where("skill = ?", models.SkillPretest).Order("id").Take(&set).Error
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		now := opts.now()
		set = models.PracticeSet{Skill: models.SkillPretest, Title: "Development placement test", LevelRules: demoPretestRules, PublishedAt: &now, Active: true}
		if err := tx.Create(&set).Error; err != nil {
			return fmt.Errorf("create pretest: %w", err)
		}

		var questions []models.PracticeQuestion
		for i, q := range []struct {
			prompt  string
			options []string
			correct int
		}{
			{"She ___ to school every day.", []string{"go", "goes", "going", "gone"}, 1},
			{"I have lived here ___ 2020.", []string{"for", "from", "since", "at"}, 2},
			{"If it rains, we ___ at home.", []string{"will stay", "stayed", "would stayed", "staying"}, 0},
			{"The report ___ by Friday.", []string{"must finish", "must be finished", "must finishing", "must have finish"}, 1},
		} {
			correct := q.correct
			questions = append(questions, models.PracticeQuestion{
				SetID: set.ID, Position: i + 1, Type: models.QuestionMCQ, Prompt: q.prompt, Options: q.options,
				CorrectIndex: &correct, Accepted: []string{}, Explanation: "Development content.",
			})
		}
		if err := tx.Create(&questions).Error; err != nil {
			return fmt.Errorf("create pretest questions: %w", err)
		}
	case err != nil:
		return fmt.Errorf("find pretest: %w", err)
	}

	level := "B1"

	return tx.Exec(`
		INSERT INTO practice_attempts (user_id, set_id, key, answers, score, total, level, submitted_at)
		SELECT id, ?, ?, '[]', 2, 4, ?, ? FROM users WHERE email = 'siswa1@l2-academy.test'
		ON CONFLICT DO NOTHING`, set.ID, demoPretestKey, level, opts.now()).Error
}
