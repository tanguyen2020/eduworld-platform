package selfregcrypto

import (
	"bytes"
	"encoding/base64"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func key(b byte) string { return base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{b}, 32)) }

var cheap = Argon2Params{MemoryKiB: 64, Time: 1, Threads: 1}

func TestNotReadyWithoutKeys(t *testing.T) {
	c, err := New("", "", cheap)
	if err != nil || c.Ready() {
		t.Fatalf("ready without keys: %v %v", c.Ready(), err)
	}
	if _, err := New("short", key(1), cheap); err == nil {
		t.Fatal("malformed hash key accepted")
	}
	if _, err := New(key(1), base64.StdEncoding.EncodeToString(make([]byte, 16)), cheap); err == nil {
		t.Fatal("PII key of 16 bytes accepted (AES-256 needs 32)")
	}
}

// F135-AC-11, AC-22: device HMAC under the active (highest) version; counting matches every configured version.
func TestDeviceHashRotation(t *testing.T) {
	old, _ := New(key(1), key(9), cheap)
	rot, err := New("1:"+key(1)+",2:"+key(2), key(9), cheap)
	if err != nil {
		t.Fatal(err)
	}
	id := uuid.MustParse("0192f0a0-7b1c-7cde-8f00-000000000135")
	h1, v1 := old.DeviceHash(id)
	h2, v2 := rot.DeviceHash(id)
	if v1 != 1 || v2 != 2 || h1 == h2 || len(h1) != 64 {
		t.Fatalf("hashes %s/%d %s/%d", h1, v1, h2, v2)
	}
	all := rot.DeviceHashes(id)
	if len(all) != 2 || all[0] != h2 || all[1] != h1 {
		t.Fatalf("DeviceHashes = %v", all)
	}
	if strings.Contains(h1, id.String()) {
		t.Fatal("raw id in the hash")
	}
	if rot.KeyedHash("email", "a@b.vn") == rot.KeyedHash("username", "a@b.vn") {
		t.Fatal("purposes must not collide")
	}
}

// F135-AC-12: column encryption round trip, key version carried, tampering detected, rotation keeps old values readable.
func TestSealOpen(t *testing.T) {
	c, _ := New(key(1), key(7), cheap)
	ct, err := c.Seal([]byte("me.cua.lan@gmail.com"))
	if err != nil || bytes.Contains(ct, []byte("gmail")) {
		t.Fatalf("seal: %v", err)
	}
	pt, err := c.Open(ct)
	if err != nil || string(pt) != "me.cua.lan@gmail.com" {
		t.Fatalf("open = %q, %v", pt, err)
	}
	ct[len(ct)-1] ^= 1
	if _, err := c.Open(ct); err == nil {
		t.Fatal("tampered ciphertext opened")
	}
	rot, _ := New(key(1), "1:"+key(7)+",2:"+key(8), cheap)
	old, _ := c.Seal([]byte("2017-03-01"))
	if pt, err := rot.Open(old); err != nil || string(pt) != "2017-03-01" {
		t.Fatalf("rotated open = %q, %v", pt, err)
	}
	if nw, _ := rot.Seal([]byte("x")); nw[0] != 0 || nw[1] != 2 {
		t.Fatalf("new values use the active version, got %d", int(nw[0])<<8|int(nw[1]))
	}
}

// F135-AC-17: recovery codes are stored as argon2id PHC strings only, verified in constant time.
func TestRecoveryCodeHash(t *testing.T) {
	c, _ := New(key(1), key(7), cheap)
	h, err := c.HashRecoveryCode("ABCDEFGHJKMN")
	if err != nil || !strings.HasPrefix(h, "$argon2id$v=19$m=64,t=1,p=1$") || strings.Contains(h, "ABCDEFGHJKMN") {
		t.Fatalf("hash = %q, %v", h, err)
	}
	if h2, _ := c.HashRecoveryCode("ABCDEFGHJKMN"); h2 == h {
		t.Fatal("no salt")
	}
	if !c.VerifyRecoveryCode("ABCDEFGHJKMN", h) {
		t.Fatal("right code refused")
	}
	for _, bad := range []string{"ABCDEFGHJKMP", "", "abcdefghjkmn"} {
		if c.VerifyRecoveryCode(bad, h) {
			t.Fatalf("%q accepted", bad)
		}
	}
	for _, phc := range []string{"", "$argon2i$v=19$m=64,t=1,p=1$AAAA$AAAA", "$argon2id$v=19$m=0,t=1,p=1$AAAA$AAAA", "plain"} {
		if c.VerifyRecoveryCode("ABCDEFGHJKMN", phc) {
			t.Fatalf("malformed %q matched", phc)
		}
	}
	if len(h) > 128 {
		t.Fatalf("PHC string %d > varchar(128)", len(h))
	}
	prod, _ := New(key(1), key(7), DefaultArgon2)
	if ph, _ := prod.HashRecoveryCode("ABCDEFGHJKMN"); len(ph) > 128 || !prod.VerifyRecoveryCode("ABCDEFGHJKMN", ph) {
		t.Fatalf("production hash %q", ph)
	}
}
