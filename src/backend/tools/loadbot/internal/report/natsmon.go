package report

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

// ConsumerState is the state of one JetStream consumer read from the NATS monitoring endpoint (/jsz).
type ConsumerState struct {
	Pending     int `json:"num_pending"`
	AckPending  int `json:"num_ack_pending"`
	Redelivered int `json:"num_redelivered"`
}

// Consumer reads stream/consumer from monitorURL (http://host:8222) — TC-PERF-010 "consumer pending ổn định".
func Consumer(ctx context.Context, hc *http.Client, monitorURL, stream, consumer string) (ConsumerState, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimSuffix(monitorURL, "/")+"/jsz?streams=true&consumers=true", nil)
	if err != nil {
		return ConsumerState{}, err
	}
	res, err := hc.Do(req)
	if err != nil {
		return ConsumerState{}, err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return ConsumerState{}, fmt.Errorf("report: jsz: status %d", res.StatusCode)
	}
	var j struct {
		Accounts []struct {
			Streams []struct {
				Name      string `json:"name"`
				Consumers []struct {
					Name string `json:"name"`
					ConsumerState
				} `json:"consumer_detail"`
			} `json:"stream_detail"`
		} `json:"account_details"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 64<<20)).Decode(&j); err != nil {
		return ConsumerState{}, err
	}
	for _, a := range j.Accounts {
		for _, s := range a.Streams {
			if s.Name != stream {
				continue
			}
			for _, c := range s.Consumers {
				if c.Name == consumer {
					return c.ConsumerState, nil
				}
			}
		}
	}
	return ConsumerState{}, fmt.Errorf("report: consumer %s/%s not found", stream, consumer)
}

// PendingWatch samples a consumer every interval and keeps the maxima and the last state.
type PendingWatch struct {
	mu                    sync.Mutex
	Samples               int           `json:"samples"`
	MaxPending            int           `json:"max_pending"`
	MaxAckPending         int           `json:"max_ack_pending"`
	Last                  ConsumerState `json:"last"`
	RedeliveredDuringTest int           `json:"redelivered_during_run"`
	first                 *ConsumerState
	Errors                int `json:"errors"`
}

// Run samples until ctx ends.
func (w *PendingWatch) Run(ctx context.Context, hc *http.Client, monitorURL, stream, consumer string, every time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		w.Sample(ctx, hc, monitorURL, stream, consumer)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// Sample takes one sample.
func (w *PendingWatch) Sample(ctx context.Context, hc *http.Client, monitorURL, stream, consumer string) {
	s, err := Consumer(ctx, hc, monitorURL, stream, consumer)
	w.mu.Lock()
	defer w.mu.Unlock()
	if err != nil {
		if ctx.Err() == nil {
			w.Errors++
		}
		return
	}
	if w.first == nil {
		f := s
		w.first = &f
	}
	w.Samples++
	w.MaxPending, w.MaxAckPending, w.Last = max(w.MaxPending, s.Pending), max(w.MaxAckPending, s.AckPending), s
	w.RedeliveredDuringTest = s.Redelivered - w.first.Redelivered
}

// Snapshot returns a copy for the summary.
func (w *PendingWatch) Snapshot() map[string]any {
	w.mu.Lock()
	defer w.mu.Unlock()
	return map[string]any{"samples": w.Samples, "max_pending": w.MaxPending, "max_ack_pending": w.MaxAckPending, "last_pending": w.Last.Pending,
		"last_ack_pending": w.Last.AckPending, "redelivered_during_run": w.RedeliveredDuringTest, "errors": w.Errors}
}
