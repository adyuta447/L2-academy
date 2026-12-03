package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/jsend"
	"github.com/l2-academy/backend/internal/services"
	"github.com/l2-academy/backend/internal/toefl"
)

// AdminScoreConversionIndex: GET /api/admin/score-conversions returns each section's table and the CEFR cut scores.
func (ct *Controller) AdminScoreConversionIndex(c *gin.Context) {
	conversions, cuts, err := ct.Services.Admin.ScoreTables(c.Request.Context())
	if err != nil {
		serverError(c, "admin conversions", err)
		return
	}

	sections := make([]gin.H, len(toefl.Level1))
	for i, spec := range toefl.Level1 {
		rows, estimate := []gin.H{}, true
		for _, cv := range conversions {
			if cv.SectionKind == string(spec.Kind) {
				rows = append(rows, gin.H{"correct_count": cv.CorrectCount, "scaled_score": cv.ScaledScore})
				estimate = estimate && cv.IsEstimate
			}
		}

		sections[i] = gin.H{
			"kind": spec.Kind, "title": spec.Title, "min_scaled": spec.MinScaled, "max_scaled": spec.MaxScaled,
			"question_count": spec.QuestionCount, "is_estimate": estimate, "rows": rows,
		}
	}

	levels := make([]gin.H, len(cuts))
	for i, cut := range cuts {
		levels[i] = gin.H{
			"level": cut.Level, "total_min": cut.TotalMin, "listening_min": cut.ListeningMin,
			"structure_min": cut.StructureMin, "reading_min": cut.ReadingMin, "source": cut.Source,
		}
	}

	jsend.Success(c, http.StatusOK, gin.H{"sections": sections, "cefr": levels})
}

type conversionRequest struct {
	IsEstimate *bool `json:"is_estimate" binding:"required"`
	Rows       []struct {
		CorrectCount *int `json:"correct_count" binding:"required"`
		ScaledScore  *int `json:"scaled_score" binding:"required"`
	} `json:"rows" binding:"required,dive"`
}

// AdminScoreConversionUpdate: PUT /api/admin/score-conversions/:kind replaces one section's whole table.
func (ct *Controller) AdminScoreConversionUpdate(c *gin.Context) {
	spec, ok := toefl.SectionFor(toefl.SectionKind(c.Param("kind")))
	if !ok {
		jsend.FailMessage(c, http.StatusNotFound, "Conversion table not found.")
		return
	}

	var req conversionRequest
	if !bindJSON(c, &req) {
		return
	}

	rows := make([]services.ConversionPair, len(req.Rows))
	for i, r := range req.Rows {
		rows[i] = services.ConversionPair{CorrectCount: *r.CorrectCount, ScaledScore: *r.ScaledScore}
	}

	if err := ct.Services.Admin.ReplaceConversions(c.Request.Context(), spec, *req.IsEstimate, rows); err != nil {
		fail(c, "admin conversion update", err)
		return
	}

	jsend.Success(c, http.StatusOK, gin.H{"message": "Conversion table saved."})
}
