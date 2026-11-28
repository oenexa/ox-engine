package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

func handleSAMLCLI(client *APIClient, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: ox org saml <get|set|metadata|disable> <org-slug> [args]")
	}
	action := args[0]

	switch action {
	case "get":
		if len(args) < 2 {
			return fmt.Errorf("usage: ox org saml get <org-slug>")
		}
		slug := args[1]
		_, body, err := client.Request("GET", fmt.Sprintf("/api/v1/orgs/%s/saml", slug), nil)
		if err != nil {
			return err
		}
		var cfg map[string]interface{}
		_ = json.Unmarshal(body, &cfg)
		fmt.Printf("Organization:         %s\n", slug)
		fmt.Printf("IdP Entity ID:        %v\n", cfg["idp_entity_id"])
		fmt.Printf("IdP SSO URL:          %v\n", cfg["idp_sso_url"])
		fmt.Printf("SP Entity ID:         %v\n", cfg["sp_entity_id"])
		fmt.Printf("Enforcement:          %v\n", cfg["enforcement"])
		fmt.Printf("Allow IdP Initiated:  %v\n", cfg["allow_idp_initiated"])
		return nil

	case "set":
		if len(args) < 5 {
			return fmt.Errorf("usage: ox org saml set <org-slug> <idp_entity_id> <idp_sso_url> <idp_certificate> [--enforcement=optional|required]")
		}
		slug := args[1]
		idpEntityID := args[2]
		idpSSOURL := args[3]
		idpCert := args[4]
		enforcement := "optional"
		for _, a := range args[5:] {
			if strings.HasPrefix(a, "--enforcement=") {
				enforcement = strings.TrimPrefix(a, "--enforcement=")
			}
		}

		payload := map[string]interface{}{
			"idp_entity_id":       idpEntityID,
			"idp_sso_url":         idpSSOURL,
			"idp_certificate":    idpCert,
			"enforcement":         enforcement,
			"allow_idp_initiated": true,
		}
		_, body, err := client.Request("PUT", fmt.Sprintf("/api/v1/orgs/%s/saml", slug), payload)
		if err != nil {
			return err
		}
		var out map[string]interface{}
		_ = json.Unmarshal(body, &out)
		fmt.Printf("✓ Configured SAML SSO for %s (IdP: %s, enforcement: %s)\n", slug, idpEntityID, enforcement)
		return nil

	case "metadata":
		if len(args) < 2 {
			return fmt.Errorf("usage: ox org saml metadata <org-slug>")
		}
		slug := args[1]
		_, body, err := client.Request("GET", fmt.Sprintf("/api/v1/auth/saml/metadata?org=%s", slug), nil)
		if err != nil {
			return err
		}
		fmt.Println(string(body))
		return nil

	case "disable":
		if len(args) < 2 {
			return fmt.Errorf("usage: ox org saml disable <org-slug>")
		}
		slug := args[1]
		_, _, err := client.Request("DELETE", fmt.Sprintf("/api/v1/orgs/%s/saml", slug), nil)
		if err != nil {
			return err
		}
		fmt.Printf("✓ Disabled SAML SSO for organization %s\n", slug)
		return nil

	default:
		return fmt.Errorf("unknown saml action: %s (choose from get, set, metadata, disable)", action)
	}
}
