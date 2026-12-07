// Package moderationcfg loads the embedded configuration of the moderation engine (seed/normalization).
package moderationcfg

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/internal/domain/moderation"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/internal/domain/moderation/normalize"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/internal/domain/moderation/pii"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/internal/domain/moderation/risk"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/seed/normalization"
)

type targets struct {
	BullyingTargets []string `json:"bullying_targets"`
}

// Load decodes the embedded configuration (normalization.v1.json).
func Load() (moderation.Config, error) {
	var n normalize.Config
	var p pii.Config
	var t targets
	for _, v := range []any{&n, &p, &t} {
		if err := json.Unmarshal(normalization.V1, v); err != nil {
			return moderation.Config{}, fmt.Errorf("chat: moderation config: %w", err)
		}
	}
	if n.Version < 1 || len(n.Leet) == 0 || len(p.NumberWords) == 0 || len(p.SocialApps) == 0 {
		return moderation.Config{}, fmt.Errorf("chat: moderation config: incomplete (version %d)", n.Version)
	}
	return moderation.Config{Normalize: n, PII: p, BullyingTargets: t.BullyingTargets}, nil
}

// MustEngine returns the engine of the embedded configuration (tests, wiring); it panics on a broken embedded file,
// which TestModerationConfig guards.
func MustEngine() *moderation.Engine {
	c, err := Load()
	if err != nil {
		panic(err)
	}
	return moderation.NewEngine(c)
}

type riskWindow struct {
	Count         int `json:"count"`
	Senders       int `json:"senders"`
	WindowSeconds int `json:"window_seconds"`
}

type riskDoc struct {
	Thresholds *struct {
		BullyingRepeat riskWindow `json:"bullying_repeat"`
		BullyingGang   riskWindow `json:"bullying_gang"`
		Grooming       riskWindow `json:"grooming"`
	} `json:"risk_signal_thresholds"`
}

// RiskThresholds decodes risk_signal_thresholds of the embedded configuration (CONFIG_DEFAULTS, owner CHILD_SAFETY §8)
// for chat-moderation-async (F121 T050); a missing or non-positive value is an error (never a silent default).
func RiskThresholds() (risk.Thresholds, error) {
	var d riskDoc
	if err := json.Unmarshal(normalization.V1, &d); err != nil || d.Thresholds == nil {
		return risk.Thresholds{}, fmt.Errorf("chat: risk_signal_thresholds: %w", errors.Join(err, risk.ErrThresholds))
	}
	w := func(n, s int) risk.Window { return risk.Window{Count: n, Window: time.Duration(s) * time.Second} }
	t := risk.Thresholds{BullyingRepeat: w(d.Thresholds.BullyingRepeat.Count, d.Thresholds.BullyingRepeat.WindowSeconds),
		BullyingGang: w(d.Thresholds.BullyingGang.Senders, d.Thresholds.BullyingGang.WindowSeconds),
		Grooming:     w(d.Thresholds.Grooming.Count, d.Thresholds.Grooming.WindowSeconds)}
	if err := t.Check(); err != nil {
		return risk.Thresholds{}, fmt.Errorf("chat: risk_signal_thresholds: %w", err)
	}
	return t, nil
}
