package seed

import (
	_ "embed"
	"fmt"
	"time"

	"github.com/l2-academy/backend/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type lessonSeed struct{ skill, title string }

// lessonSeeds mirrors frontend demo-learn.ts so ids and titles match the demo exactly.
// The id of the i-th lesson (0-based) of level L (0-based) is (L+1)*100 + i + 1.
var lessonSeeds = [][]lessonSeed{
	{{"listening", "Greetings and introductions"}, {"reading", "Signs and short notices"}, {"writing", "Filling in a simple form"}, {"speaking", "Talking about your day"}},
	{{"listening", "Directions in a city"}, {"reading", "Messages from friends"}, {"writing", "A short email invitation"}, {"speaking", "Ordering food and drinks"}},
	{
		{"listening", "Main idea in short talks"}, {"reading", "Finding the topic sentence"}, {"writing", "Linking ideas with connectors"},
		{"listening", "Main idea in short conversations"}, {"reading", "Guessing words from context"}, {"speaking", "Giving reasons for an opinion"},
		{"writing", "A paragraph with one clear point"}, {"listening", "Details and numbers in announcements"},
	},
	{
		{"reading", "Inference in academic texts"}, {"listening", "Following a lecture"}, {"writing", "Comparing two viewpoints"},
		{"speaking", "Discussing pros and cons"}, {"reading", "Reference words in long passages"},
	},
	{{"reading", "Author purpose and tone"}, {"listening", "Implied meaning in discussions"}, {"writing", "An argument essay outline"}, {"speaking", "Presenting a short case"}},
}

var levelNames = []string{"A1", "A2", "B1", "B2", "C1"}

const lessonIntro = "Find the one point a speaker wants you to remember, and skip the details that only support it."

var lessonSections = []models.LessonSection{
	{Heading: "What the main idea is", Body: []string{
		"The main idea is the one point the speaker wants you to leave with. Every example, number and story in the talk is there to support it.",
		`In TOEFL ITP Listening, main idea questions often start with "What is the talk mainly about?" or "What is the main topic of the conversation?"`,
	}},
	{Heading: "Where to listen for it", Body: []string{
		`Speakers usually state the topic in the first few sentences, then come back to it at the end. Signal phrases such as "today I want to talk about" or "the key thing is" point straight at it.`,
		"If you miss the opening, listen for the idea that keeps coming back. Details change, the main idea does not.",
	}},
	{Heading: "Avoiding the detail trap", Body: []string{
		"Wrong answers are often true statements from the talk that only cover one example. Ask yourself whether the choice could be the title of the whole talk. If it only fits one minute of it, it is a detail.",
	}},
}

var quizSeeds = []struct {
	prompt      string
	options     []string
	correct     int
	explanation string
}{
	{"What is the main idea of a talk usually tied to?",
		[]string{"The first example the speaker gives", "The point the speaker keeps returning to", "The longest sentence in the talk", "The last word the speaker says"}, 1,
		"The main idea is the point everything else supports, so the speaker comes back to it."},
	{`A speaker says "The key thing to remember is..." What should you do?`,
		[]string{"Ignore it, it is filler", "Write down the number that follows", "Treat what follows as a likely main point", "Wait for the next speaker"}, 2,
		"That phrase announces that an important point follows."},
	{"Which answer choice is usually a trap in main idea questions?",
		[]string{"A choice that is true but only covers one detail", "A choice that sums up the whole talk", "A choice that uses simple words", "A choice that repeats the question"}, 0,
		"A true detail can still be wrong when the question asks about the whole talk."},
}

func seedLessons(tx *gorm.DB) error {
	var lessons []models.Lesson
	var questions []models.LessonQuizQuestion

	for li, level := range lessonSeeds {
		for i, s := range level {
			id := uint((li+1)*100 + i + 1)
			lessons = append(lessons, models.Lesson{
				ID: id, Level: levelNames[li], Position: i + 1, Skill: s.skill, Title: s.title,
				Minutes: 8 + (i*5)%9, Intro: lessonIntro, Sections: lessonSections,
			})

			for qi, q := range quizSeeds {
				questions = append(questions, models.LessonQuizQuestion{LessonID: id, Position: qi + 1, Prompt: q.prompt, Options: q.options, CorrectIndex: q.correct, Explanation: q.explanation})
			}
		}
	}

	err := tx.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns([]string{"level", "position", "skill", "title", "minutes", "intro", "sections"}),
	}).Create(&lessons).Error
	if err != nil {
		return fmt.Errorf("upsert lessons: %w", err)
	}

	// Explicit ids do not advance the sequence, so a later admin-created lesson would collide without this.
	if err := tx.Exec(`SELECT setval('lessons_id_seq', (SELECT max(id) FROM lessons))`).Error; err != nil {
		return fmt.Errorf("advance lessons sequence: %w", err)
	}

	err = tx.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "lesson_id"}, {Name: "position"}},
		DoUpdates: clause.AssignmentColumns([]string{"prompt", "options", "correct_index", "explanation"}),
	}).Create(&questions).Error
	if err != nil {
		return fmt.Errorf("upsert quiz questions: %w", err)
	}

	return nil
}

func seedPosts(tx *gorm.DB, now time.Time) error {
	posts := []models.Post{
		{Slug: "listening-habits", Title: "Five habits that lift your listening score", Excerpt: "Short daily drills beat long weekend sessions.",
			Body: "Development article body.", Category: "Listening", Image: "/images/landing/1.jpg", Alt: "A student working on a laptop", IsFeatured: true, PublishedAt: now.AddDate(0, 0, -1)},
		{Slug: "toefl-structure", Title: "How the TOEFL ITP structure section works", Excerpt: "What each question type is really testing.",
			Body: "Development article body.", Category: "TOEFL ITP", Image: "/images/landing/5.jpg", Alt: "A laptop on a wooden desk", IsFeatured: true, PublishedAt: now.AddDate(0, 0, -2)},
	}

	// published_at is left alone on conflict so re-seeding never reshuffles the order.
	err := tx.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "slug"}},
		DoUpdates: clause.AssignmentColumns([]string{"title", "excerpt", "category", "image", "alt", "is_featured", "body"}),
	}).Create(&posts).Error
	if err != nil {
		return fmt.Errorf("upsert posts: %w", err)
	}

	return nil
}

// seedDemoLearner gives siswa1 progress, a plan and a 140-day activity history. Never runs in production.
func seedDemoLearner(tx *gorm.DB, opts Options) error {
	var user models.User
	err := tx.Where("email = ?", "siswa1@l2-academy.test").Take(&user).Error
	if err != nil {
		return fmt.Errorf("find siswa1: %w", err)
	}

	now := opts.now()

	// A1, A2 and the first three B1 lessons are done; 304 is the one being worked on.
	err = tx.Exec(`
		INSERT INTO lesson_progress (user_id, lesson_id, last_viewed_at, completed_at, updated_at)
		SELECT ?, id, ?, ?, ? FROM lessons WHERE level IN ('A1', 'A2') OR (level = 'B1' AND position <= 3)
		ON CONFLICT DO NOTHING`, user.ID, now.AddDate(0, 0, -1), now.AddDate(0, 0, -1), now).Error
	if err != nil {
		return fmt.Errorf("seed progress: %w", err)
	}

	err = tx.Exec(`
		INSERT INTO lesson_progress (user_id, lesson_id, last_viewed_at, updated_at) VALUES (?, 304, ?, ?)
		ON CONFLICT DO NOTHING`, user.ID, now, now).Error
	if err != nil {
		return fmt.Errorf("seed current lesson: %w", err)
	}

	err = tx.Exec(`
		INSERT INTO access_grants (user_id, kind, plan, starts_at, ends_at)
		SELECT ?, 'subscription', 'Pro D', ?, ? WHERE NOT EXISTS (SELECT 1 FROM access_grants WHERE user_id = ?)`,
		user.ID, now.AddDate(0, -3, 0), now.AddDate(0, 3, 0), user.ID).Error
	if err != nil {
		return fmt.Errorf("seed access: %w", err)
	}

	y, m, d := now.In(opts.location()).Date()
	today := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	for day := range activityDays {
		count := 0
		if day%9 != 0 {
			count = (day * 7) % 4
		}
		if count == 0 {
			continue
		}

		date := today.AddDate(0, 0, day-(activityDays-1)).Format(time.DateOnly)
		err := tx.Exec(`INSERT INTO activity_days (user_id, day, count) VALUES (?, ?::date, ?) ON CONFLICT DO NOTHING`, user.ID, date, count).Error
		if err != nil {
			return fmt.Errorf("seed activity: %w", err)
		}
	}

	return nil
}

const activityDays = 140

// The placeholder is a four-second black clip, so development has materials that can be watched and completed.
const (
	placeholderVideoKey     = "video/placeholder.mp4"
	placeholderVideoSeconds = 4
)

//go:embed data/placeholder.mp4
var placeholderVideo []byte

// seededLessonIDs are the ids seedLessons writes.
func seededLessonIDs() []uint {
	var ids []uint
	for li, level := range lessonSeeds {
		for i := range level {
			ids = append(ids, uint((li+1)*100+i+1))
		}
	}

	return ids
}

// publishDevLessons gives seeded materials without a video the placeholder and publishes them. Never runs in
// production, and never touches a material that already has a video.
func publishDevLessons(tx *gorm.DB) error {
	return tx.Model(&models.Lesson{}).
		Where("id IN ? AND video_path IS NULL AND skill IN ?", seededLessonIDs(), models.MaterialSkills).
		Updates(map[string]any{"video_path": placeholderVideoKey, "video_seconds": placeholderVideoSeconds, "published": true}).Error
}
