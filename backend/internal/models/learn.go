package models

import "time"

// Lesson is one learn-page lesson. Its id encodes level and position (e.g. 304 = 3rd level, 4th lesson).
type Lesson struct {
	ID        uint            `gorm:"primaryKey"`
	Level     string          `gorm:"type:varchar(2);not null;uniqueIndex:lessons_level_position_key,priority:1;check:lessons_level_check,level IN ('A1','A2','B1','B2','C1')"`
	Position  int             `gorm:"type:smallint;not null;uniqueIndex:lessons_level_position_key,priority:2;check:lessons_position_check,position > 0"`
	Skill     string          `gorm:"type:varchar(10);not null;check:lessons_skill_check,skill IN ('listening','reading','writing','speaking')"`
	Title     string          `gorm:"type:varchar(255);not null"`
	Minutes   int             `gorm:"type:smallint;not null;check:lessons_minutes_check,minutes > 0"`
	Intro     string          `gorm:"type:text;not null"`
	Audio     *string         `gorm:"type:varchar(255)"`
	Sections  []LessonSection `gorm:"type:jsonb;serializer:json;not null;default:'[]'"`
	CreatedAt time.Time       `gorm:"not null;default:now()"`
	UpdatedAt time.Time       `gorm:"not null;default:now()"`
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
	ID           uint     `gorm:"primaryKey"`
	LessonID     uint     `gorm:"not null;uniqueIndex:lesson_quiz_questions_lesson_id_position_key,priority:1"`
	Position     int      `gorm:"type:smallint;not null;uniqueIndex:lesson_quiz_questions_lesson_id_position_key,priority:2"`
	Prompt       string   `gorm:"type:text;not null"`
	Options      []string `gorm:"type:jsonb;serializer:json;not null"` // 2..6 strings
	CorrectIndex int      `gorm:"type:smallint;not null;check:lesson_quiz_questions_correct_index_check,correct_index >= 0"`

	Lesson *Lesson `gorm:"constraint:lesson_quiz_questions_lesson_id_fkey,OnDelete:CASCADE" json:"-"`
}

// TableName implements gorm's Tabler.
func (LessonQuizQuestion) TableName() string { return "lesson_quiz_questions" }

// LessonProgress is one user's state on one lesson.
type LessonProgress struct {
	UserID       uint `gorm:"primaryKey;autoIncrement:false"`
	LessonID     uint `gorm:"primaryKey;autoIncrement:false;index:lesson_progress_lesson_id_idx"`
	LastViewedAt *time.Time
	QuizAttempts int `gorm:"type:integer;not null;default:0"`
	BestScore    int `gorm:"type:smallint;not null;default:0"`
	CompletedAt  *time.Time
	UpdatedAt    time.Time `gorm:"not null;default:now()"`

	User   *User   `gorm:"constraint:lesson_progress_user_id_fkey,OnDelete:CASCADE" json:"-"`
	Lesson *Lesson `gorm:"constraint:lesson_progress_lesson_id_fkey,OnDelete:CASCADE" json:"-"`
}

// TableName implements gorm's Tabler.
func (LessonProgress) TableName() string { return "lesson_progress" }

// ActivityDay counts what a user did on one business day (streaks and the dashboard heat map).
type ActivityDay struct {
	UserID uint      `gorm:"primaryKey;autoIncrement:false"`
	Day    time.Time `gorm:"type:date;primaryKey;index:activity_days_day_idx"`
	Count  int       `gorm:"type:integer;not null;default:0;check:activity_days_count_check,count >= 0"`

	User *User `gorm:"constraint:activity_days_user_id_fkey,OnDelete:CASCADE" json:"-"`
}

// TableName implements gorm's Tabler.
func (ActivityDay) TableName() string { return "activity_days" }

// AccessGrant is a subscription plan or private class a user holds until EndsAt.
type AccessGrant struct {
	ID        uint      `gorm:"primaryKey"`
	UserID    uint      `gorm:"not null;index:access_grants_user_id_ends_at_idx,priority:1"`
	Kind      string    `gorm:"type:varchar(20);not null;check:access_grants_kind_check,kind IN ('subscription','private_class')"`
	Plan      *string   `gorm:"type:varchar(100)"`
	ClassName *string   `gorm:"type:varchar(255);check:access_grants_check,(kind = 'subscription' AND plan IS NOT NULL) OR (kind = 'private_class' AND class_name IS NOT NULL)"`
	EndsAt    time.Time `gorm:"not null;index:access_grants_user_id_ends_at_idx,priority:2,sort:desc"`
	CreatedAt time.Time `gorm:"not null;default:now()"`

	User *User `gorm:"constraint:access_grants_user_id_fkey,OnDelete:CASCADE" json:"-"`
}

// TableName implements gorm's Tabler.
func (AccessGrant) TableName() string { return "access_grants" }

// Post is a blog post shown on the dashboard.
type Post struct {
	ID          uint      `gorm:"primaryKey"`
	Slug        string    `gorm:"type:varchar(255);not null;unique"`
	Title       string    `gorm:"type:varchar(255);not null"`
	Excerpt     string    `gorm:"type:text;not null"`
	Category    string    `gorm:"type:varchar(100);not null"`
	Image       string    `gorm:"type:varchar(255);not null"`
	Alt         string    `gorm:"type:varchar(255);not null"`
	IsFeatured  bool      `gorm:"not null;default:false"`
	PublishedAt time.Time `gorm:"not null;default:now();index:posts_featured_idx,sort:desc,where:is_featured"`
	CreatedAt   time.Time `gorm:"not null;default:now()"`
	UpdatedAt   time.Time `gorm:"not null;default:now()"`
}

// TableName implements gorm's Tabler.
func (Post) TableName() string { return "posts" }
