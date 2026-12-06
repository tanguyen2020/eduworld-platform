package sis

import (
	"strings"
	"testing"
)

// OQ F011-2 (T042): EW_SIS_ID_HASH_KEYS parsing, current key for new hashes, every key for matching.
func TestIDHashKeys(t *testing.T) {
	s1, s2 := strings.Repeat("a", 16), strings.Repeat("b", 20)
	keys, err := ParseIDHashKeys(" k2026:" + s2 + " , k2025:" + s1)
	if err != nil || len(keys) != 2 || keys[0].KID != "k2026" || keys[1].KID != "k2025" {
		t.Fatalf("parse = %+v %v", keys, err)
	}
	kid, h := keys.Hash(" 0123 456 ")
	if kid != "k2026" || h != NationalIDHash([]byte(s2), "0123456") || len(h) != 64 {
		t.Fatalf("hash = %s %s", kid, h)
	}
	all := keys.Hashes("0123456")
	if len(all) != 2 || all[0] != h || all[1] != NationalIDHash([]byte(s1), "0123456") {
		t.Fatalf("hashes = %v", all)
	}
	if kid, h := keys.Hash(""); kid != "" || h != "" {
		t.Fatal("no id must give no hash")
	}
	if kid, h := IDHashKeys(nil).Hash("1"); kid != "" || h != "" || IDHashKeys(nil).Hashes("1") != nil {
		t.Fatal("no key must give no hash")
	}
	if k, err := ParseIDHashKeys(""); err != nil || k != nil {
		t.Fatalf("empty = %v %v", k, err)
	}
	for _, bad := range []string{"nokid", "K1:" + s1, "k1:short", "k1:" + s1 + ",k1:" + s2, ":" + s1, "k1:" + s1 + ",", strings.Repeat("k", 33) + ":" + s1} {
		if _, err := ParseIDHashKeys(bad); err == nil {
			t.Errorf("%q accepted", bad)
		} else if strings.Contains(err.Error(), s1) || strings.Contains(err.Error(), s2) {
			t.Errorf("error leaks a secret: %v", err)
		}
	}
	// The older single key stays in effect for matching (kid default), after the listed keys.
	env, err := IDHashKeysFromEnv("k2026:"+s2, s1)
	if err != nil || len(env) != 2 || env[0].KID != "k2026" || env[1].KID != LegacyIDHashKID {
		t.Fatalf("env = %+v %v", env, err)
	}
	if env, err := IDHashKeysFromEnv("", s1); err != nil || len(env) != 1 || env[0].KID != LegacyIDHashKID {
		t.Fatalf("legacy only = %+v %v", env, err)
	}
	if env, err := IDHashKeysFromEnv("default:"+s2, s1); err != nil || len(env) != 1 || string(env[0].Secret) != s2 {
		t.Fatalf("listed default wins = %+v %v", env, err)
	}
	if _, err := IDHashKeysFromEnv("bad", s1); err == nil {
		t.Fatal("bad list accepted")
	}
}
