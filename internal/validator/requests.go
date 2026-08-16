package validator

import (
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/example/linkhub/internal/model"
)

const (
	MaxURLLength      = 4096
	MaxDescriptionLen = 500
	MaxCodeLength     = 12
	MinCodeLength     = 3
)

// CreateLinkRequest is the payload for POST /api/v1/links.
type CreateLinkRequest struct {
	TargetURL   string     `json:"target_url"`
	Code        string     `json:"code"` // optional custom alias
	Description string     `json:"description"`
	ExpiresAt   *time.Time `json:"expires_at"` // optional
}

func (r *CreateLinkRequest) Validate() model.ValidationErrors {
	var errs model.ValidationErrors

	target := strings.TrimSpace(r.TargetURL)
	if target == "" {
		errs.Add("target_url", "is required")
	} else if utf8.RuneCountInString(target) > MaxURLLength {
		errs.Add("target_url", "exceeds maximum length")
	} else if !isValidURL(target) {
		errs.Add("target_url", "must be a valid URL")
	}

	code := strings.TrimSpace(r.Code)
	if code != "" {
		if utf8.RuneCountInString(code) > MaxCodeLength {
			errs.Add("code", "is too long")
		}
		if utf8.RuneCountInString(code) < MinCodeLength {
			errs.Add("code", "is too short")
		}
		for _, c := range code {
			if !isAlnum(c) {
				errs.Add("code", "must be alphanumeric")
				break
			}
		}
	}

	if utf8.RuneCountInString(r.Description) > MaxDescriptionLen {
		errs.Add("description", "exceeds maximum length")
	}
	return errs
}

func (r *CreateLinkRequest) ToLink() *model.Link {
	return &model.Link{
		TargetURL:   r.TargetURL,
		Code:        strings.ToLower(strings.TrimSpace(r.Code)),
		Description: r.Description,
		ExpiresAt:   r.ExpiresAt,
	}
}

func isValidURL(s string) bool {
	if s == "" {
		return false
	}
	u, err := url.Parse(s)
	return err == nil && u.Scheme != "" && (u.Host != "" || (u.Scheme == "file"))
}

func isAlnum(c rune) bool {
	return (c >= '0' && c <= '9') || (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z')
}
