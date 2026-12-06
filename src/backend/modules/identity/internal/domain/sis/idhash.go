package sis

import (
	"fmt"
	"regexp"
	"strings"
)

// IDHashKey is one key of the national student id hash with its key id (OQ F011-2, SIS_INTEGRATION §2).
type IDHashKey struct {
	KID    string
	Secret []byte
}

// IDHashKeys are the keys in effect, the current key first: a new hash is made with the current key and stored with
// its kid; a lookup compares the hashes of every key in effect, so a rotation never breaks transfer matching of the
// records hashed with an older key (OQ F011-2 [Confirmed — owner 2026-11-20]).
type IDHashKeys []IDHashKey

// LegacyIDHashKID is the kid of the single key of EW_SIS_ID_HASH_KEY (before key ids existed).
const LegacyIDHashKID = "default"

// MinIDHashSecretLen is the minimum length of a hash secret in bytes [Proposed]: a short secret would let an attacker
// enumerate national ids (short numeric strings) offline.
const MinIDHashSecretLen = 16

var kidRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,31}$`)

// ParseIDHashKeys reads EW_SIS_ID_HASH_KEYS: "kid:secret[,kid:secret…]", the current key first. Empty = no key.
// The kid matches ^[a-z0-9][a-z0-9_-]{0,31}$ (stored in a varchar(32)); kids are unique; a secret has at least
// MinIDHashSecretLen bytes. The error never contains a secret.
func ParseIDHashKeys(spec string) (IDHashKeys, error) {
	spec = strings.TrimSpace(spec)
	if spec == "" {
		return nil, nil
	}
	var out IDHashKeys
	seen := map[string]bool{}
	for i, part := range strings.Split(spec, ",") {
		kid, secret, ok := strings.Cut(strings.TrimSpace(part), ":")
		if !ok {
			return nil, fmt.Errorf("EW_SIS_ID_HASH_KEYS: entry %d is not kid:secret", i+1)
		}
		kid = strings.TrimSpace(kid)
		if !kidRe.MatchString(kid) {
			return nil, fmt.Errorf("EW_SIS_ID_HASH_KEYS: entry %d: kid must match %s", i+1, kidRe.String())
		}
		if seen[kid] {
			return nil, fmt.Errorf("EW_SIS_ID_HASH_KEYS: kid %q is repeated", kid)
		}
		if len(secret) < MinIDHashSecretLen {
			return nil, fmt.Errorf("EW_SIS_ID_HASH_KEYS: secret of kid %q is shorter than %d bytes", kid, MinIDHashSecretLen)
		}
		seen[kid] = true
		out = append(out, IDHashKey{KID: kid, Secret: []byte(secret)})
	}
	return out, nil
}

// IDHashKeysFromEnv combines EW_SIS_ID_HASH_KEYS (keys with kid) and the older EW_SIS_ID_HASH_KEY (one key, kid
// LegacyIDHashKID, kept for matching after the keys moved to EW_SIS_ID_HASH_KEYS unless its kid is already listed).
func IDHashKeysFromEnv(keys, legacy string) (IDHashKeys, error) {
	out, err := ParseIDHashKeys(keys)
	if err != nil {
		return nil, err
	}
	if legacy = strings.TrimSpace(legacy); legacy == "" {
		return out, nil
	}
	for _, k := range out {
		if k.KID == LegacyIDHashKID {
			return out, nil
		}
	}
	return append(out, IDHashKey{KID: LegacyIDHashKID, Secret: []byte(legacy)}), nil
}

// Hash returns the kid of the current key and the hash of id with it ("" when no key or no id).
func (k IDHashKeys) Hash(id string) (kid, hash string) {
	if len(k) == 0 {
		return "", ""
	}
	if hash = NationalIDHash(k[0].Secret, id); hash == "" {
		return "", ""
	}
	return k[0].KID, hash
}

// Hashes returns the hash of id with every key in effect, current key first (nil when no key or no id).
func (k IDHashKeys) Hashes(id string) []string {
	var out []string
	for _, key := range k {
		if h := NationalIDHash(key.Secret, id); h != "" {
			out = append(out, h)
		}
	}
	return out
}
