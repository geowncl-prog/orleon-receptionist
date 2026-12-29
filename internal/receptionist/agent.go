package receptionist

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// DefaultDailyReplyLimit caps AI replies per business per UTC day when unset.
const DefaultDailyReplyLimit = 300

var slugPattern = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{1,38}[a-z0-9])$`)

// Contact holds the human handoff channels for a business.
type Contact struct {
	Phone    string `json:"phone,omitempty"`
	WhatsApp string `json:"whatsapp,omitempty"`
	Email    string `json:"email,omitempty"`
}

// Product is one item or service the receptionist may quote verbatim.
type Product struct {
	Name  string `json:"name"`
	Price string `json:"price,omitempty"`
	Notes string `json:"notes,omitempty"`
}

// FAQ is one approved question-and-answer pair.
type FAQ struct {
	Q string `json:"q"`
	A string `json:"a"`
}

// Agent configures one business's AI receptionist.
type Agent struct {
	Slug            string    `json:"slug"`
	BusinessName    string    `json:"business_name"`
	Kind            string    `json:"kind"`
	Country         string    `json:"country"`
	Timezone        string    `json:"timezone,omitempty"`
	Languages       []string  `json:"languages"`
	Greeting        string    `json:"greeting"`
	Location        string    `json:"location,omitempty"`
	OpeningHours    string    `json:"opening_hours,omitempty"`
	Contact         Contact   `json:"contact"`
	Services        []string  `json:"services,omitempty"`
	Products        []Product `json:"products,omitempty"`
	FAQs            []FAQ     `json:"faqs,omitempty"`
	Policies        []string  `json:"policies,omitempty"`
	Restrictions    []string  `json:"restrictions,omitempty"`
	DailyReplyLimit int       `json:"daily_reply_limit,omitempty"`
	Active          bool      `json:"active"`
	Demo            bool      `json:"demo,omitempty"`
}

func (a Agent) isAfterHours(t time.Time) bool {
	loc := time.UTC
	if strings.TrimSpace(a.Timezone) != "" {
		if l, err := time.LoadLocation(a.Timezone); err == nil {
			loc = l
		}
	}
	local := t.In(loc)
	if local.Weekday() == time.Sunday {
		return true
	}
	h := local.Hour()
	return h < 8 || h >= 18
}

// HandoffContact formats the human contact details shown in fallback & footer.
func (a Agent) HandoffContact() string {
	var parts []string
	if p := strings.TrimSpace(a.Contact.Phone); p != "" {
		parts = append(parts, "call "+p)
	}
	if w := strings.TrimSpace(a.Contact.WhatsApp); w != "" {
		parts = append(parts, "WhatsApp "+w)
	}
	if e := strings.TrimSpace(a.Contact.Email); e != "" {
		parts = append(parts, "email "+e)
	}
	if len(parts) == 0 {
		return "our team directly"
	}
	return strings.Join(parts, " or ")
}

func (a Agent) replyLimit() int {
	if a.DailyReplyLimit > 0 {
		return a.DailyReplyLimit
	}
	return DefaultDailyReplyLimit
}

// Validate checks required fields before an Agent is loaded into the Registry.
func (a Agent) Validate() error {
	if !slugPattern.MatchString(a.Slug) {
		return fmt.Errorf("invalid slug %q (use 3-40 lowercase letters, digits, dashes)", a.Slug)
	}
	if strings.TrimSpace(a.BusinessName) == "" {
		return errors.New("business_name is required")
	}
	if strings.TrimSpace(a.Kind) == "" {
		return errors.New("kind is required")
	}
	if strings.TrimSpace(a.Country) == "" {
		return errors.New("country is required")
	}
	if len(a.Languages) == 0 || strings.TrimSpace(a.Languages[0]) == "" {
		return errors.New("at least one language is required")
	}
	if strings.TrimSpace(a.Greeting) == "" {
		return errors.New("greeting is required")
	}
	if strings.TrimSpace(a.Contact.Phone) == "" && strings.TrimSpace(a.Contact.WhatsApp) == "" && strings.TrimSpace(a.Contact.Email) == "" {
		return errors.New("at least one contact method (phone, whatsapp, or email) is required")
	}
	return nil
}

// Registry stores loaded active agents keyed by slug.
type Registry struct {
	agents map[string]Agent
}

// NewRegistry builds a Registry from a slice of validated agents.
func NewRegistry(list []Agent) (*Registry, error) {
	m := make(map[string]Agent, len(list))
	for _, a := range list {
		if err := a.Validate(); err != nil {
			return nil, fmt.Errorf("agent %q: %w", a.Slug, err)
		}
		if _, dup := m[a.Slug]; dup {
			return nil, fmt.Errorf("duplicate slug %q", a.Slug)
		}
		m[a.Slug] = a
	}
	return &Registry{agents: m}, nil
}

// LoadFromPath loads either a single JSON config file or all *.json files in a directory.
func LoadFromPath(cfgPath string) (*Registry, error) {
	info, err := os.Stat(cfgPath)
	if err != nil {
		return nil, err
	}
	var files []string
	if info.IsDir() {
		entries, err := os.ReadDir(cfgPath)
		if err != nil {
			return nil, err
		}
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), ".json") {
				files = append(files, filepath.Join(cfgPath, e.Name()))
			}
		}
		if len(files) == 0 {
			return nil, fmt.Errorf("no .json business configs found in %s", cfgPath)
		}
	} else {
		files = []string{cfgPath}
	}

	var list []Agent
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", f, err)
		}
		var a Agent
		if err := json.Unmarshal(raw, &a); err != nil {
			return nil, fmt.Errorf("parse %s: %w", f, err)
		}
		list = append(list, a)
	}
	return NewRegistry(list)
}

// Get returns an active agent by slug.
func (r *Registry) Get(slug string) (Agent, bool) {
	a, ok := r.agents[slug]
	if !ok || !a.Active {
		return Agent{}, false
	}
	return a, true
}

// ActiveSlugs returns sorted active slugs.
func (r *Registry) ActiveSlugs() []string {
	var slugs []string
	for slug, a := range r.agents {
		if a.Active {
			slugs = append(slugs, slug)
		}
	}
	sort.Strings(slugs)
	return slugs
}
