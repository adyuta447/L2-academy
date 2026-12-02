package handlers

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/jsend"
	"github.com/l2-academy/backend/internal/models"
	"github.com/l2-academy/backend/internal/toefl"
	"gorm.io/gorm"
)

type questionRequest struct {
	StimulusID   *uint             `json:"stimulus_id"`
	Part         *string           `json:"part" binding:"omitempty,oneof=A B C structure written_expression"`
	QuestionType *string           `json:"question_type" binding:"omitempty,oneof=main_idea detail vocabulary reference inference"`
	Position     *int              `json:"position" binding:"omitempty,gte=1"`
	Prompt       string            `json:"prompt" binding:"required,max=5000"`
	Options      map[string]string `json:"options"`
	AnswerKey    string            `json:"answer_key" binding:"required,oneof=A B C D"`
	Explanation  *string           `json:"explanation" binding:"omitempty,max=5000"`
}

var labels = [4]string{"A", "B", "C", "D"}

func questionView(q *models.Question, number int) gin.H {
	return gin.H{
		"id": q.ID, "number": number, "position": q.Position, "part": q.Part, "question_type": q.QuestionType,
		"stimulus_id": q.StimulusID, "prompt": q.Prompt,
		"options":    gin.H{"A": q.OptionA, "B": q.OptionB, "C": q.OptionC, "D": q.OptionD},
		"answer_key": q.AnswerKey, "explanation": q.Explanation,
	}
}

// questionNumber is the 1-based place of q among its section's questions, ordered by (position, id).
func (h *Handler) questionNumber(ctx context.Context, q *models.Question) (int, error) {
	var n int
	err := h.DB.WithContext(ctx).Raw(`SELECT count(*) FROM questions WHERE section_id = ? AND (position, id) <= (?, ?)`, q.SectionID, q.Position, q.ID).Scan(&n).Error

	return n, err
}

// questionInput validates a body against its section (PLAN §5.4) and returns the row to save.
// On a problem it answers the 422 itself and reports false. Position is left for the caller to default.
func (h *Handler) questionInput(c *gin.Context, section *models.TryoutSection, req *questionRequest) (models.Question, bool) {
	problems := gin.H{}
	ctx := c.Request.Context()

	prompt := strings.TrimSpace(req.Prompt)
	if prompt == "" {
		problems["prompt"] = "The prompt field is required."
	}

	var allowedParts []string
	stimulusKind := "" // the kind of stimulus this section's questions must hang on; empty means none

	switch toefl.SectionKind(section.Kind) {
	case toefl.Listening:
		allowedParts, stimulusKind = []string{toefl.PartA, toefl.PartB, toefl.PartC}, "audio"
	case toefl.Structure:
		allowedParts = []string{toefl.PartStructure, toefl.PartWrittenExpression}
	case toefl.Reading:
		if req.Part != nil {
			problems["part"] = "The part must be empty for this section."
		}
		if req.QuestionType == nil {
			problems["question_type"] = "The question type field is required."
		}
		stimulusKind = "passage"
	}

	if allowedParts != nil {
		switch {
		case req.Part == nil:
			problems["part"] = "The part field is required."
		case !contains(allowedParts, *req.Part):
			problems["part"] = "The selected part is invalid."
		}
		if req.QuestionType != nil {
			problems["question_type"] = "The question type must be empty for this section."
		}
	}

	switch {
	case stimulusKind == "" && req.StimulusID != nil:
		problems["stimulus_id"] = "The stimulus id must be empty for this section."
	case stimulusKind != "" && req.StimulusID == nil:
		problems["stimulus_id"] = "The stimulus id field is required."
	case stimulusKind != "":
		var ok int64
		err := h.DB.WithContext(ctx).Model(&models.Stimulus{}).Where("id = ? AND section_id = ? AND kind = ?", *req.StimulusID, section.ID, stimulusKind).Count(&ok).Error
		if err != nil {
			serverError(c, "question input: stimulus lookup", err)
			return models.Question{}, false
		}
		if ok == 0 {
			problems["stimulus_id"] = "The selected stimulus id is invalid."
		}
	}

	row := models.Question{
		SectionID: section.ID, StimulusID: req.StimulusID, Part: req.Part, QuestionType: req.QuestionType,
		Prompt: prompt, AnswerKey: req.AnswerKey, Explanation: blankToNil(req.Explanation),
	}

	if req.Part != nil && *req.Part == toefl.PartWrittenExpression {
		segments, err := toefl.ParseUnderlines(prompt)
		if err != nil {
			problems["prompt"] = "The prompt must mark four underlined parts, [A]…[/A] to [D]…[/D], in order."
		}
		row.OptionA, row.OptionB, row.OptionC, row.OptionD = segments[0], segments[1], segments[2], segments[3]
	} else {
		h.validateOptions(req.Options, &row, problems)
	}

	if len(problems) > 0 {
		jsend.Fail(c, http.StatusUnprocessableEntity, problems)
		return models.Question{}, false
	}

	return row, true
}

// validateOptions requires exactly the four labelled options, each 1 to 1000 characters.
func (h *Handler) validateOptions(in map[string]string, row *models.Question, problems gin.H) {
	for k := range in {
		if !contains(labels[:], k) {
			problems["options"] = "The options may only contain A, B, C and D."
			return
		}
	}

	var texts [4]string
	for i, label := range labels {
		text := strings.TrimSpace(in[label])
		switch {
		case text == "":
			problems["options."+label] = "The options." + label + " field is required."
		case len([]rune(text)) > 1000:
			problems["options."+label] = "The options." + label + " may not be greater than 1000 characters."
		}
		texts[i] = text
	}

	row.OptionA, row.OptionB, row.OptionC, row.OptionD = texts[0], texts[1], texts[2], texts[3]
}

func contains(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}

	return false
}

// AdminQuestionIndex: GET …/sections/:section/questions.
func (h *Handler) AdminQuestionIndex(c *gin.Context) {
	tryout, ok := h.loadTryout(c)
	if !ok {
		return
	}
	section, ok := h.loadSection(c, tryout.ID)
	if !ok {
		return
	}
	ctx := c.Request.Context()

	var questions []models.Question
	if err := h.DB.WithContext(ctx).Where("section_id = ?", section.ID).Order("position, id").Find(&questions).Error; err != nil {
		serverError(c, "admin questions: list", err)
		return
	}
	var stimuli []models.Stimulus
	if err := h.DB.WithContext(ctx).Select("id", "kind", "title", "position").Where("section_id = ?", section.ID).Order("position, id").Find(&stimuli).Error; err != nil {
		serverError(c, "admin questions: stimuli", err)
		return
	}
	rows, err := h.questionCounts(ctx, tryout.ID)
	if err != nil {
		serverError(c, "admin questions: counts", err)
		return
	}
	has, err := h.hasSessions(ctx, tryout.ID)
	if err != nil {
		serverError(c, "admin questions: sessions", err)
		return
	}

	qs := make([]gin.H, len(questions))
	for i := range questions {
		qs[i] = questionView(&questions[i], i+1)
	}
	ss := make([]gin.H, len(stimuli))
	for i, s := range stimuli {
		ss[i] = gin.H{"id": s.ID, "kind": s.Kind, "title": s.Title, "position": s.Position}
	}

	jsend.Success(c, http.StatusOK, gin.H{"tryout": tryoutHeader(tryout, has), "section": sectionView(*section, rows), "stimuli": ss, "questions": qs})
}

// AdminQuestionStore: POST …/sections/:section/questions.
func (h *Handler) AdminQuestionStore(c *gin.Context) {
	tryout, ok := h.loadTryout(c)
	if !ok {
		return
	}
	section, ok := h.loadSection(c, tryout.ID)
	if !ok {
		return
	}

	var req questionRequest
	if !bindJSON(c, &req) {
		return
	}
	row, ok := h.questionInput(c, section, &req)
	if !ok {
		return
	}

	ctx := c.Request.Context()
	if req.Position != nil {
		row.Position = *req.Position
	} else if err := h.DB.WithContext(ctx).Raw(`SELECT COALESCE(max(position), 0) + 1 FROM questions WHERE section_id = ?`, section.ID).Scan(&row.Position).Error; err != nil {
		serverError(c, "admin question store: position", err)
		return
	}

	if err := h.DB.WithContext(ctx).Create(&row).Error; err != nil {
		serverError(c, "admin question store", err)
		return
	}

	number, err := h.questionNumber(ctx, &row)
	if err != nil {
		serverError(c, "admin question store: number", err)
		return
	}

	jsend.Success(c, http.StatusCreated, gin.H{"question": questionView(&row, number)})
}

// changesScoring reports whether an edit alters what a finished attempt was scored against (A-13).
func changesScoring(old *models.Question, now *models.Question) bool {
	return old.AnswerKey != now.AnswerKey || !samePtr(old.Part, now.Part) || !samePtr(old.QuestionType, now.QuestionType) || !samePtr(old.StimulusID, now.StimulusID)
}

func samePtr[T comparable](a, b *T) bool {
	if a == nil || b == nil {
		return a == b
	}

	return *a == *b
}

// AdminQuestionUpdate: PUT …/questions/:question. Once the test has attempts only wording and explanation may change.
func (h *Handler) AdminQuestionUpdate(c *gin.Context) {
	tryout, ok := h.loadTryout(c)
	if !ok {
		return
	}
	section, ok := h.loadSection(c, tryout.ID)
	if !ok {
		return
	}
	old, ok := h.loadQuestion(c, section.ID)
	if !ok {
		return
	}

	var req questionRequest
	if !bindJSON(c, &req) {
		return
	}
	row, ok := h.questionInput(c, section, &req)
	if !ok {
		return
	}

	ctx := c.Request.Context()
	if changesScoring(old, &row) {
		if has, err := h.hasSessions(ctx, tryout.ID); err != nil {
			serverError(c, "admin question update: sessions", err)
			return
		} else if has {
			jsend.FailMessage(c, http.StatusConflict, attemptsMessage)
			return
		}
	}

	updates := map[string]any{
		"stimulus_id": row.StimulusID, "part": row.Part, "question_type": row.QuestionType, "prompt": row.Prompt,
		"option_a": row.OptionA, "option_b": row.OptionB, "option_c": row.OptionC, "option_d": row.OptionD,
		"answer_key": row.AnswerKey, "explanation": row.Explanation,
	}
	if req.Position != nil {
		updates["position"] = *req.Position
	}

	if err := h.DB.WithContext(ctx).Model(old).Updates(updates).Error; err != nil {
		serverError(c, "admin question update", err)
		return
	}
	if err := h.DB.WithContext(ctx).First(old, old.ID).Error; err != nil {
		serverError(c, "admin question update: reload", err)
		return
	}

	number, err := h.questionNumber(ctx, old)
	if err != nil {
		serverError(c, "admin question update: number", err)
		return
	}

	jsend.Success(c, http.StatusOK, gin.H{"question": questionView(old, number)})
}

// AdminQuestionDestroy: DELETE …/questions/:question.
func (h *Handler) AdminQuestionDestroy(c *gin.Context) {
	tryout, ok := h.loadTryout(c)
	if !ok {
		return
	}
	section, ok := h.loadSection(c, tryout.ID)
	if !ok {
		return
	}
	q, ok := h.loadQuestion(c, section.ID)
	if !ok {
		return
	}

	ctx := c.Request.Context()
	if has, err := h.hasSessions(ctx, tryout.ID); err != nil {
		serverError(c, "admin question destroy: sessions", err)
		return
	} else if has {
		jsend.FailMessage(c, http.StatusConflict, attemptsMessage)
		return
	}

	err := h.DB.WithContext(ctx).Delete(q).Error
	if errors.Is(err, gorm.ErrForeignKeyViolated) { // an attempt started after the check above
		jsend.FailMessage(c, http.StatusConflict, attemptsMessage)
		return
	}
	if err != nil {
		serverError(c, "admin question destroy", err)
		return
	}

	jsend.Success(c, http.StatusOK, nil)
}
