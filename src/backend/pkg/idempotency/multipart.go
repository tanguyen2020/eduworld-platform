package idempotency

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"hash"
	"io"
	"mime"
	"mime/multipart"
	"strings"
)

// HashMultipart is the canonical SHA-256 of a multipart body (API_DESIGN §6): independent of the boundary, which a
// browser draws again on every retry of the same form, and of the preamble and epilogue. For each part, in the order
// sent, it covers the form name, the file name, the normalized media type and the SHA-256 and length of the content
// (decoded as multipart.Reader.NextPart decodes it). The parts are streamed: no part is held in memory.
func HashMultipart(r io.Reader, boundary string) ([32]byte, error) {
	var out [32]byte
	if boundary == "" {
		return out, errors.New("idempotency: multipart body without a boundary")
	}
	h := sha256.New()
	field(h, "multipart/form-data")
	mr := multipart.NewReader(r, boundary)
	for {
		p, err := mr.NextPart()
		if err == io.EOF { //nolint:errorlint // only a bare io.EOF is the final boundary; a wrapped one is a truncated body
			break
		}
		if err != nil {
			return out, fmt.Errorf("idempotency: multipart part: %w", err)
		}
		field(h, "part")
		field(h, p.FormName())
		field(h, p.FileName())
		field(h, mediaType(p.Header.Get("Content-Type")))
		content := sha256.New()
		n, err := io.Copy(content, p)
		_ = p.Close()
		if err != nil {
			return out, fmt.Errorf("idempotency: multipart content: %w", err)
		}
		var size [8]byte
		binary.BigEndian.PutUint64(size[:], uint64(n)) //nolint:gosec // io.Copy never returns a negative count
		h.Write(size[:])
		h.Write(content.Sum(nil))
	}
	copy(out[:], h.Sum(nil))
	return out, nil
}

// field writes s length-prefixed, so two parts can never encode alike.
func field(h hash.Hash, s string) {
	var n [8]byte
	binary.BigEndian.PutUint64(n[:], uint64(len(s)))
	h.Write(n[:])
	h.Write([]byte(s))
}

// mediaType normalizes a part Content-Type (case, spacing and parameter order do not matter); an unparsable value is
// kept as sent, trimmed.
func mediaType(v string) string {
	if v == "" {
		return ""
	}
	mt, params, err := mime.ParseMediaType(v)
	if err != nil {
		return strings.TrimSpace(v)
	}
	return mime.FormatMediaType(mt, params)
}
