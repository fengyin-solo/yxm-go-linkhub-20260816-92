package validator

import (
	"testing"
	"time"
)

func TestCreateLinkRequestValidate(t *testing.T) {
	valid := CreateLinkRequest{TargetURL: "https://example.com"}
	if errs := valid.Validate(); errs.HasErrors() {
		t.Errorf("valid request rejected: %v", errs)
	}

	missing := CreateLinkRequest{}
	errs := missing.Validate()
	if !errs.HasErrors() {
		t.Fatal("empty request should fail")
	}
	fields := map[string]bool{}
	for _, e := range errs {
		fields[e.Field] = true
	}
	if !fields["target_url"] {
		t.Errorf("expected target_url error, got %v", errs)
	}
}

func TestCreateLinkRequestBadURL(t *testing.T) {
	req := CreateLinkRequest{TargetURL: "not-a-url"}
	if errs := req.Validate(); !errs.HasErrors() {
		t.Error("invalid URL should fail")
	}
}

func TestCreateLinkRequestBadCode(t *testing.T) {
	cases := []struct {
		name  string
		code  string
		valid bool
	}{
		{"ok", "abc123", true},
		{"too short", "ab", false},
		{"too long", "abcdefghijklmnop", false},
		{"has dash", "abc-123", false},
	}
	for _, c := range cases {
		req := CreateLinkRequest{TargetURL: "https://example.com", Code: c.code}
		errs := req.Validate()
		hasErr := errs.HasErrors()
		if hasErr != !c.valid {
			t.Errorf("%s: errs=%v, valid=%v", c.name, errs, c.valid)
		}
	}
}

func TestCreateLinkRequestToLink(t *testing.T) {
	due := time.Now()
	req := CreateLinkRequest{TargetURL: "  https://example.com  ", Code: "mycode", Description: "  desc  ", ExpiresAt: &due}
	link := req.ToLink()
	if link.TargetURL != "  https://example.com  " {
		t.Errorf("TargetURL = %q", link.TargetURL)
	}
	if link.Code != "mycode" {
		t.Errorf("Code = %q", link.Code)
	}
	if link.ExpiresAt == nil {
		t.Error("ExpiresAt should be set")
	}
}
