package main

import (
	"context"
	"errors"
	"testing"

	"github.com/tanguyen2020/eduworld-platform/src/backend/tools/loadbot/internal/localadmin"
)

func TestRefusesOutsideLocal(t *testing.T) {
	for _, e := range []string{"", "dev", "staging", "production"} {
		err := run(context.Background(), []string{"-count", "2"}, func(k string) string {
			if k == "EW_ENV" {
				return e
			}
			return "x"
		})
		if !errors.Is(err, localadmin.ErrNotLocal) {
			t.Fatalf("EW_ENV=%q: %v", e, err)
		}
	}
}

func TestParseAndStudents(t *testing.T) {
	for _, bad := range [][]string{{"-count", "0"}, {"-count", "501"}, {"-grade", "7"}, {"-prefix", "lb"}, {"-prefix", "a."}} {
		if _, err := parse(bad); err == nil {
			t.Fatalf("parse(%v) accepted", bad)
		}
	}
	c, err := parse([]string{"-count", "3", "-prefix", "lb.test."})
	if err != nil {
		t.Fatal(err)
	}
	if !c.Nickname || c.ClientVersion == "" {
		t.Fatalf("nickname step on by default (hub joins need a nickname): %+v", c)
	}
	if off, err := parse([]string{"-nickname=false"}); err != nil || off.Nickname {
		t.Fatalf("-nickname=false: %+v %v", off, err)
	}
	s := Students(c)
	if len(s) != 3 || s[0].Username != "lb.test.001" || s[2].Username != "lb.test.003" || s[0].GradeLevel != 3 {
		t.Fatalf("students %+v", s)
	}
	for _, x := range s {
		if !localadmin.IsBot(x.Username, c.Prefix) {
			t.Fatalf("%s is not a bot of %s", x.Username, c.Prefix)
		}
	}
}
