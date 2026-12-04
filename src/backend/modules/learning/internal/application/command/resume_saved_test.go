package command

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/port/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/attempt"
)

// latestResponsesFake is a TEST DOUBLE (R17) of write.AttemptStore: only LatestResponses is implemented.
type latestResponsesFake struct {
	write.AttemptStore
	byPos map[int]json.RawMessage
	err   error
	asked uuid.UUID
}

func (f *latestResponsesFake) LatestResponses(_ context.Context, id uuid.UUID) (map[int]json.RawMessage, error) {
	f.asked = id
	return f.byPos, f.err
}

// Starting again resumes the open attempt WITH its answers (F066-AC-07, F030-AC-05, F063-AC-07: the game client renders
// the start response directly): the latest response of every answered item in item order, with the hints already
// revealed; an unanswered item has no saved response. Found by the F066 quickstart on the compose stack (T051): the
// resumed start answered saved_responses = [] after three answers.
func TestResumeViewKeepsSavedResponses(t *testing.T) {
	a := attempt.Attempt{ID: uuid.New(), Items: []attempt.Item{{Position: 1}, {Position: 2, HintsRevealed: 1}, {Position: 3}}}
	f := &latestResponsesFake{byPos: map[int]json.RawMessage{3: json.RawMessage(`{"option_id":"o_a2"}`),
		2: json.RawMessage(`{"blanks":{"b_1":"da nang"}}`)}}
	h := Attempts{Store: f}
	saved, err := h.savedResponses(context.Background(), a)
	if err != nil || f.asked != a.ID {
		t.Fatalf("savedResponses: %v (asked %s)", err, f.asked)
	}
	if len(saved) != 2 || saved[0].Position != 2 || saved[0].HintsRevealed != 1 || string(saved[0].Response) != `{"blanks":{"b_1":"da nang"}}` ||
		saved[1].Position != 3 || saved[1].HintsRevealed != 0 {
		t.Fatalf("saved responses: %+v", saved)
	}
	if saved, err := h.savedResponses(context.Background(), attempt.Attempt{ID: uuid.New()}); err != nil || len(saved) != 0 {
		t.Fatalf("an itemless attempt (video, simulation) has no saved response: %+v %v", saved, err)
	}
	down := errors.New("database down")
	f.err = down
	if _, err := h.savedResponses(context.Background(), a); !errors.Is(err, down) {
		t.Fatalf("store error not propagated: %v", err)
	}
}
