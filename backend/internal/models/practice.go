package models

import "time"

// Practice set skills. "pretest" is the placement test; it is not listed as practice.
const (
	SkillListening         = "listening"
	SkillReading           = "reading"
	SkillStructure         = "structure"          // Writing: Structure
	SkillWrittenExpression = "written_expression" // Writing: essay prompts, not graded
	SkillSpeaking          = "speaking"           // category only until the format is specified
	SkillPretest           = "pretest"

	QuestionMCQ       = "mcq"
	QuestionFillBlank = "fill_blank"
)

// PracticeSkills are the categories a student browses.
var PracticeSkills = []string{SkillListening, SkillReading, SkillStructure, SkillWrittenExpression, SkillSpeaking}

// GradableSkills are the practice categories with a final submission; progress counts these sets.
var GradableSkills = []string{SkillListening, SkillReading, SkillStructure}

// LevelRule gives Level to a score of at least MinPercent. Below every rule is A1.
type LevelRule struct {
	Level      string `json:"level"`
	MinPercent int    `json:"min_percent"`
}

// PracticeSet is one version of an exercise: a stimulus with its questions, or a writing prompt.
// From its first publication the content never changes, so stored results and PDFs stay true to it.
type PracticeSet struct {
	ID    uint   `gorm:"primaryKey"`
	Skill string `gorm:"type:varchar(20);not null;index;check:practice_sets_skill_check,skill IN ('listening','reading','structure','written_expression','speaking','pretest')"`
	Title string `gorm:"type:varchar(255);not null"`
	// Passage is the reading text, the writing prompt, or instructions, depending on the skill.
	Passage    *string     `gorm:"type:text"`
	AudioPath  *string     `gorm:"type:varchar(255)"` // storage key
	Transcript *string     `gorm:"type:text"`
	LevelRules []LevelRule `gorm:"type:jsonb;serializer:json;not null;default:'[]'"`
	// PublishedAt is set by the first activation and freezes the content; Active only decides visibility.
	PublishedAt *time.Time
	Active      bool      `gorm:"not null;default:false"`
	CreatedAt   time.Time `gorm:"not null;default:now()"`
	UpdatedAt   time.Time `gorm:"not null;default:now()"`
}

// TableName implements gorm's Tabler.
func (PracticeSet) TableName() string { return "practice_sets" }

// PracticeQuestion is a multiple-choice or fill-in-the-blank item with its key.
type PracticeQuestion struct {
	ID       uint     `gorm:"primaryKey"`
	SetID    uint     `gorm:"not null;uniqueIndex:practice_questions_set_id_position_key,priority:1"`
	Position int      `gorm:"type:smallint;not null;uniqueIndex:practice_questions_set_id_position_key,priority:2"`
	Type     string   `gorm:"type:varchar(12);not null;check:practice_questions_type_check,type IN ('mcq','fill_blank')"`
	Prompt   string   `gorm:"type:text;not null"`
	Options  []string `gorm:"type:jsonb;serializer:json;not null;default:'[]'"` // mcq
	// CorrectIndex is the key of an mcq; Accepted lists the right fillings of a blank.
	CorrectIndex *int     `gorm:"type:smallint"`
	Accepted     []string `gorm:"type:jsonb;serializer:json;not null;default:'[]'"`
	Explanation  string   `gorm:"type:text;not null;default:''"`

	Set *PracticeSet `gorm:"constraint:practice_questions_set_id_fkey,OnDelete:CASCADE" json:"-"`
}

// TableName implements gorm's Tabler.
func (PracticeQuestion) TableName() string { return "practice_questions" }

// GradedAnswer is one submitted answer and its mark.
type GradedAnswer struct {
	QuestionID uint    `json:"question_id"`
	Selected   *int    `json:"selected"`
	Text       *string `json:"text"`
	Correct    bool    `json:"correct"`
}

// PracticeAttempt is a final submission. There are no drafts: an abandoned exercise leaves no row.
type PracticeAttempt struct {
	ID     uint `gorm:"primaryKey"`
	UserID uint `gorm:"not null;uniqueIndex:practice_attempts_user_id_key_key,priority:1"`
	SetID  uint `gorm:"not null;index:practice_attempts_set_id_idx"`
	// Key is chosen by the client for one sitting; sending it again returns this row instead of a new result.
	Key         string         `gorm:"type:uuid;not null;uniqueIndex:practice_attempts_user_id_key_key,priority:2"`
	Answers     []GradedAnswer `gorm:"type:jsonb;serializer:json;not null"`
	Score       int            `gorm:"type:smallint;not null"`
	Total       int            `gorm:"type:smallint;not null"`
	Level       *string        `gorm:"type:varchar(2)"` // from the set's rules, when it has them
	SubmittedAt time.Time      `gorm:"not null"`

	User *User        `gorm:"constraint:practice_attempts_user_id_fkey,OnDelete:CASCADE" json:"-"`
	Set  *PracticeSet `gorm:"constraint:practice_attempts_set_id_fkey,OnDelete:NO ACTION" json:"-"`
}

// TableName implements gorm's Tabler.
func (PracticeAttempt) TableName() string { return "practice_attempts" }
