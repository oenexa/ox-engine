package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestTokenAndGatewayIdentitySecurity(t *testing.T) {
	sec := "ox-super-secret-signing-key-2026"
	gwSec := "ox-internal-gateway-hmac-secret"

	if _, err := SignToken("short", Claims{Subject: "u1"}); err == nil {
		t.Fatalf("expected error on weak secret")
	}

	tok, err := SignToken(sec, Claims{
		Subject: "u-alice", Email: "alice@oenexa.com", Role: "admin", Scopes: []string{"repo:write"}, TokenID: "jti-1",
	})
	if err != nil {
		t.Fatalf("SignToken failed: %v", err)
	}

	got, err := VerifyToken(sec, tok)
	if err != nil || got.Subject != "u-alice" || got.Role != "admin" {
		t.Fatalf("VerifyToken failed: %v %+v", err, got)
	}
	if _, err := VerifyToken("wrong-secret-00000000", tok); err == nil {
		t.Fatalf("expected signature failure")
	}

	expired, _ := SignToken(sec, Claims{
		Subject: "u1", IssuedAt: time.Now().Add(-2 * time.Hour).Unix(), ExpiresAt: time.Now().Add(-1 * time.Hour).Unix(),
	})
	if _, err := VerifyToken(sec, expired); err == nil {
		t.Fatalf("expected expiration failure")
	}

	// Spoofed header stripping + signed internal gateway assertion
	req := httptest.NewRequest("POST", "/api/v1/repos", nil)
	req.Header.Set("X-OX-Subject", "evil-spoof")
	req.Header.Set("X-OX-Role", "admin")
	req.Header.Set("Authorization", "Bearer "+tok)

	extracted, isPAT := ExtractToken(req)
	if extracted != tok || isPAT {
		t.Fatalf("ExtractToken failed")
	}

	StripUntrustedHeaders(req)
	if req.Header.Get("X-OX-Subject") != "" {
		t.Fatalf("spoofed header was not stripped")
	}

	SignGatewayIdentity(req, gwSec, got)
	verified, ok := VerifyGatewayIdentity(req, gwSec)
	if !ok || verified.Subject != "u-alice" || verified.Role != "admin" {
		t.Fatalf("VerifyGatewayIdentity failed")
	}

	// Forged signature rejected
	req.Header.Set("X-OX-Subject", "bob")
	if _, ok := VerifyGatewayIdentity(req, gwSec); ok {
		t.Fatalf("tampered X-OX-Subject should fail gateway verification")
	}

	// PAT + Cookie + Basic auth extraction
	reqPAT := httptest.NewRequest("GET", "/git/x", nil)
	reqPAT.SetBasicAuth("alice", "oxp_livepat123")
	if t2, pat := ExtractToken(reqPAT); t2 != "oxp_livepat123" || !pat {
		t.Fatalf("expected basic PAT extraction")
	}

	reqCookie := httptest.NewRequest("POST", "/api/v1/repos", nil)
	reqCookie.AddCookie(&http.Cookie{Name: SessionCookieName, Value: tok})
	if t3, _ := ExtractToken(reqCookie); t3 != tok {
		t.Fatalf("expected session cookie extraction")
	}

	// Edge cases
	if t4, _ := ExtractToken(httptest.NewRequest("GET", "/", nil)); t4 != "" {
		t.Fatalf("expected empty token")
	}
	if _, err := SignToken(sec, Claims{}); err == nil {
		t.Fatalf("expected empty subject error")
	}
	if _, err := VerifyToken(sec, "bad.jwt"); err == nil {
		t.Fatalf("expected malformed token error")
	}
	if _, ok := VerifyGatewayIdentity(httptest.NewRequest("GET", "/", nil), "short"); ok {
		t.Fatalf("expected short secret fail")
	}
	if _, ok := VerifyGatewayIdentity(httptest.NewRequest("GET", "/", nil), gwSec); ok {
		t.Fatalf("expected missing headers fail")
	}
	reqPAT2 := httptest.NewRequest("GET", "/", nil)
	reqPAT2.Header.Set("Authorization", "Bearer oxp_bearer123")
	if t5, pat := ExtractToken(reqPAT2); t5 != "oxp_bearer123" || !pat {
		t.Fatalf("expected bearer PAT extraction")
	}
}
