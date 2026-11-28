package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOXCLISAMLCommands(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		p := r.URL.Path
		m := r.Method

		switch {
		case m == "GET" && p == "/api/v1/orgs/test-corp/saml":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"id":                  "saml_cfg_123",
				"idp_entity_id":       "https://idp.okta.com/exk123",
				"idp_sso_url":         "https://idp.okta.com/sso",
				"sp_entity_id":        "https://hub.oenexa.com/saml/test-corp",
				"enforcement":         "optional",
				"allow_idp_initiated": true,
			})
		case m == "PUT" && p == "/api/v1/orgs/test-corp/saml":
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"id":            "saml_cfg_123",
				"idp_entity_id": "https://idp.okta.com/exk123",
				"enforcement":   "required",
			})
		case m == "GET" && p == "/api/v1/auth/saml/metadata":
			w.Header().Set("Content-Type", "application/xml")
			_, _ = w.Write([]byte("<md:EntityDescriptor entityID=\"https://hub.oenexa.com/saml/test-corp\"></md:EntityDescriptor>"))
		case m == "DELETE" && p == "/api/v1/orgs/test-corp/saml":
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"deleted": true})
		default:
			http.NotFound(w, r)
		}
	}))
	defer ts.Close()

	client := &APIClient{BaseURL: ts.URL, Token: "test-token", HTTPClient: ts.Client()}

	// 1. Get SAML configuration
	if err := handleOrgCLI(client, []string{"saml", "get", "test-corp"}); err != nil {
		t.Fatalf("saml get failed: %v", err)
	}

	// 2. Set SAML configuration
	if err := handleOrgCLI(client, []string{
		"saml", "set", "test-corp",
		"https://idp.okta.com/exk123", "https://idp.okta.com/sso", "CERT_PEM_BASE64",
		"--enforcement=required",
	}); err != nil {
		t.Fatalf("saml set failed: %v", err)
	}

	// 3. Metadata download
	if err := handleOrgCLI(client, []string{"saml", "metadata", "test-corp"}); err != nil {
		t.Fatalf("saml metadata failed: %v", err)
	}

	// 4. Disable SAML
	if err := handleOrgCLI(client, []string{"saml", "disable", "test-corp"}); err != nil {
		t.Fatalf("saml disable failed: %v", err)
	}
}
