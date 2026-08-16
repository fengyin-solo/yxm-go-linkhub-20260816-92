package auth

import "testing"

func TestParseAuthorizationHeaderTrimsBearerToken(t *testing.T) {
	token, err := ParseAuthorizationHeader("  bearer   abc123  ")
	if err != nil {
		t.Fatalf("ParseAuthorizationHeader: %v", err)
	}
	if token != "abc123" {
		t.Fatalf("token = %q", token)
	}
}
