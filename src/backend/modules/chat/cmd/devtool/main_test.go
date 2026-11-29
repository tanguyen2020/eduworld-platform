package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/internal/presentation/devtool"
)

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

// Outside EW_ENV=local nothing runs: no flag parsing, no connection, no lookup.
func TestRunRefusesOutsideLocal(t *testing.T) {
	for _, e := range []string{"", "dev", "staging", "production"} {
		err := run(context.Background(), []string{"open-channel", "--tenant=common", "--members=a,b"}, env(map[string]string{"EW_ENV": e}), &bytes.Buffer{})
		if !errors.Is(err, devtool.ErrNotLocal) {
			t.Fatalf("EW_ENV=%q: %v", e, err)
		}
	}
}

func TestParse(t *testing.T) {
	ok := [][]string{
		{"open-channel", "--type=party", "--tenant=common", "--members=hs.an.3a,hs.binh.3a"},
		{"open-channel", "--tenant=common", "--members-file=bots.json", "--party-size=4"},
		{"close-channel", "--tenant=common", "--party-id=" + uuid.NewString()},
		{"close-channel", "--tenant=common", "--opened-file=parties.json"},
	}
	for _, a := range ok {
		if _, err := parse(a); err != nil {
			t.Fatalf("parse(%v): %v", a, err)
		}
	}
	bad := [][]string{
		nil, {"send"}, {"open-channel", "--members=a,b"},
		{"open-channel", "--tenant=common", "--type=direct", "--members=a,b"},
		{"open-channel", "--tenant=common"},
		{"open-channel", "--tenant=common", "--members=a,b", "--members-file=bots.json"},
		{"open-channel", "--tenant=common", "--members=a,b", "--party-id=x,y"},
		{"close-channel", "--tenant=common"},
		{"open-channel", "--tenant=common", "--members=a,b", "--unknown"},
	}
	for _, a := range bad {
		if _, err := parse(a); err == nil {
			t.Fatalf("parse(%v) accepted", a)
		}
	}
	a, _ := parse([]string{"open-channel", "--tenant=common", "--members= a, ,b "})
	if strings.Join(a.members, "|") != "a|b" {
		t.Fatalf("members: %v", a.members)
	}
}

// bots.json gives user ids (else usernames); the parties file of open-channel gives the party ids to close.
func TestFiles(t *testing.T) {
	dir := t.TempDir()
	id := uuid.NewString()
	bots := filepath.Join(dir, "bots.json")
	if err := os.WriteFile(bots, []byte(`[{"username":"lb.a","user_id":"`+id+`"},{"username":"lb.b"},{}]`), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := membersOf(bots)
	if err != nil || len(got) != 2 || got[0] != id || got[1] != "lb.b" {
		t.Fatalf("membersOf = %v, %v", got, err)
	}
	party := uuid.New()
	opened := filepath.Join(dir, "parties.json")
	if err := os.WriteFile(opened, []byte(`[{"party_id":"`+party.String()+`","channel_id":"`+uuid.NewString()+`","member_ids":[]}]`), 0o600); err != nil {
		t.Fatal(err)
	}
	if ps, err := partiesOf(opened); err != nil || len(ps) != 1 || ps[0] != party.String() {
		t.Fatalf("partiesOf = %v, %v", ps, err)
	}
	if needsAdmin(uuid.NewString(), []string{uuid.NewString()}) || !needsAdmin("common", nil) || !needsAdmin(uuid.NewString(), []string{"lb.a"}) {
		t.Fatal("needsAdmin")
	}
}
