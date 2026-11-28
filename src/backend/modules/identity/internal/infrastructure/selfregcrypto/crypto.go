// Package selfregcrypto holds the secrets of student self-registration (F135, ADR-0104): HMAC of device ids, usernames
// and parent emails under a versioned key (EW_IDENTITY_DEVICE_HASH_KEY), AES-256-GCM column encryption of the birth date
// and the parent email (EW_IDENTITY_PII_KEY), and argon2id hashes of the recovery codes. Keys come from the secret store
// (Docker secret files through X_FILE in staging/production, AGENTS R3, R4); values are never logged.
package selfregcrypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"golang.org/x/crypto/argon2"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/port"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/config"
)

// keyring is a set of versioned keys; the highest version is active, the others still verify (rotation).
type keyring struct {
	active int
	keys   map[int][]byte
}

// parseKeyring reads "v:base64[,v:base64…]" or a bare base64 key (version 1); "v:text:<value>" takes the bytes of value as
// they are (local placeholders of compose only, change-me-local…). Each key has at least min bytes.
func parseKeyring(name, raw string, min, exact int) (keyring, error) {
	kr := keyring{keys: map[int][]byte{}}
	for _, part := range strings.Split(strings.TrimSpace(raw), ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		ver, b64 := 1, part
		if v, k, ok := strings.Cut(part, ":"); ok {
			n, err := strconv.Atoi(v)
			if err != nil || n < 1 || n > 32767 {
				return keyring{}, fmt.Errorf("selfregcrypto: %s: key version must be 1..32767", name)
			}
			ver, b64 = n, k
		}
		var key []byte
		var err error
		if raw, ok := strings.CutPrefix(b64, "text:"); ok {
			key = []byte(raw)
		} else {
			key, err = base64.StdEncoding.DecodeString(b64)
		}
		if err != nil || len(key) < min || (exact > 0 && len(key) != exact) {
			return keyring{}, fmt.Errorf("selfregcrypto: %s: version %d must be base64 of %d bytes", name, ver, max(min, exact))
		}
		if _, dup := kr.keys[ver]; dup {
			return keyring{}, fmt.Errorf("selfregcrypto: %s: duplicate version %d", name, ver)
		}
		kr.keys[ver] = key
		if ver > kr.active {
			kr.active = ver
		}
	}
	return kr, nil
}

func (k keyring) versions() []int {
	out := make([]int, 0, len(k.keys))
	for v := range k.keys {
		out = append(out, v)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(out)))
	return out
}

// Argon2Params are the argon2id parameters of recovery codes (OWASP 2023 minimum: 19 MiB, 2 passes, 1 lane).
type Argon2Params struct {
	MemoryKiB uint32
	Time      uint32
	Threads   uint8
}

// DefaultArgon2 is the production cost.
var DefaultArgon2 = Argon2Params{MemoryKiB: 19 * 1024, Time: 2, Threads: 1}

// Crypto implements port.SelfRegistrationCrypto. The zero value is not Ready (self-registration answers disabled).
type Crypto struct {
	hash   keyring
	pii    keyring
	argon2 Argon2Params
}

var _ port.SelfRegistrationCrypto = (*Crypto)(nil)

// New builds the crypto from raw keyrings (tests); empty values leave it not Ready.
func New(hashKeys, piiKeys string, p Argon2Params) (*Crypto, error) {
	c := &Crypto{argon2: p}
	var err error
	if hashKeys != "" {
		if c.hash, err = parseKeyring("EW_IDENTITY_DEVICE_HASH_KEY", hashKeys, 32, 0); err != nil {
			return nil, err
		}
	}
	if piiKeys != "" {
		if c.pii, err = parseKeyring("EW_IDENTITY_PII_KEY", piiKeys, 32, 32); err != nil {
			return nil, err
		}
	}
	return c, nil
}

// FromConfig reads EW_IDENTITY_DEVICE_HASH_KEY(_FILE) and EW_IDENTITY_PII_KEY(_FILE). Both missing → not Ready
// (getRegistrationTerms.enabled = false); a malformed value fails the start (reported by name only).
func FromConfig(c *config.Config) (*Crypto, error) {
	return New(c.String("EW_IDENTITY_DEVICE_HASH_KEY"), c.String("EW_IDENTITY_PII_KEY"), DefaultArgon2)
}

// Ready reports whether both keys are configured.
func (c *Crypto) Ready() bool { return c != nil && c.hash.active > 0 && c.pii.active > 0 }

func mac(key []byte, purpose, value string) string {
	m := hmac.New(sha256.New, key)
	_, _ = m.Write([]byte(purpose))
	_, _ = m.Write([]byte{0})
	_, _ = m.Write([]byte(value))
	return hex.EncodeToString(m.Sum(nil))
}

// DeviceHash returns the HMAC of the device id under the active key and its version.
func (c *Crypto) DeviceHash(id uuid.UUID) (string, int16) {
	return mac(c.hash.keys[c.hash.active], "device", id.String()), int16(c.hash.active)
}

// DeviceHashes returns the HMAC of the device id under every key still configured (limits count across a rotation).
func (c *Crypto) DeviceHashes(id uuid.UUID) []string {
	out := make([]string, 0, len(c.hash.keys))
	for _, v := range c.hash.versions() {
		out = append(out, mac(c.hash.keys[v], "device", id.String()))
	}
	return out
}

// KeyedHash returns the HMAC (active key) of a normalized value for a purpose (username, email).
func (c *Crypto) KeyedHash(purpose, value string) string {
	return mac(c.hash.keys[c.hash.active], purpose, value)
}

// Seal encrypts b with AES-256-GCM under the active PII key: version (2 bytes) | nonce | ciphertext.
func (c *Crypto) Seal(b []byte) ([]byte, error) {
	gcm, err := c.gcm(c.pii.active)
	if err != nil {
		return nil, err
	}
	out := make([]byte, 2, 2+gcm.NonceSize()+len(b)+gcm.Overhead())
	out[0], out[1] = byte(c.pii.active>>8), byte(c.pii.active)
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	out = append(out, nonce...)
	return gcm.Seal(out, nonce, b, out[:2]), nil
}

// Open decrypts a value of Seal with the key of its version.
func (c *Crypto) Open(b []byte) ([]byte, error) {
	if len(b) < 2 {
		return nil, errors.New("selfregcrypto: ciphertext too short")
	}
	gcm, err := c.gcm(int(b[0])<<8 | int(b[1]))
	if err != nil {
		return nil, err
	}
	n := gcm.NonceSize()
	if len(b) < 2+n {
		return nil, errors.New("selfregcrypto: ciphertext too short")
	}
	return gcm.Open(nil, b[2:2+n], b[2+n:], b[:2])
}

func (c *Crypto) gcm(ver int) (cipher.AEAD, error) {
	key, ok := c.pii.keys[ver]
	if !ok {
		return nil, fmt.Errorf("selfregcrypto: no PII key of version %d", ver)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

// HashRecoveryCode returns the argon2id PHC string of a normalized code.
func (c *Crypto) HashRecoveryCode(code string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	p := c.argon2
	sum := argon2.IDKey([]byte(code), salt, p.Time, p.MemoryKiB, p.Threads, 32)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version, p.MemoryKiB, p.Time, p.Threads,
		base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(sum)), nil
}

// VerifyRecoveryCode compares a normalized code with a PHC string in constant time. A malformed hash never matches.
func (c *Crypto) VerifyRecoveryCode(code, phc string) bool {
	parts := strings.Split(phc, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false
	}
	var m, t uint32
	var p uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &m, &t, &p); err != nil || m == 0 || t == 0 || p == 0 || m > 1<<20 {
		return false
	}
	salt, err1 := base64.RawStdEncoding.DecodeString(parts[4])
	want, err2 := base64.RawStdEncoding.DecodeString(parts[5])
	if err1 != nil || err2 != nil || len(want) == 0 {
		return false
	}
	got := argon2.IDKey([]byte(code), salt, t, m, p, uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1
}

// DummyVerify spends the time of one verification (unknown username: the 401 is not faster, F135-AC-19).
func (c *Crypto) DummyVerify(code string) {
	p := c.argon2
	_ = argon2.IDKey([]byte(code), make([]byte, 16), p.Time, p.MemoryKiB, p.Threads, 32)
}
