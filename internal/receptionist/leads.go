package receptionist

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	MaxLeadNameChars     = 120
	MaxLeadPhoneChars    = 40
	MaxLeadEmailChars    = 160
	MaxLeadInterestChars = 160
	MaxLeadNoteChars     = 600
)

// LeadInput is a validated customer callback enquiry ready for storage.
type LeadInput struct {
	Slug       string
	Name       string
	Phone      string
	Email      string
	Interest   string
	Note       string
	Consent    bool
	AfterHours bool
}

// Lead is a stored customer callback enquiry.
type Lead struct {
	ID         string    `json:"id"`
	Slug       string    `json:"slug"`
	Name       string    `json:"name"`
	Phone      string    `json:"phone,omitempty"`
	Email      string    `json:"email,omitempty"`
	Interest   string    `json:"interest,omitempty"`
	Note       string    `json:"note,omitempty"`
	AfterHours bool      `json:"after_hours"`
	CreatedAt  time.Time `json:"created_at"`
}

// LeadStore persists captured customer callback leads.
type LeadStore interface {
	CreateLead(ctx context.Context, in LeadInput) (Lead, error)
}

// LeadNotifier optionally alerts the business owner when a lead is captured.
type LeadNotifier interface {
	NotifyLead(ctx context.Context, a Agent, lead Lead) error
}

type leadRequest struct {
	Name     string `json:"name"`
	Phone    string `json:"phone"`
	Email    string `json:"email"`
	Interest string `json:"interest"`
	Note     string `json:"note"`
	Consent  bool   `json:"consent"`
	Website  string `json:"website"` // honeypot
}

func validateLeadRequest(slug string, req leadRequest) (LeadInput, bool, error) {
	if strings.TrimSpace(req.Website) != "" {
		return LeadInput{}, true, nil
	}
	name := strings.TrimSpace(req.Name)
	phone := strings.TrimSpace(req.Phone)
	email := strings.TrimSpace(req.Email)
	interest := strings.TrimSpace(req.Interest)
	note := strings.TrimSpace(req.Note)

	if name == "" {
		return LeadInput{}, false, errors.New("please enter your name")
	}
	if utf8.RuneCountInString(name) > MaxLeadNameChars {
		return LeadInput{}, false, errors.New("name is too long")
	}
	if phone == "" && email == "" {
		return LeadInput{}, false, errors.New("please enter a phone number or email address")
	}
	if utf8.RuneCountInString(phone) > MaxLeadPhoneChars {
		return LeadInput{}, false, errors.New("phone number is too long")
	}
	if email != "" {
		if utf8.RuneCountInString(email) > MaxLeadEmailChars || !strings.Contains(email, "@") {
			return LeadInput{}, false, errors.New("please enter a valid email address")
		}
	}
	if utf8.RuneCountInString(interest) > MaxLeadInterestChars {
		return LeadInput{}, false, errors.New("interest is too long")
	}
	if utf8.RuneCountInString(note) > MaxLeadNoteChars {
		return LeadInput{}, false, errors.New("note is too long")
	}
	if !req.Consent {
		return LeadInput{}, false, errors.New("please tick the consent box so we can contact you")
	}
	return LeadInput{
		Slug:     slug,
		Name:     name,
		Phone:    phone,
		Email:    email,
		Interest: interest,
		Note:     note,
		Consent:  true,
	}, false, nil
}
