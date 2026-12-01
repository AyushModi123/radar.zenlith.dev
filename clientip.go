package main

import (
	"net"
	"net/http"
	"net/netip"
	"strings"
)

// clientIP returns the address a request really came from, for per-IP limits
// (and, in share, network-room grouping).
//
// X-Forwarded-For is a list that every proxy appends to, so only its RIGHT
// end is trustworthy: anything to the left may have been typed by the client.
// We walk it from the right, skipping hops we trust (private addresses of the
// hosting platform's own proxies), and stop at the first public address —
// the one our own edge saw. If that address is a Cloudflare edge, the request
// really did come through Cloudflare, so Cloudflare's CF-Connecting-IP
// header (which Cloudflare overwrites, never forwards) names the client.
//
// This works whether or not Cloudflare proxies the domain, and a client can
// no longer pick its IP by sending its own X-Forwarded-For or CF-Connecting-IP.
func clientIP(r *http.Request) string {
	hops := []string{}
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		hops = append(hops, strings.Split(xff, ",")...)
	}
	remote := r.RemoteAddr
	if host, _, err := net.SplitHostPort(remote); err == nil {
		remote = host
	}
	hops = append(hops, remote)

	for i := len(hops) - 1; i >= 0; i-- {
		ip, err := netip.ParseAddr(strings.TrimSpace(hops[i]))
		if err != nil {
			break // malformed: nothing further left can be trusted
		}
		ip = ip.Unmap()
		if isCloudflare(ip) {
			if cf, err := netip.ParseAddr(strings.TrimSpace(r.Header.Get("CF-Connecting-IP"))); err == nil {
				return cf.Unmap().String()
			}
			continue
		}
		if ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() || isCGNAT(ip) {
			continue // the platform's own internal proxy hop
		}
		return ip.String()
	}
	// Only internal hops (local development, LAN testing): use the socket peer.
	return remote
}

var cgnat = netip.MustParsePrefix("100.64.0.0/10")

func isCGNAT(ip netip.Addr) bool { return cgnat.Contains(ip) }

// Cloudflare's published edge ranges: https://www.cloudflare.com/ips/
var cloudflareRanges = func() []netip.Prefix {
	cidrs := []string{
		"173.245.48.0/20", "103.21.244.0/22", "103.22.200.0/22", "103.31.4.0/22",
		"141.101.64.0/18", "108.162.192.0/18", "190.93.240.0/20", "188.114.96.0/20",
		"197.234.240.0/22", "198.41.128.0/17", "162.158.0.0/15", "104.16.0.0/13",
		"104.24.0.0/14", "172.64.0.0/13", "131.0.72.0/22",
		"2400:cb00::/32", "2606:4700::/32", "2803:f800::/32", "2405:b500::/32",
		"2405:8100::/32", "2a06:98c0::/29", "2c0f:f248::/32",
	}
	out := make([]netip.Prefix, len(cidrs))
	for i, c := range cidrs {
		out[i] = netip.MustParsePrefix(c)
	}
	return out
}()

func isCloudflare(ip netip.Addr) bool {
	for _, p := range cloudflareRanges {
		if p.Contains(ip) {
			return true
		}
	}
	return false
}
