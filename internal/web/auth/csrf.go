package auth

import (
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"time"
)

// CSRF constants for header/cookie/field names.
const (
	CSRFHeaderName = "X-CSRF-Token"
	CSRFCookieName = "csrf_token"
	CSRFFormField  = "csrf_token"
	csrfBytes      = 32
)

// GenerateCSRFToken returns a URL-safe base64 token.
func GenerateCSRFToken() (string, error) {
	b := make([]byte, csrfBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	// URL-safe, no padding
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// SetCSRFCookie writes the CSRF token cookie. For double-submit approach, cookie must be readable by JS,
// so HttpOnly=false. In production, set Secure=true when using HTTPS.
func SetCSRFCookie(w http.ResponseWriter, token string, maxAge time.Duration) {
	if maxAge <= 0 {
		maxAge = 2 * time.Hour
	}
	http.SetCookie(w, &http.Cookie{
		Name:     CSRFCookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   int(maxAge.Seconds()),
		HttpOnly: false,
		Secure:   false, // TODO: flip to true behind TLS
		SameSite: http.SameSiteLaxMode,
	})
}

// ExtractCSRF returns the token provided by request via header or form body.
func ExtractCSRF(r *http.Request) string {
	token := r.Header.Get(CSRFHeaderName)
	if token != "" {
		return token
	}
	if err := r.ParseForm(); err == nil {
		if v := r.Form.Get(CSRFFormField); v != "" {
			return v
		}
	}
	return ""
}

// ValidateCSRF checks the request token against the double-submit cookie.
func ValidateCSRF(r *http.Request) bool {
	cookie, err := r.Cookie(CSRFCookieName)
	if err != nil || cookie.Value == "" {
		return false
	}
	reqToken := ExtractCSRF(r)
	if reqToken == "" {
		return false
	}
	return ConstantTimeEquals(cookie.Value, reqToken)
}
