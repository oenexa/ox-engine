package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const SessionCookieName = "ox_session"

type Claims struct {
	Subject   string   `json:"sub"`
	Email     string   `json:"email"`
	Role      string   `json:"role"`
	Scopes    []string `json:"scopes,omitempty"`
	TokenID   string   `json:"jti"`
	IssuedAt  int64    `json:"iat"`
	ExpiresAt int64    `json:"exp"`
}

// SignToken creates an HMAC-SHA256 signed session or access token.
func SignToken(secret string, c Claims) (string, error) {
	if len(secret) < 16 {
		return "", errors.New("auth signing secret must be at least 16 characters")
	}
	if c.Subject == "" {
		return "", errors.New("token subject is required")
	}
	now := time.Now().UTC().Unix()
	if c.IssuedAt == 0 {
		c.IssuedAt = now
	}
	if c.ExpiresAt == 0 {
		c.ExpiresAt = now + 3600
	}
	hdr := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
	payloadBytes, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	payload := base64.RawURLEncoding.EncodeToString(payloadBytes)
	sig := computeHMAC(secret, hdr+"."+payload)
	return hdr + "." + payload + "." + sig, nil
}

// VerifyToken validates signature and expiry; fails closed on any mismatch.
func VerifyToken(secret, raw string) (*Claims, error) {
	if len(secret) < 16 || raw == "" {
		return nil, errors.New("unauthorized")
	}
	parts := strings.Split(raw, ".")
	if len(parts) != 3 {
		return nil, errors.New("malformed token")
	}
	expected := computeHMAC(secret, parts[0]+"."+parts[1])
	if !hmac.Equal([]byte(expected), []byte(parts[2])) {
		return nil, errors.New("invalid token signature")
	}
	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, errors.New("invalid token encoding")
	}
	var c Claims
	if err := json.Unmarshal(payloadBytes, &c); err != nil {
		return nil, errors.New("invalid token claims")
	}
	if c.Subject == "" || time.Now().UTC().Unix() > c.ExpiresAt {
		return nil, errors.New("token expired or invalid")
	}
	return &c, nil
}

// ExtractToken retrieves Bearer JWT, Basic PAT password, or HttpOnly ox_session cookie.
func ExtractToken(r *http.Request) (token string, isPAT bool) {
	ah := strings.TrimSpace(r.Header.Get("Authorization"))
	if strings.HasPrefix(ah, "Bearer ") {
		t := strings.TrimSpace(strings.TrimPrefix(ah, "Bearer "))
		if strings.HasPrefix(t, "oxp_") || strings.HasPrefix(t, "ox_pat_") {
			return t, true
		}
		return t, false
	}
	if _, pass, ok := r.BasicAuth(); ok && pass != "" {
		return pass, true
	}
	if ck, err := r.Cookie(SessionCookieName); err == nil && ck.Value != "" {
		return ck.Value, false
	}
	return "", false
}

// StripUntrustedHeaders removes any spoofable internal identity headers on ingress.
func StripUntrustedHeaders(r *http.Request) {
	for _, h := range []string{"X-OX-Subject", "X-OX-Role", "X-OX-Email", "X-OX-Scopes", "X-OX-Timestamp", "X-OX-Gateway-Sig"} {
		r.Header.Del(h)
	}
}

// SignGatewayIdentity stamps cryptographically authenticated headers before proxying upstream.
func SignGatewayIdentity(r *http.Request, gatewaySecret string, c *Claims) {
	StripUntrustedHeaders(r)
	if c == nil || len(gatewaySecret) < 16 {
		return
	}
	ts := strconv.FormatInt(time.Now().UTC().Unix(), 10)
	scopes := strings.Join(c.Scopes, ",")
	r.Header.Set("X-OX-Subject", c.Subject)
	r.Header.Set("X-OX-Role", c.Role)
	r.Header.Set("X-OX-Email", c.Email)
	r.Header.Set("X-OX-Scopes", scopes)
	r.Header.Set("X-OX-Timestamp", ts)
	msg := fmt.Sprintf("%s|%s|%s|%s|%s", c.Subject, c.Role, c.Email, scopes, ts)
	r.Header.Set("X-OX-Gateway-Sig", computeHMAC(gatewaySecret, msg))
}

// VerifyGatewayIdentity validates internal gateway signature in downstream microservices.
func VerifyGatewayIdentity(r *http.Request, gatewaySecret string) (*Claims, bool) {
	if len(gatewaySecret) < 16 {
		return nil, false
	}
	sub := r.Header.Get("X-OX-Subject")
	role := r.Header.Get("X-OX-Role")
	email := r.Header.Get("X-OX-Email")
	scopesRaw := r.Header.Get("X-OX-Scopes")
	tsStr := r.Header.Get("X-OX-Timestamp")
	sig := r.Header.Get("X-OX-Gateway-Sig")
	if sub == "" || tsStr == "" || sig == "" {
		return nil, false
	}
	ts, err := strconv.ParseInt(tsStr, 10, 64)
	if err != nil || abs64(time.Now().UTC().Unix()-ts) > 60 {
		return nil, false
	}
	msg := fmt.Sprintf("%s|%s|%s|%s|%s", sub, role, email, scopesRaw, tsStr)
	if !hmac.Equal([]byte(computeHMAC(gatewaySecret, msg)), []byte(sig)) {
		return nil, false
	}
	var scopes []string
	if scopesRaw != "" {
		scopes = strings.Split(scopesRaw, ",")
	}
	return &Claims{Subject: sub, Role: role, Email: email, Scopes: scopes}, true
}

func computeHMAC(secret, msg string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(msg))
	return hex.EncodeToString(mac.Sum(nil))
}

func abs64(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}
