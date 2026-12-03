package models

import "time"

// Tryout is one practice-test package ("paket"). The path stays /api/tryouts; the content is TOEFL ITP-style (A-02).
type Tryout struct {
	ID          uint       `gorm:"primaryKey"`
	Code        string     `gorm:"type:varchar(16);not null;unique;check:tryouts_code_check,code ~ '^[A-Z0-9-]{4,16}$'"`
	Title       string     `gorm:"type:varchar(255);not null"`
	Description *string    `gorm:"type:text"`
	StartAt     *time.Time `gorm:"index:tryouts_is_active_idx,priority:2"`
	EndAt       *time.Time `gorm:"check:tryouts_check,start_at IS NULL OR end_at IS NULL OR end_at > start_at"`
	IsActive    bool       `gorm:"not null;default:false;index:tryouts_is_active_idx,priority:1"`
	// SectionOrder lists the section kinds in sitting order; empty means the sections' own positions.
	SectionOrder []string  `gorm:"type:jsonb;serializer:json"`
	CreatedAt    time.Time `gorm:"not null;default:now()"`
	UpdatedAt    time.Time `gorm:"not null;default:now()"`
}

// TableName implements gorm's Tabler.
func (Tryout) TableName() string { return "tryouts" }

// TryoutSection is one of the three fixed sections of a package.
type TryoutSection struct {
	ID              uint      `gorm:"primaryKey"`
	TryoutID        uint      `gorm:"not null;uniqueIndex:tryout_sections_tryout_id_kind_key,priority:1;uniqueIndex:tryout_sections_tryout_id_position_key,priority:1"`
	Kind            string    `gorm:"type:varchar(16);not null;uniqueIndex:tryout_sections_tryout_id_kind_key,priority:2;check:tryout_sections_kind_check,kind IN ('listening','structure','reading')"`
	Position        int       `gorm:"type:smallint;not null;uniqueIndex:tryout_sections_tryout_id_position_key,priority:2;check:tryout_sections_position_check,position BETWEEN 1 AND 3"`
	Title           string    `gorm:"type:varchar(255);not null"`
	DurationSeconds int       `gorm:"type:integer;not null;check:tryout_sections_duration_seconds_check,duration_seconds BETWEEN 60 AND 10800"`
	CreatedAt       time.Time `gorm:"not null;default:now()"`
	UpdatedAt       time.Time `gorm:"not null;default:now()"`

	Tryout *Tryout `gorm:"constraint:tryout_sections_tryout_id_fkey,OnDelete:CASCADE" json:"-"`
}

// TableName implements gorm's Tabler.
func (TryoutSection) TableName() string { return "tryout_sections" }

// Stimulus is the audio or passage that several questions share.
type Stimulus struct {
	ID                   uint      `gorm:"primaryKey"`
	SectionID            uint      `gorm:"not null;index:stimuli_section_id_position_idx,priority:1"`
	Kind                 string    `gorm:"type:varchar(8);not null;check:stimuli_kind_check,kind IN ('audio','passage')"`
	Position             int       `gorm:"type:smallint;not null;default:1;index:stimuli_section_id_position_idx,priority:2"`
	Title                *string   `gorm:"type:varchar(255)"`
	Passage              *string   `gorm:"type:text;check:stimuli_check,kind <> 'passage' OR passage IS NOT NULL"`
	AudioPath            *string   `gorm:"type:varchar(255)"` // storage key, not a URL
	AudioDurationSeconds *int      `gorm:"type:integer;check:stimuli_audio_duration_seconds_check,audio_duration_seconds > 0"`
	Transcript           *string   `gorm:"type:text"`
	CreatedAt            time.Time `gorm:"not null;default:now()"`
	UpdatedAt            time.Time `gorm:"not null;default:now()"`

	Section *TryoutSection `gorm:"constraint:stimuli_section_id_fkey,OnDelete:CASCADE" json:"-"`
}

// TableName implements gorm's Tabler.
func (Stimulus) TableName() string { return "stimuli" }

// Question is a four-option multiple-choice item. AnswerKey, Explanation and the transcript of its stimulus
// never leave the server while the test is running.
type Question struct {
	ID           uint      `gorm:"primaryKey;index:questions_section_id_position_idx,priority:3"`
	SectionID    uint      `gorm:"not null;index:questions_section_id_position_idx,priority:1"`
	StimulusID   *uint     `gorm:"index:questions_stimulus_id_idx"`
	Position     int       `gorm:"type:smallint;not null;index:questions_section_id_position_idx,priority:2"`
	Part         *string   `gorm:"type:varchar(20);check:questions_part_check,part IN ('A','B','C','structure','written_expression')"`
	QuestionType *string   `gorm:"type:varchar(16);check:questions_question_type_check,question_type IN ('main_idea','detail','vocabulary','reference','inference')"`
	Prompt       string    `gorm:"type:text;not null"`
	OptionA      string    `gorm:"type:text;not null"`
	OptionB      string    `gorm:"type:text;not null"`
	OptionC      string    `gorm:"type:text;not null"`
	OptionD      string    `gorm:"type:text;not null"`
	AnswerKey    string    `gorm:"type:bpchar(1);not null;check:questions_answer_key_check,answer_key IN ('A','B','C','D')"`
	Explanation  *string   `gorm:"type:text"`
	CreatedAt    time.Time `gorm:"not null;default:now()"`
	UpdatedAt    time.Time `gorm:"not null;default:now()"`

	Section  *TryoutSection `gorm:"constraint:questions_section_id_fkey,OnDelete:CASCADE" json:"-"`
	Stimulus *Stimulus      `gorm:"constraint:questions_stimulus_id_fkey,OnDelete:NO ACTION" json:"-"`
}

// TableName implements gorm's Tabler.
func (Question) TableName() string { return "questions" }

// Options returns the four option texts in label order A, B, C, D.
func (q Question) Options() [4]string { return [4]string{q.OptionA, q.OptionB, q.OptionC, q.OptionD} }

// ScoreConversion maps a raw correct count to a scaled section score.
type ScoreConversion struct {
	SectionKind  string `gorm:"type:varchar(16);primaryKey;check:score_conversions_section_kind_check,section_kind IN ('listening','structure','reading')"`
	CorrectCount int    `gorm:"type:smallint;primaryKey;autoIncrement:false;check:score_conversions_correct_count_check,correct_count >= 0"`
	ScaledScore  int    `gorm:"type:smallint;not null;check:score_conversions_scaled_score_check,scaled_score BETWEEN 31 AND 68"`
	// No database default on purpose: GORM would replace an explicit false with a default of true.
	IsEstimate bool      `gorm:"not null"`
	UpdatedAt  time.Time `gorm:"not null;default:now()"`
}

// TableName implements gorm's Tabler.
func (ScoreConversion) TableName() string { return "score_conversions" }

// CefrCutScore is the minimum total and section scores for a CEFR level.
type CefrCutScore struct {
	Level        string `gorm:"type:varchar(2);primaryKey;check:cefr_cut_scores_level_check,level IN ('A2','B1','B2','C1')"`
	TotalMin     int    `gorm:"type:smallint;not null"`
	ListeningMin int    `gorm:"type:smallint;not null"`
	StructureMin int    `gorm:"type:smallint;not null"`
	ReadingMin   int    `gorm:"type:smallint;not null"`
	Source       string `gorm:"type:text;not null"`
}

// TableName implements gorm's Tabler.
func (CefrCutScore) TableName() string { return "cefr_cut_scores" }
