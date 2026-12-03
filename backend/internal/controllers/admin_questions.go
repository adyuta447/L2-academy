package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/jsend"
	"github.com/l2-academy/backend/internal/models"
	"github.com/l2-academy/backend/internal/services"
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

func (r questionRequest) input() services.QuestionInput {
	return services.QuestionInput{
		StimulusID: r.StimulusID, Part: r.Part, QuestionType: r.QuestionType, Position: r.Position,
		Prompt: r.Prompt, Options: r.Options, AnswerKey: r.AnswerKey, Explanation: r.Explanation,
	}
}

func questionView(q *models.Question, number int) gin.H {
	return gin.H{
		"id": q.ID, "number": number, "position": q.Position, "part": q.Part, "question_type": q.QuestionType,
		"stimulus_id": q.StimulusID, "prompt": q.Prompt,
		"options":    gin.H{"A": q.OptionA, "B": q.OptionB, "C": q.OptionC, "D": q.OptionD},
		"answer_key": q.AnswerKey, "explanation": q.Explanation,
	}
}

// AdminQuestionIndex: GET …/sections/:section/questions.
func (ct *Controller) AdminQuestionIndex(c *gin.Context) {
	tryout, section, ok := ct.loadSection(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()

	questions, stimuli, err := ct.Services.Admin.Questions(ctx, section.ID)
	if err != nil {
		serverError(c, "admin questions", err)
		return
	}
	overview, err := ct.Services.Admin.Overview(ctx, tryout.ID)
	if err != nil {
		serverError(c, "admin questions", err)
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

	jsend.Success(c, http.StatusOK, gin.H{
		"tryout": tryoutHeader(tryout, overview.HasSessions), "section": sectionView(*section, overview.Counts), "stimuli": ss, "questions": qs,
	})
}

// AdminQuestionStore: POST …/sections/:section/questions.
func (ct *Controller) AdminQuestionStore(c *gin.Context) {
	_, section, ok := ct.loadSection(c)
	if !ok {
		return
	}

	var req questionRequest
	if !bindJSON(c, &req) {
		return
	}

	row, number, err := ct.Services.Admin.CreateQuestion(c.Request.Context(), section, req.input())
	if err != nil {
		fail(c, "admin question store", err)
		return
	}

	jsend.Success(c, http.StatusCreated, gin.H{"question": questionView(row, number)})
}

// AdminQuestionUpdate: PUT …/questions/:question. Once the test has attempts only wording and explanation may change.
func (ct *Controller) AdminQuestionUpdate(c *gin.Context) {
	tryout, section, old, ok := ct.loadQuestion(c)
	if !ok {
		return
	}

	var req questionRequest
	if !bindJSON(c, &req) {
		return
	}

	number, err := ct.Services.Admin.UpdateQuestion(c.Request.Context(), tryout.ID, section, old, req.input())
	if err != nil {
		fail(c, "admin question update", err)
		return
	}

	jsend.Success(c, http.StatusOK, gin.H{"question": questionView(old, number)})
}

// AdminQuestionDestroy: DELETE …/questions/:question.
func (ct *Controller) AdminQuestionDestroy(c *gin.Context) {
	tryout, _, q, ok := ct.loadQuestion(c)
	if !ok {
		return
	}

	if err := ct.Services.Admin.DeleteQuestion(c.Request.Context(), tryout.ID, q); err != nil {
		fail(c, "admin question destroy", err)
		return
	}

	jsend.Success(c, http.StatusOK, nil)
}
