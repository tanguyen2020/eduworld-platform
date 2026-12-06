package httpx_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/httpx"
)

func req(remote string, xff ...string) *http.Request {
	r := httptest.NewRequest(http.MethodPost, "/api/v1/auth/game/login", nil)
	r.RemoteAddr = remote
	for _, v := range xff {
		r.Header.Add("X-Forwarded-For", v)
	}
	return r
}

// F002 T061 (OQ F013-5): X-Forwarded-For is read only when the connection comes from a trusted proxy, and then the
// rightmost entry that is not a trusted proxy is the client.
func TestTrustedProxiesResolve(t *testing.T) {
	tp, err := httpx.ParseTrustedProxies(" 10.0.0.0/8, 192.168.1.5 ,fd00::/8")
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		r    *http.Request
		want string
	}{
		{"untrusted connection ignores XFF", req("203.0.113.9:4000", "198.51.100.1"), "203.0.113.9"},
		{"trusted proxy, client added by APISIX", req("10.0.1.2:4000", "198.51.100.7"), "198.51.100.7"},
		{"forged leftmost entry is skipped", req("10.0.1.2:4000", "1.1.1.1, 198.51.100.7"), "198.51.100.7"},
		{"chain of trusted proxies", req("10.0.1.2:4000", "198.51.100.7, 192.168.1.5, 10.9.9.9"), "198.51.100.7"},
		{"several header lines", req("10.0.1.2:4000", "1.1.1.1", "198.51.100.7, 10.0.0.3"), "198.51.100.7"},
		{"every hop trusted: leftmost", req("10.0.1.2:4000", "10.1.1.1, 10.2.2.2"), "10.1.1.1"},
		{"no XFF from a trusted proxy", req("10.0.1.2:4000"), "10.0.1.2"},
		{"garbage stops at the last trusted hop", req("10.0.1.2:4000", "198.51.100.7, not-an-ip, 10.0.0.3"), "10.0.0.3"},
		{"entry with a port", req("10.0.1.2:4000", "198.51.100.7:5555"), "198.51.100.7"},
		{"IPv6 proxy and client", req("[fd00::1]:4000", "2001:db8::5"), "2001:db8::5"},
		{"IPv4-mapped connection", req("[::ffff:10.0.1.2]:4000", "198.51.100.7"), "198.51.100.7"},
		{"untrusted IPv4-mapped connection is canonical", req("[::ffff:203.0.113.9]:4000", "198.51.100.1"), "203.0.113.9"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := tp.Resolve(c.r); got != c.want {
				t.Fatalf("Resolve = %q, want %q", got, c.want)
			}
		})
	}
}

func TestTrustedProxiesEmptyTrustsNone(t *testing.T) {
	tp, err := httpx.ParseTrustedProxies("")
	if err != nil {
		t.Fatal(err)
	}
	if got := tp.Resolve(req("10.0.1.2:4000", "198.51.100.7")); got != "10.0.1.2" {
		t.Fatalf("Resolve = %q", got)
	}
	if _, err := httpx.ParseTrustedProxies("10.0.0.0/8,nope"); err == nil {
		t.Fatal("invalid CIDR accepted")
	}
	if _, err := httpx.ParseTrustedProxies("10.0.0.0/33"); err == nil {
		t.Fatal("invalid prefix length accepted")
	}
}

// ClientIP reads what the server middleware resolved; without it, the connection address.
func TestClientIPMiddleware(t *testing.T) {
	tp, _ := httpx.ParseTrustedProxies("10.0.0.0/8")
	var got string
	h := httpx.ClientIPMiddleware(tp)(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { got = httpx.ClientIP(r) }))
	h.ServeHTTP(httptest.NewRecorder(), req("10.0.1.2:4000", "198.51.100.7"))
	if got != "198.51.100.7" {
		t.Fatalf("ClientIP behind trusted proxy = %q", got)
	}
	if ip := httpx.ClientIP(req("10.0.1.2:4000", "198.51.100.7")); ip != "10.0.1.2" {
		t.Fatalf("ClientIP without middleware = %q", ip)
	}
}
