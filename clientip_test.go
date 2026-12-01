package main

import (
	"net/http/httptest"
	"testing"
)

func TestClientIP(t *testing.T) {
	cases := []struct {
		name   string
		remote string
		xff    string
		cf     string
		want   string
	}{
		{"local dev, no proxy", "127.0.0.1:5000", "", "", "127.0.0.1"},
		{"LAN device, no proxy", "192.168.1.7:5000", "", "", "192.168.1.7"},
		{"direct public peer", "49.36.10.20:5000", "", "", "49.36.10.20"},
		{"behind platform proxy", "10.1.2.3:80", "49.36.10.20", "", "49.36.10.20"},
		{"spoofed XFF is ignored", "10.1.2.3:80", "1.2.3.4, 49.36.10.20", "", "49.36.10.20"},
		{"spoofed CF header without Cloudflare is ignored", "10.1.2.3:80", "49.36.10.20", "1.2.3.4", "49.36.10.20"},
		{"through Cloudflare uses CF-Connecting-IP", "10.1.2.3:80", "9.9.9.9, 162.158.1.1", "49.36.10.20", "49.36.10.20"},
		{"Cloudflare as direct peer", "172.64.1.1:443", "", "2401:4900::1", "2401:4900::1"},
		{"Cloudflare hop without CF header falls through", "10.1.2.3:80", "49.36.10.20, 162.158.1.1", "", "49.36.10.20"},
		{"malformed hop stops the walk", "10.1.2.3:80", "49.36.10.20, garbage", "", "10.1.2.3"},
		{"IPv4-mapped IPv6 is unmapped", "[::ffff:49.36.10.20]:80", "", "", "49.36.10.20"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", "/ws", nil)
			r.RemoteAddr = c.remote
			if c.xff != "" {
				r.Header.Set("X-Forwarded-For", c.xff)
			}
			if c.cf != "" {
				r.Header.Set("CF-Connecting-IP", c.cf)
			}
			if got := clientIP(r); got != c.want {
				t.Fatalf("clientIP = %q, want %q", got, c.want)
			}
		})
	}
}
