package web

import (
	"net"
	"net/http"
	"net/netip"
	"strings"
)

// The chat speaks in a WebSocket of the same address, which older browsers do not count as 'self'.
const policy = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; " +
	"media-src 'self' blob:; worker-src 'self' blob:; object-src 'none'; base-uri 'self'; " +
	"form-action 'self'; frame-ancestors 'none'"

// proxied reports whether the request comes from a proxy of this machine or of its private network,
// the only one whose X-Forwarded headers are believed.
func proxied(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return false
	}
	ip, err := netip.ParseAddr(host)
	return err == nil && (ip.IsLoopback() || ip.IsPrivate())
}

// Secured reports whether the browser reached the site in HTTPS, directly or through a proxy.
func Secured(r *http.Request) bool {
	return r.TLS != nil || (proxied(r) && r.Header.Get("X-Forwarded-Proto") == "https")
}

// Client is the address of the browser, seen through a proxy of confidence.
func Client(r *http.Request) string {
	if proxied(r) {
		if f := r.Header.Get("X-Forwarded-For"); f != "" {
			// The last address is the one the proxy saw; the others come from the browser.
			parts := strings.Split(f, ",")
			if ip, err := netip.ParseAddr(strings.TrimSpace(parts[len(parts)-1])); err == nil {
				return ip.String()
			}
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// Secure adds the headers that keep a page from being framed, sniffed or fed with scripts from elsewhere.
func Secure(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		socket := "ws://"
		if Secured(r) {
			socket = "wss://"
		}
		h.Set("Content-Security-Policy", policy+"; connect-src 'self' "+socket+r.Host)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "same-origin")
		h.Set("Permissions-Policy", "microphone=(self), camera=(), geolocation=()")
		if Secured(r) {
			h.Set("Strict-Transport-Security", "max-age=31536000")
		}
		next.ServeHTTP(w, r)
	})
}
