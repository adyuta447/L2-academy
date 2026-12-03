package services

import (
	"context"
	"fmt"
	"strings"

	"github.com/l2-academy/backend/internal/models"
	"github.com/l2-academy/backend/internal/pdf"
	"github.com/l2-academy/backend/internal/repositories"
	"github.com/l2-academy/backend/internal/toefl"
)

// Export modes of a finished attempt.
const (
	ExportQuestions       = "questions_explanations"
	ExportWithUserAnswers = "all_with_user_answers"
)

// exportEligible says whether an ended attempt may be exported: every section submitted by the student and no
// question left blank. A default until the assessment team decides about timed-out and blank sections.
func exportEligible(log []models.SectionOutcome, unanswered int) bool {
	submitted := 0
	for _, o := range log {
		if o.Outcome == ReasonSubmitted {
			submitted++
		}
	}

	return submitted == totalSections && unanswered == 0
}

// Export renders the PDF of a finished, eligible attempt. Audio is represented by its transcript.
func (s *TryoutToeflItpService) Export(ctx context.Context, userID uint, token, mode string) ([]byte, error) {
	var ev *Evaluation
	err := s.withSession(ctx, userID, token, func(tx *repositories.Store, sess *models.TryoutToeflItpSession) error {
		if mode != ExportQuestions && mode != ExportWithUserAnswers { // after ownership: a stranger gets 404
			return invalid("mode", "The mode must be "+ExportQuestions+" or "+ExportWithUserAnswers+".")
		}
		if sess.Status != StatusCompleted {
			return notFinished(sess.Token)
		}

		var err error
		if ev, err = buildEvaluation(ctx, tx, sess); err != nil {
			return err
		}
		if !exportEligible(sess.SectionLog, ev.Session.UnansweredCount) {
			return &ConflictError{Message: "This attempt cannot be exported: every section must be submitted with every question answered."}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return pdf.Render(ev.Tryout.Title, exportBlocks(ev, mode == ExportWithUserAnswers))
}

// exportBlocks lays an attempt out section by section, in the order it was sat.
func exportBlocks(ev *Evaluation, withUserAnswers bool) []pdf.Block {
	stimuli := make(map[uint]EvaluationStimulus, len(ev.Stimuli))
	for _, st := range ev.Stimuli {
		stimuli[st.ID] = st
	}

	var blocks []pdf.Block
	for _, sec := range ev.Sections {
		blocks = append(blocks, pdf.Block{Heading: strings.ToUpper(sec.Title)})
		var shown uint
		for _, item := range ev.Items {
			if item.SectionID != sec.ID {
				continue
			}
			if item.StimulusID != nil && *item.StimulusID != shown {
				shown = *item.StimulusID
				st := stimuli[shown]
				if st.Kind == "audio" {
					blocks = append(blocks, pdf.Block{Heading: "Audio transcript", Text: derefOr(st.Transcript, "(no transcript)")})
				} else {
					blocks = append(blocks, pdf.Block{Heading: derefOr(st.Title, "Passage"), Text: derefOr(st.Passage, "")})
				}
			}

			var text []string
			for _, o := range item.Options {
				text = append(text, o.Label+". "+o.Text)
			}
			text = append(text, "Answer key: "+item.CorrectAnswer, "Explanation: "+derefOr(item.Explanation, "-"))
			if withUserAnswers {
				text = append(text, "Your answer: "+derefOr(item.YourAnswer, "(blank)"))
			}
			blocks = append(blocks, pdf.Block{
				Heading: fmt.Sprintf("%d. %s", item.Number, toefl.StripUnderlines(item.Prompt)), Text: strings.Join(text, "\n"),
			})
		}
	}

	return blocks
}
