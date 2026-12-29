package storage

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

// F053 (Clarifications 2026-12-10): presigned URLs handed to a browser use the public endpoint (EW_S3_PUBLIC_ENDPOINT)
// and sign its Host; the backend's own calls stay on the internal endpoint; no public endpoint = the endpoint
// (unchanged behaviour); a public endpoint that is not an http(s) origin with the endpoint's path is refused.
func TestPresignUsesPublicEndpoint(t *testing.T) {
	var hosts []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hosts = append(hosts, r.Host)
		w.Header().Set("Content-Length", "3")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	internalHost := strings.TrimPrefix(srv.URL, "http://")
	build := func(public string) *S3 {
		s, err := New(Config{Endpoint: srv.URL, PublicEndpoint: public, AccessKey: "ak", SecretKey: "sk"}, srv.Client())
		if err != nil {
			t.Fatal(err)
		}
		s.clock = func() time.Time { return time.Unix(1_800_000_000, 0) }
		return s
	}
	pub, internal := build("http://localhost:4566/"), build("")
	sign := func(s *S3) []string {
		put, _, err := s.PresignPut(t.Context(), "ew-media-quarantine", "quarantine/x", 42, "image/png", 15*time.Minute)
		if err != nil {
			t.Fatal(err)
		}
		out := []string{put}
		get, err := s.PresignGet(t.Context(), "ew-exports", "exports/a.csv", time.Minute)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, get)
		return out
	}
	pubURLs, internalURLs := sign(pub), sign(internal)
	for i := range pubURLs {
		pu, _ := url.Parse(pubURLs[i])
		iu, _ := url.Parse(internalURLs[i])
		if pu.Scheme != "http" || pu.Host != "localhost:4566" || !strings.Contains(pu.Query().Get("X-Amz-SignedHeaders"), "host") {
			t.Fatalf("presigned %s", pubURLs[i])
		}
		// the signature covers the public Host: the same request signed for the internal host differs
		if iu.Host != internalHost || iu.Path != pu.Path || iu.Query().Get("X-Amz-Signature") == pu.Query().Get("X-Amz-Signature") {
			t.Fatalf("internal %s / public %s", internalURLs[i], pubURLs[i])
		}
	}
	if _, err := pub.Head(t.Context(), "ew-media-quarantine", "quarantine/x"); err != nil {
		t.Fatal(err)
	}
	if len(hosts) != 1 || hosts[0] != internalHost {
		t.Fatalf("backend call went to %v", hosts)
	}
	for _, bad := range []string{"localhost:4566", "ftp://localhost:4566", "http://localhost:4566/s3"} {
		if _, err := New(Config{Endpoint: srv.URL, PublicEndpoint: bad, AccessKey: "ak", SecretKey: "sk"}, nil); err == nil {
			t.Errorf("public endpoint %q accepted", bad)
		}
	}
}
