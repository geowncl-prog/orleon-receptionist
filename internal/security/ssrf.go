package security

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"
)

// ValidateOutboundURL enforces HTTPS and blocks private, loopback, link-local,
// and cloud-metadata addresses (SSRF protection). When allowLocal is true,
// http://localhost and http://127.0.0.1 are permitted (e.g., for local Ollama).
func ValidateOutboundURL(raw string, allowLocal bool) (*url.URL, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme == "" || u.Host == "" {
		return nil, errors.New("invalid URL")
	}
	host := strings.ToLower(u.Hostname())
	isLocalHost := host == "localhost" || host == "127.0.0.1" || host == "::1"

	switch u.Scheme {
	case "https":
		// Allowed for public hosts (and localhost if allowLocal).
	case "http":
		if !allowLocal || !isLocalHost {
			return nil, errors.New("only https URLs are permitted (set ALLOW_LOCAL_AI=true for local Ollama)")
		}
	default:
		return nil, fmt.Errorf("unsupported URL scheme %q", u.Scheme)
	}

	if ip, err := netip.ParseAddr(host); err == nil {
		if isBlockedIP(ip) && !(allowLocal && ip.IsLoopback()) {
			return nil, fmt.Errorf("blocked private or reserved IP %s", host)
		}
	} else if isLocalHost && !allowLocal {
		return nil, errors.New("loopback host is blocked")
	}
	return u, nil
}

// NewSafeHTTPClient returns an http.Client whose DialContext verifies every
// resolved IP against private/link-local/metadata ranges (mitigating DNS rebinding).
func NewSafeHTTPClient(timeout time.Duration, allowLocal bool) *http.Client {
	dialer := &net.Dialer{Timeout: 8 * time.Second, KeepAlive: 30 * time.Second}
	transport := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(addr)
			if err != nil {
				return nil, err
			}
			ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
			if err != nil {
				return nil, err
			}
			for _, ip := range ips {
				ip = ip.Unmap()
				if isBlockedIP(ip) && !(allowLocal && ip.IsLoopback()) {
					return nil, fmt.Errorf("ssrf guard blocked resolved IP %s", ip.String())
				}
			}
			return dialer.DialContext(ctx, network, net.JoinHostPort(ips[0].String(), port))
		},
	}
	return &http.Client{
		Timeout:   timeout,
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 3 {
				return errors.New("too many redirects")
			}
			_, err := ValidateOutboundURL(req.URL.String(), allowLocal)
			return err
		},
	}
}

func isBlockedIP(ip netip.Addr) bool {
	ip = ip.Unmap()
	return ip.IsLoopback() ||
		ip.IsPrivate() ||
		ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() ||
		ip.IsMulticast() ||
		ip.IsUnspecified()
}
