package models

import "time"

// Lesson is one learn-page lesson. Its id encodes level and position (e.g. 304 = 3rd level, 4th lesson).
type Lesson struct {
	ID       uint
	Level    string
	Position int
	Skill    string
	Title    string
	Minutes  int
	Intro    string
	Audio    *string
	Sections []LessonSection `gorm:"type:jsonb;serializer:json"`
}

// TableName implements gorm's Tabler.
func (Lesson) TableName() string { return "lessons" }

// LessonSection is a heading with paragraphs.
type LessonSection struct {
	Heading string   `json:"heading"`
	Body    []string `json:"body"`
}

// LessonQuizQuestion is a multiple-choice question. CorrectIndex never leaves the server before a quiz is submitted.
type LessonQuizQuestion struct {
	ID           uint
	LessonID     uint
	Position     int
	Prompt       string
	Options      []string `gorm:"type:jsonb;serializer:json"`
	CorrectIndex int
}

// TableName implements gorm's Tabler.
func (LessonQuizQuestion) TableName() string { return "lesson_quiz_questions" }

// LessonProgress is one user's state on one lesson.
type LessonProgress struct {
	UserID       uint `gorm:"primaryKey"`
	LessonID     uint `gorm:"primaryKey"`
	LastViewedAt *time.Time
	QuizAttempts int
	BestScore    int
	CompletedAt  *time.Time
	UpdatedAt    time.Time
}

// TableName implements gorm's Tabler.
func (LessonProgress) TableName() string { return "lesson_progress" }

// AccessGrant is a subscription plan or private class a user holds until EndsAt.
type AccessGrant struct {
	ID        uint
	UserID    uint
	Kind      string
	Plan      *string
	ClassName *string
	EndsAt    time.Time
	CreatedAt time.Time
}

// TableName implements gorm's Tabler.
func (AccessGrant) TableName() string { return "access_grants" }

// Post is a blog post shown on the dashboard.
type Post struct {
	ID          uint
	Slug        string
	Title       string
	Excerpt     string
	Category    string
	Image       string
	Alt         string
	IsFeatured  bool
	PublishedAt time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// TableName implements gorm's Tabler.
func (Post) TableName() string { return "posts" }
