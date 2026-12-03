package models

import "time"

// MaterialSkills are the skills a video material can teach.
var MaterialSkills = []string{"listening", "reading", "writing"}

// Lesson is one material: a video, optional notes and a three-question quiz, ordered by skill, level and position.
type Lesson struct {
	ID       uint            `gorm:"primaryKey"`
	Level    string          `gorm:"type:varchar(2);not null;uniqueIndex:lessons_skill_level_position_key,priority:2;check:lessons_level_check,level IN ('A1','A2','B1','B2','C1')"`
	Position int             `gorm:"type:smallint;not null;uniqueIndex:lessons_skill_level_position_key,priority:3;check:lessons_position_check,position > 0"`
	Skill    string          `gorm:"type:varchar(10);not null;uniqueIndex:lessons_skill_level_position_key,priority:1;check:lessons_skill_check,skill IN ('listening','reading','writing','speaking')"`
	Title    string          `gorm:"type:varchar(255);not null"`
	Minutes  int             `gorm:"type:smallint;not null;check:lessons_minutes_check,minutes > 0"`
	Intro    string          `gorm:"type:text;not null"`
	Audio    *string         `gorm:"type:varchar(255)"`
	Sections []LessonSection `gorm:"type:jsonb;serializer:json;not null;default:'[]'"`
	// VideoPath is a storage key, never a URL: students only reach the file through the checked endpoint.
	VideoPath    *string   `gorm:"type:varchar(255)"`
	VideoSeconds *int      `gorm:"type:integer;check:lessons_video_seconds_check,video_seconds > 0"`
	Published    bool      `gorm:"not null;default:false"`
	CreatedAt    time.Time `gorm:"not null;default:now()"`
	UpdatedAt    time.Time `gorm:"not null;default:now()"`
}

// TableName implements gorm's Tabler.
func (Lesson) TableName() string { return "lessons" }

// LessonSection is a heading with paragraphs.
type LessonSection struct {
	Heading string   `json:"heading"`
	Body    []string `json:"body"`
}

// LessonQuizQuestion is a multiple-choice question. CorrectIndex and Explanation stay on the server until the
// student has answered that question.
type LessonQuizQuestion struct {
	ID           uint     `gorm:"primaryKey"`
	LessonID     uint     `gorm:"not null;uniqueIndex:lesson_quiz_questions_lesson_id_position_key,priority:1"`
	Position     int      `gorm:"type:smallint;not null;uniqueIndex:lesson_quiz_questions_lesson_id_position_key,priority:2"`
	Prompt       string   `gorm:"type:text;not null"`
	Options      []string `gorm:"type:jsonb;serializer:json;not null"` // 2..6 strings
	CorrectIndex int      `gorm:"type:smallint;not null;check:lesson_quiz_questions_correct_index_check,correct_index >= 0"`
	Explanation  string   `gorm:"type:text;not null;default:''"`

	Lesson *Lesson `gorm:"constraint:lesson_quiz_questions_lesson_id_fkey,OnDelete:CASCADE" json:"-"`
}

// TableName implements gorm's Tabler.
func (LessonQuizQuestion) TableName() string { return "lesson_quiz_questions" }

// LessonProgress is one user's state on one material. CompletedAt needs both the watched video and three answers.
type LessonProgress struct {
	UserID       uint `gorm:"primaryKey;autoIncrement:false"`
	LessonID     uint `gorm:"primaryKey;autoIncrement:false;index:lesson_progress_lesson_id_idx"`
	LastViewedAt *time.Time
	// Watched are the merged [from, to) seconds of the video the client reported.
	Watched          [][2]int `gorm:"type:jsonb;serializer:json;not null;default:'[]'"`
	VideoStartedAt   *time.Time
	VideoCompletedAt *time.Time
	CompletedAt      *time.Time
	UpdatedAt        time.Time `gorm:"not null;default:now()"`

	User   *User   `gorm:"constraint:lesson_progress_user_id_fkey,OnDelete:CASCADE" json:"-"`
	Lesson *Lesson `gorm:"constraint:lesson_progress_lesson_id_fkey,OnDelete:CASCADE" json:"-"`
}

// TableName implements gorm's Tabler.
func (LessonProgress) TableName() string { return "lesson_progress" }

// LessonQuizAnswer is the one answer a user gave to a question; the primary key stops a second one counting.
type LessonQuizAnswer struct {
	UserID     uint      `gorm:"primaryKey;autoIncrement:false"`
	QuestionID uint      `gorm:"primaryKey;autoIncrement:false;index:lesson_quiz_answers_question_id_idx"`
	Selected   int       `gorm:"type:smallint;not null"`
	IsCorrect  bool      `gorm:"not null"`
	AnsweredAt time.Time `gorm:"not null"`

	User     *User               `gorm:"constraint:lesson_quiz_answers_user_id_fkey,OnDelete:CASCADE" json:"-"`
	Question *LessonQuizQuestion `gorm:"constraint:lesson_quiz_answers_question_id_fkey,OnDelete:CASCADE" json:"-"`
}

// TableName implements gorm's Tabler.
func (LessonQuizAnswer) TableName() string { return "lesson_quiz_answers" }

// ActivityDay counts what a user did on one business day (streaks and the dashboard heat map).
type ActivityDay struct {
	UserID uint      `gorm:"primaryKey;autoIncrement:false"`
	Day    time.Time `gorm:"type:date;primaryKey;index:activity_days_day_idx"`
	Count  int       `gorm:"type:integer;not null;default:0;check:activity_days_count_check,count >= 0"`

	User *User `gorm:"constraint:activity_days_user_id_fkey,OnDelete:CASCADE" json:"-"`
}

// TableName implements gorm's Tabler.
func (ActivityDay) TableName() string { return "activity_days" }

// Post is a blog post shown on the dashboard.
type Post struct {
	ID          uint      `gorm:"primaryKey"`
	Slug        string    `gorm:"type:varchar(255);not null;unique"`
	Title       string    `gorm:"type:varchar(255);not null"`
	Excerpt     string    `gorm:"type:text;not null"`
	Category    string    `gorm:"type:varchar(100);not null"`
	Body        string    `gorm:"type:text;not null;default:''"`
	Image       string    `gorm:"type:varchar(255);not null"`
	Alt         string    `gorm:"type:varchar(255);not null"`
	IsFeatured  bool      `gorm:"not null;default:false"`
	PublishedAt time.Time `gorm:"not null;default:now();index:posts_featured_idx,sort:desc,where:is_featured"`
	CreatedAt   time.Time `gorm:"not null;default:now()"`
	UpdatedAt   time.Time `gorm:"not null;default:now()"`
}

// TableName implements gorm's Tabler.
func (Post) TableName() string { return "posts" }
