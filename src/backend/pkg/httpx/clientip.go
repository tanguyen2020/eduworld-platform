package httpx

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"strings"
)

// TrustedProxies are the networks of the reverse proxies in front of the server (APISIX nodes), from
// EW_TRUSTED_PROXY_CIDRS (comma-separated CIDRs or single addresses; empty = trust no proxy). Only a request whose
// connection comes from one of them has its X-Forwarded-For read (OQ F013-5, F002 T061).
type TrustedProxies struct{ prefixes []netip.Prefix }

// ParseTrustedProxies parses EW_TRUSTED_PROXY_CIDRS; "" trusts no proxy.
func ParseTrustedProxies(s string) (TrustedProxies, error) {
	var t TrustedProxies
	for _, f := range strings.Split(s, ",") {
		f = strings.TrimSpace(f)
		if f == "" {
			continue
		}
		if !strings.Contains(f, "/") {
			a, err := netip.ParseAddr(f)
			if err != nil {
				return TrustedProxies{}, fmt.Errorf("EW_TRUSTED_PROXY_CIDRS: %q is not an address or CIDR", f)
			}
			a = a.Unmap()
			t.prefixes = append(t.prefixes, netip.PrefixFrom(a, a.BitLen()))
			continue
		}
		p, err := netip.ParsePrefix(f)
		if err != nil {
			return TrustedProxies{}, fmt.Errorf("EW_TRUSTED_PROXY_CIDRS: %q is not an address or CIDR", f)
		}
		if p.Addr().Is4In6() {
			p = netip.PrefixFrom(p.Addr().Unmap(), p.Bits()-96)
		}
		t.prefixes = append(t.prefixes, p.Masked())
	}
	return t, nil
}

func (t TrustedProxies) trusts(a netip.Addr) bool {
	for _, p := range t.prefixes {
		if p.Contains(a) {
			return true
		}
	}
	return false
}

// Resolve returns the client address of r: the connection address (RemoteAddr), unless the connection comes from a
// trusted proxy, in which case the rightmost X-Forwarded-For entry that is not a trusted proxy (an entry added by an
// untrusted hop, including the client, cannot be told apart from a forged one further left, so nothing left of it is
// read). When every entry is a trusted proxy the leftmost one is used; an unparsable entry stops the walk at the last
// trusted hop. The result is only ever hashed, never stored (AGENTS R23).
func (t TrustedProxies) Resolve(r *http.Request) string {
	remote := hostOf(r.RemoteAddr)
	ra, err := netip.ParseAddr(remote)
	if err != nil || len(t.prefixes) == 0 || !t.trusts(ra.Unmap()) {
		return canonical(remote)
	}
	var hops []string
	for _, v := range r.Header.Values("X-Forwarded-For") {
		for _, h := range strings.Split(v, ",") {
			if h = strings.TrimSpace(h); h != "" {
				hops = append(hops, h)
			}
		}
	}
	client := ra.Unmap()
	for i := len(hops) - 1; i >= 0; i-- {
		a, ok := parseHop(hops[i])
		if !ok {
			break
		}
		client = a
		if !t.trusts(a) {
			break
		}
	}
	return client.String()
}

// parseHop reads one X-Forwarded-For entry: an address, optionally with a port ("1.2.3.4:5", "[::1]:5").
func parseHop(s string) (netip.Addr, bool) {
	if a, err := netip.ParseAddr(s); err == nil {
		return a.Unmap().WithZone(""), true
	}
	if ap, err := netip.ParseAddrPort(s); err == nil {
		return ap.Addr().Unmap().WithZone(""), true
	}
	return netip.Addr{}, false
}

func hostOf(remote string) string {
	host, _, err := net.SplitHostPort(remote)
	if err != nil {
		return remote
	}
	return host
}

func canonical(host string) string {
	if a, err := netip.ParseAddr(host); err == nil {
		return a.Unmap().String()
	}
	return host
}

type clientIPKey struct{}

// ClientIPMiddleware stores the client address resolved by t in the request context (installed first by NewServer).
func ClientIPMiddleware(t TrustedProxies) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), clientIPKey{}, t.Resolve(r))))
		})
	}
}

// ClientIP returns the client address of r resolved by the server (EW_TRUSTED_PROXY_CIDRS, X-Forwarded-For only from
// a trusted proxy); without the server middleware it is the connection address. Callers hash it (login_events.ip_hash)
// and never store or log it raw (AGENTS R23); it is never a rate-limit key on login (R30).
func ClientIP(r *http.Request) string {
	if s, ok := r.Context().Value(clientIPKey{}).(string); ok {
		return s
	}
	return canonical(hostOf(r.RemoteAddr))
}
