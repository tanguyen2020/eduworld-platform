package dto

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// LessonCompletionView is LessonCompletion of the API (completeLesson, F031 US6).
type LessonCompletionView struct {
	LessonID    uuid.UUID `json:"lesson_id"`
	CompletedAt time.Time `json:"completed_at"`
}

// LessonActivityView is one activity of a lesson for the student.
type LessonActivityView struct {
	ActivityID   uuid.UUID       `json:"activity_id"`
	ActivityType string          `json:"activity_type"`
	Title        json.RawMessage `json:"title,omitempty"`
	Required     bool            `json:"required"`
	Completed    bool            `json:"completed"`
}

// LessonView is Lesson of the API (getLesson): the pinned version, no answer data.
type LessonView struct {
	LessonID         uuid.UUID            `json:"lesson_id"`
	Version          int                  `json:"version"`
	Title            json.RawMessage      `json:"title"`
	Summary          json.RawMessage      `json:"summary,omitempty"`
	SubjectID        *uuid.UUID           `json:"subject_id,omitempty"`
	GradeLevel       *int                 `json:"grade_level,omitempty"`
	ObjectiveIDs     []uuid.UUID          `json:"objective_ids"`
	EstimatedMinutes *int                 `json:"estimated_minutes,omitempty"`
	Activities       []LessonActivityView `json:"activities"`
	CompletionRule   string               `json:"completion_rule"`
	CompletedAt      *time.Time           `json:"completed_at"`
	// WorkedExamples are the worked example blocks of the returned version, safe to show (F149-AC-01); absent when the
	// version has none.
	WorkedExamples []WorkedExampleView `json:"worked_examples,omitempty"`
}

// WorkedExampleView is WorkedExampleView of the API (CONTENT_MODEL §9.2, F149): rich contents with formulas as math_ref +
// speech_text, signed media; no LaTeX, no objective_ids, no answer.
type WorkedExampleView struct {
	ID                string                  `json:"id"`
	Title             json.RawMessage         `json:"title,omitempty"`
	Problem           json.RawMessage         `json:"problem"`
	Steps             []WorkedExampleStepView `json:"steps"`
	SelfExplainPrompt json.RawMessage         `json:"self_explain_prompt,omitempty"`
	Media             []ContentMediaView      `json:"media,omitempty"`
}

// WorkedExampleStepView is one step of a worked example.
type WorkedExampleStepView struct {
	Content  json.RawMessage `json:"content"`
	AudioRef *uuid.UUID      `json:"audio_ref,omitempty"`
}

// ContentMediaView is one signed media of a rich content ({asset_id, url, kind}, like QuestionRender.media).
type ContentMediaView struct {
	AssetID uuid.UUID `json:"asset_id"`
	URL     string    `json:"url"`
	Kind    string    `json:"kind"`
}
