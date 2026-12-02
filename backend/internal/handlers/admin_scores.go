package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/jsend"
	"github.com/l2-academy/backend/internal/models"
	"github.com/l2-academy/backend/internal/toefl"
	"gorm.io/gorm"
)

// AdminScoreConversionIndex: GET /api/admin/score-conversions returns each section's table and the CEFR cut scores.
func (h *Handler) AdminScoreConversionIndex(c *gin.Context) {
	ctx := c.Request.Context()

	var conversions []models.ScoreConversion
	if err := h.DB.WithContext(ctx).Order("section_kind, correct_count").Find(&conversions).Error; err != nil {
		serverError(c, "admin conversions: list", err)
		return
	}
	var cuts []models.CefrCutScore
	if err := h.DB.WithContext(ctx).Order("total_min DESC").Find(&cuts).Error; err != nil {
		serverError(c, "admin conversions: cefr", err)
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
// Rows must cover 0..n once each, stay within the section's scale and never decrease. Finished attempts keep
// the score they were given (A-11), so this only affects attempts finished afterwards.
func (h *Handler) AdminScoreConversionUpdate(c *gin.Context) {
	spec, ok := toefl.SectionFor(toefl.SectionKind(c.Param("kind")))
	if !ok {
		jsend.FailMessage(c, http.StatusNotFound, "Conversion table not found.")
		return
	}

	var req conversionRequest
	if !bindJSON(c, &req) {
		return
	}

	invalid := func(msg string) { jsend.Fail(c, http.StatusUnprocessableEntity, gin.H{"rows": msg}) }

	n := spec.QuestionCount
	if len(req.Rows) != n+1 {
		invalid("The rows must list every correct count from 0 to " + strconv.Itoa(n) + " exactly once.")
		return
	}

	scaled := make([]int, n+1)
	seen := make([]bool, n+1)
	for _, r := range req.Rows {
		cc := *r.CorrectCount
		if cc < 0 || cc > n || seen[cc] {
			invalid("The rows must list every correct count from 0 to " + strconv.Itoa(n) + " exactly once.")
			return
		}
		if *r.ScaledScore < spec.MinScaled || *r.ScaledScore > spec.MaxScaled {
			invalid("Every scaled score must be between " + strconv.Itoa(spec.MinScaled) + " and " + strconv.Itoa(spec.MaxScaled) + ".")
			return
		}

		seen[cc], scaled[cc] = true, *r.ScaledScore
	}
	for cc := 1; cc <= n; cc++ {
		if scaled[cc] < scaled[cc-1] {
			invalid("The scaled score must not decrease as the correct count rises.")
			return
		}
	}

	rows := make([]models.ScoreConversion, n+1)
	for cc := range rows {
		rows[cc] = models.ScoreConversion{SectionKind: string(spec.Kind), CorrectCount: cc, ScaledScore: scaled[cc], IsEstimate: *req.IsEstimate}
	}

	err := h.DB.WithContext(c.Request.Context()).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("section_kind = ?", string(spec.Kind)).Delete(&models.ScoreConversion{}).Error; err != nil {
			return err
		}

		return tx.Create(&rows).Error
	})
	if err != nil {
		serverError(c, "admin conversion update", err)
		return
	}

	jsend.Success(c, http.StatusOK, gin.H{"message": "Conversion table saved."})
}
