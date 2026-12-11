package prawnwire

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
)

// Me is the organization and API key a client is authenticated as.
type Me struct {
	Org MeOrg `json:"org"`
	Key MeKey `json:"key"`
}

// MeOrg is the organization of an API key.
type MeOrg struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

// MeKey describes an API key.
type MeKey struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Prefix string `json:"prefix"`
	// Scopes lists what the key may do, for example "email:send".
	Scopes []string `json:"scopes"`
	// Test is true for a pw_test_ key.
	Test bool `json:"test"`
	// AllowedIPs lists the addresses and ranges the key may be used from.
	// Empty means any.
	AllowedIPs []string `json:"allowed_ips"`
	// AllowedDomains lists the domains the key may send from. Empty means any
	// verified domain.
	AllowedDomains []string `json:"allowed_domains"`
}

// DomainsService lists the organization's mail domains. Use [Client.Domains].
type DomainsService struct{ t *transport }

// Domain is a mail domain of the organization.
type Domain struct {
	Domain string `json:"domain"`
	// Status is "pending" or "verified". The API may add values.
	Status string `json:"status"`
	// VerifiedAt is nil until the domain is verified.
	VerifiedAt *string `json:"verified_at"`
	CreatedAt  string  `json:"created_at"`
}

// List returns the organization's domains. It needs the domains:read scope.
func (s *DomainsService) List(ctx context.Context) ([]Domain, error) {
	return listData[Domain](ctx, s.t, "/domains", nil)
}

// MembersService lists the organization's members. Use [Client.Members].
type MembersService struct{ t *transport }

// Member is a member of the organization.
type Member struct {
	Email string `json:"email"`
	Name  string `json:"name"`
	// Role is "admin" or "member". The API may add values.
	Role     string `json:"role"`
	JoinedAt string `json:"joined_at"`
}

// List returns the organization's members. It needs the members:read scope.
func (s *MembersService) List(ctx context.Context) ([]Member, error) {
	return listData[Member](ctx, s.t, "/members", nil)
}

// PlansService lists the plans a customer can choose. Use [Client.Plans].
type PlansService struct{ t *transport }

// Money is a price.
type Money struct {
	// Amount is decimal text with two places, for example "49.00".
	Amount      string `json:"amount"`
	AmountMinor int    `json:"amount_minor"`
	Currency    string `json:"currency"`
}

// Prices are a plan's monthly and yearly prices. A price is nil where the plan
// has no list price.
type Prices struct {
	Month *Money `json:"month"`
	Year  *Money `json:"year"`
}

// PlanLimits are a plan's limits. A limit is nil where the plan has no fixed
// figure, for example on Enterprise.
type PlanLimits struct {
	Mailboxes               *int `json:"mailboxes"`
	ThrowawayMailboxes      *int `json:"throwaway_mailboxes"`
	Domains                 *int `json:"domains"`
	StorageMB               *int `json:"storage_mb"`
	Aliases                 *int `json:"aliases"`
	APIEmailsPerMonth       *int `json:"api_emails_per_month"`
	NewsletterContacts      *int `json:"newsletter_contacts"`
	NewsletterSendsPerMonth *int `json:"newsletter_sends_per_month"`
}

// Plan is a plan a customer can choose.
type Plan struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	IsDefault   bool    `json:"is_default"`
	// ContactSales is true when there is no list price.
	ContactSales     bool       `json:"contact_sales"`
	Prices           Prices     `json:"prices"`
	AnnualMonthsFree *int       `json:"annual_months_free"`
	Limits           PlanLimits `json:"limits"`
}

// NewsletterTier is a paid Newsletters tier.
type NewsletterTier struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	Contacts         int    `json:"contacts"`
	SendsPerMonth    int    `json:"sends_per_month"`
	Prices           Prices `json:"prices"`
	AnnualMonthsFree *int   `json:"annual_months_free"`
}

// NewsletterLargerVolumes says where Newsletters tiers end and a sales
// conversation starts.
type NewsletterLargerVolumes struct {
	ContactSales  bool `json:"contact_sales"`
	AboveContacts int  `json:"above_contacts"`
}

// PlanList is the answer of [PlansService.List].
type PlanList struct {
	Plans                   []Plan                  `json:"plans"`
	NewsletterTiers         []NewsletterTier        `json:"newsletterTiers"`
	NewsletterLargerVolumes NewsletterLargerVolumes `json:"newsletterLargerVolumes"`
}

// UnmarshalJSON reads the API's {"data", "newsletter_tiers",
// "newsletter_larger_volumes"} body.
func (l *PlanList) UnmarshalJSON(data []byte) error {
	var raw struct {
		Data                    []Plan                  `json:"data"`
		NewsletterTiers         []NewsletterTier        `json:"newsletter_tiers"`
		NewsletterLargerVolumes NewsletterLargerVolumes `json:"newsletter_larger_volumes"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	*l = PlanList{Plans: raw.Data, NewsletterTiers: raw.NewsletterTiers, NewsletterLargerVolumes: raw.NewsletterLargerVolumes}
	return nil
}

// List returns the selectable plans and the paid Newsletters tiers. The route
// is public: it needs no scope and is not rate limited.
func (s *PlansService) List(ctx context.Context) (*PlanList, error) {
	return callInto[PlanList](ctx, s.t, request{method: http.MethodGet, path: "/plans"})
}

// listData reads the API's {"data": [...]} list bodies.
func listData[T any](ctx context.Context, t *transport, path string, query url.Values) ([]T, error) {
	var out struct {
		Data []T `json:"data"`
	}
	if err := t.call(ctx, request{method: http.MethodGet, path: path, query: query}, &out); err != nil {
		return nil, err
	}
	return out.Data, nil
}
