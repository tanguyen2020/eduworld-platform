package widget_test

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/question"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/question/params"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/question/widget"
)

// F023 T031 (plan F023 "Performance Goals"): scoring an interactive question (replay of an action log ≤ 500 actions)
// < 5 ms p99 and generating the parameters of a parameterized question < 2 ms p99. Run with
//
//	go test -run '^$' -bench . -benchmem ./modules/learning/internal/domain/question/widget/
//
// Each benchmark reports ns/op and, from the individually timed calls, p99-ns (the goal is on p99, not the mean).
// The fixtures are synthetic (R17: TEST data, no real content).

// balanceRender is a balance_scale@1.0 question at the limits of its schema: 10 + 10 weights and max_moves 50, the
// longest log the widget replays.
const balanceRender = `{"widget":"balance_scale","widget_version":"1.0","config":{"left_weights":[100,90,80,70,60,50,40,30,20,10],` +
	`"available_weights":[1,2,4,8,16,32,64,128,256,512],"max_moves":50}}`

// balanceConfig is the config of balanceRender.
var balanceConfig = json.RawMessage(`{"left_weights":[100,90,80,70,60,50,40,30,20,10],"available_weights":[1,2,4,8,16,32,64,128,256,512],"max_moves":50}`)

// placeRemoveLog is a legal log of n actions (n even, ≥ 4): a student trying weights (place then remove, n − 4 actions)
// who ends with 1, 2, 4 and 8 on the right pan (15).
func placeRemoveLog(n int) []widget.Action {
	ws := []int{1, 2, 4, 8, 16, 32, 64, 128, 256, 512}
	log := make([]widget.Action, 0, n)
	act := func(name string, w int) {
		log = append(log, widget.Action{TMs: 100 * len(log), Action: name, Args: map[string]any{"w": float64(w)}})
	}
	for i := 0; len(log) < n-4; i++ {
		act("place", ws[i%len(ws)])
		act("remove", ws[i%len(ws)])
	}
	for _, w := range ws[:4] {
		act("place", w)
	}
	return log
}

// finalRight replays log by hand: the weights left on the right pan.
func finalRight(log []widget.Action) []int {
	right := []int{}
	for _, a := range log {
		w := int(a.Args["w"].(float64))
		if a.Action == "place" {
			right = append(right, w)
		} else if i := slices.Index(right, w); i >= 0 {
			right = slices.Delete(right, i, i+1)
		}
	}
	return right
}

// p99 times fn n times and returns the 99th percentile in ns.
func p99(n int, fn func()) float64 {
	d := make([]time.Duration, n)
	for i := range d {
		start := time.Now()
		fn()
		d[i] = time.Since(start)
	}
	slices.Sort(d)
	return float64(d[(n*99)/100])
}

// response is an interactiveResponse with the state the log really leads to (an honest response).
func response(b *testing.B, log []widget.Action) json.RawMessage {
	b.Helper()
	raw, err := json.Marshal(map[string]any{"state": map[string]any{"right_weights": finalRight(log)}, "action_log": log})
	if err != nil {
		b.Fatal(err)
	}
	return raw
}

func interactiveContent(target int) question.Content {
	return question.Content{VersionID: uuid.New(), Type: question.Interactive, Stem: json.RawMessage(`{"blocks":[]}`),
		Render: json.RawMessage(balanceRender), AnswerKey: json.RawMessage(fmt.Sprintf(`{"validator":"balance_scale.equal","params":{"target":%d}}`, target)),
		Scoring: question.ScoringRule{Mode: question.ModeAllOrNothing, RequireActionLog: true}, MaxScore: 1, Language: "vi"}
}

// BenchmarkBalanceScaleReplay: the replay of the widget alone (max_moves 50 actions) and its state comparison.
func BenchmarkBalanceScaleReplay(b *testing.B) {
	w := widget.BalanceScaleV1{}
	log := placeRemoveLog(50)
	state, _ := json.Marshal(map[string]any{"right_weights": finalRight(log)})
	run := func() {
		got, err := w.Replay(balanceConfig, log)
		if err != nil || !w.Same(got, state) {
			b.Fatalf("replay: %s %v", got, err)
		}
	}
	b.ReportAllocs()
	for b.Loop() {
		run()
	}
	b.ReportMetric(p99(2000, run), "p99-ns")
}

// BenchmarkInteractiveGrade: question.Registry.Grade of an interactive question with require_action_log — strict decode
// of the response, replay, Same and the validator balance_scale.equal (the path of a submitted answer).
func BenchmarkInteractiveGrade(b *testing.B) {
	for _, n := range []int{10, 50} {
		b.Run(fmt.Sprintf("log=%d", n), func(b *testing.B) {
			r := question.Full()
			log := placeRemoveLog(n)
			sum := 0
			for _, w := range finalRight(log) {
				sum += w
			}
			c, resp := interactiveContent(sum), response(b, log)
			run := func() {
				g, err := r.Grade(c, resp)
				if err != nil || g.IntegrityMismatch || !g.IsCorrect {
					b.Fatalf("grade: %+v %v", g, err)
				}
			}
			b.ReportAllocs()
			for b.Loop() {
				run()
			}
			b.ReportMetric(p99(2000, run), "p99-ns")
		})
	}
}

// BenchmarkInteractiveGradeMaxLog: the worst input the API accepts, an action log of MaxActionLog (500) actions —
// decoded, then refused by the replay (more than max_moves: forged, score 0 with integrity_mismatch).
func BenchmarkInteractiveGradeMaxLog(b *testing.B) {
	r := question.Full()
	log := placeRemoveLog(question.MaxActionLog)
	c, resp := interactiveContent(10), response(b, log)
	run := func() {
		g, err := r.Grade(c, resp)
		if err != nil || !g.IntegrityMismatch || g.Score != 0 {
			b.Fatalf("grade: %+v %v", g, err)
		}
	}
	b.ReportAllocs()
	for b.Loop() {
		run()
	}
	b.ReportMetric(p99(2000, run), "p99-ns")
}

// BenchmarkParamsSample: drawing the parameters of a parameterized question (two integers, a decimal step and two
// constraints, the fixture of TestSampleProperty) for a new seed each call.
func BenchmarkParamsSample(b *testing.B) {
	s, vs := params.Parse(json.RawMessage(`{"a":{"type":"int","min":6,"max":9},"b":{"type":"int","min":2,"max":9},` +
		`"x":{"type":"decimal","min":0.5,"max":2,"step":0.5},"constraints":["a != b","(a * b) / (a - b) != 0"]}`))
	if len(vs) != 0 {
		b.Fatal(vs)
	}
	ver := uuid.New()
	var seed uint64
	run := func() {
		seed++
		if _, err := s.Sample(seed, ver); err != nil {
			b.Fatal(err)
		}
	}
	b.ReportAllocs()
	for b.Loop() {
		run()
	}
	b.ReportMetric(p99(2000, run), "p99-ns")
}

// BenchmarkParamsExpand: substituting sampled values into a stem with placeholders (render of a parameterized
// question).
func BenchmarkParamsExpand(b *testing.B) {
	s, _ := params.Parse(json.RawMessage(`{"a":{"type":"int","min":6,"max":9},"b":{"type":"int","min":2,"max":9},"constraints":["a != b"]}`))
	v, err := s.Sample(7, uuid.New())
	if err != nil {
		b.Fatal(err)
	}
	stem := json.RawMessage(`{"blocks":[{"type":"paragraph","text":"` + strings.Repeat("Tính {{a}} × {{b}} và {{a}} + {{b}}. ", 5) + `"}]}`)
	run := func() { _ = params.Expand(stem, v, nil, "vi") }
	b.ReportAllocs()
	for b.Loop() {
		run()
	}
	b.ReportMetric(p99(2000, run), "p99-ns")
}
