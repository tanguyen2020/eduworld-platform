package hub

import (
	"context"
	"encoding/json"
	"math"
	"math/rand/v2"
	"testing"
	"time"

	"github.com/tanguyen2020/eduworld-platform/src/backend/tools/gameclient/fakert"
	"github.com/tanguyen2020/eduworld-platform/src/backend/tools/gameclient/wsclient"
	"github.com/tanguyen2020/eduworld-platform/src/backend/tools/loadbot/internal/report"
)

// The walk stays within max_move_hz (10 Hz) and below max_speed_mps, with increasing client_seq.
func TestJoinAndWalkRespectRateAndSpeed(t *testing.T) {
	srv := fakert.New("tk") // test stand-in of the gateway
	srv.SetReply(func(in fakert.In) []fakert.Out {
		out := fakert.Ack(in)
		if in.Type == "hub.instance.join" {
			out = append(out, fakert.Out{Type: "hub.instance.assigned", Payload: map[string]any{"room_id": "hub:main_hub:1", "area_id": "main_hub",
				"self_eid": 1, "spawn": []float64{0, 0, 0}, "tick_rate_hz": 10, "max_speed_mps": 5}})
		}
		return out
	})
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	c, err := wsclient.Dial(ctx, srv.URL(), "tk")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close() }()
	m := report.New("hub")
	in, err := Join(ctx, c, m, "main_hub", 2*time.Second)
	if err != nil || in.RoomID != "hub:main_hub:1" {
		t.Fatalf("join %+v %v", in, err)
	}
	wctx, wcancel := context.WithTimeout(ctx, 1200*time.Millisecond)
	defer wcancel()
	_ = Walk(wctx, c, m, in, Options{Hz: 10, WalkShare: 1, Phase: time.Second}, rand.New(rand.NewPCG(1, 1)))
	time.Sleep(100 * time.Millisecond)
	var moves []fakert.In
	for _, e := range srv.Received() {
		if e.Type == "hub.player.move" {
			moves = append(moves, e)
		}
	}
	if len(moves) < 8 || len(moves) > 13 {
		t.Fatalf("%d moves in 1.2 s, want about 10 Hz", len(moves))
	}
	prev := [3]float64{}
	var prevSeq int64
	for _, mv := range moves {
		var p struct {
			Room string     `json:"room_id"`
			Seq  int64      `json:"client_seq"`
			P    [3]float64 `json:"p"`
		}
		if err := json.Unmarshal(mv.Payload, &p); err != nil || p.Room != in.RoomID || p.Seq <= prevSeq {
			t.Fatalf("move %s", mv.Payload)
		}
		if d := math.Hypot(p.P[0]-prev[0], p.P[2]-prev[2]); d > 5.0/10+0.02 {
			t.Fatalf("step %.3f m above max_speed/Hz", d)
		}
		prev, prevSeq = p.P, p.Seq
	}
}

// A hub.player.corrected snaps the bot to the server position p (AsyncAPI: the client snaps to it) and turns it around:
// the next move continues from p, so one rejected move (edge of the area, timer burst) is not followed by a rejection
// of every later move measured from the last valid position (live 2026-12-03: 279 corrections of 576 moves).
func TestWalkSnapsToCorrection(t *testing.T) {
	srv := fakert.New("tk") // test stand-in of the gateway
	srv.SetReply(func(in fakert.In) []fakert.Out {
		out := fakert.Ack(in)
		switch in.Type {
		case "hub.instance.join":
			out = append(out, fakert.Out{Type: "hub.instance.assigned", Payload: map[string]any{"room_id": "hub:main_hub:1", "area_id": "main_hub",
				"self_eid": 1, "spawn": []float64{0, 0, 0}, "tick_rate_hz": 10, "max_speed_mps": 5}})
		case "hub.player.move":
			var p struct {
				Seq int64 `json:"client_seq"`
			}
			_ = json.Unmarshal(in.Payload, &p)
			if p.Seq == 3 { // reject the third move: back to the spawn
				out = append(out, fakert.Out{Type: "hub.player.corrected", Payload: map[string]any{"room_id": "hub:main_hub:1", "client_seq": 3,
					"p": []float64{0, 0, 0}, "reason": "out_of_bounds"}})
			}
		}
		return out
	})
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	c, err := wsclient.Dial(ctx, srv.URL(), "tk")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close() }()
	m := report.New("hub")
	in, err := Join(ctx, c, m, "main_hub", 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	wctx, wcancel := context.WithTimeout(ctx, 800*time.Millisecond)
	defer wcancel()
	_ = Walk(wctx, c, m, in, Options{Hz: 10, WalkShare: 1, Phase: 5 * time.Second}, rand.New(rand.NewPCG(2, 2)))
	time.Sleep(100 * time.Millisecond)
	pos := map[int64][3]float64{}
	for _, e := range srv.Received() {
		if e.Type != "hub.player.move" {
			continue
		}
		var p struct {
			Seq int64      `json:"client_seq"`
			P   [3]float64 `json:"p"`
		}
		_ = json.Unmarshal(e.Payload, &p)
		pos[p.Seq] = p.P
	}
	p4, ok := pos[4]
	if !ok {
		t.Fatalf("no 4th move (%d moves)", len(pos))
	}
	if d := math.Hypot(p4[0], p4[2]); d > 5.0*0.6/10+0.02 {
		t.Fatalf("move 4 is %.2f m from the corrected position, want one step", d)
	}
	// Turned around: move 4 heads away from the direction of moves 1–3.
	if p4[0]*pos[3][0]+p4[2]*pos[3][2] >= 0 {
		t.Fatalf("move 4 %v keeps the heading of move 3 %v", p4, pos[3])
	}
}
