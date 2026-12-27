package prawnwire

import (
	"context"
	"net/http"
	"os"
	"strings"
	"time"
)

const (
	// Version is the version of this SDK. It is sent in the User-Agent header
	// as prawnwire-go/<Version>.
	Version = "0.2.0"

	// DefaultBaseURL is the production API, including the /v1 prefix.
	DefaultBaseURL = "https://api.prawnwire.com/v1"

	// DefaultTimeout is how long one request may take, response body included.
	DefaultTimeout = 30 * time.Second

	// EnvAPIKey is the environment variable [New] reads when it is given an
	// empty API key.
	EnvAPIKey = "PRAWNWIRE_API_KEY"
)

// Client talks to the Prawnwire API. It is safe for concurrent use and holds
// no per-request state. Create one with [New].
type Client struct {
	// Emails sends messages and reads message activity.
	Emails *EmailsService
	// Suppressions manages the addresses the organization will not send to.
	Suppressions *SuppressionsService
	// Domains lists the organization's mail domains.
	Domains *DomainsService
	// Members lists the organization's members.
	Members *MembersService
	// Plans lists the plans a customer can choose. It needs no API key.
	Plans *PlansService
	// Contacts manages Newsletters contacts.
	Contacts *ContactsService
	// Lists lists the organization's contact lists.
	Lists *ListsService
	// Fields lists the organization's contact fields.
	Fields *FieldsService
	// Tags lists the contact tags in use.
	Tags *TagsService
	// Hooks manages Newsletters webhook endpoints.
	Hooks *HooksService
	// AgentMailboxes manages agent mailboxes, and holds their messages and
	// threads.
	AgentMailboxes *AgentMailboxesService
	// AgentWebhooks manages webhook endpoints for agent mailbox events.
	AgentWebhooks *AgentWebhooksService
	// Templates manages your own templates, for sending with [EmailsService.SendWithTemplate]. It needs the templates scope.
	Templates *TemplatesService
	// Events records events about your contacts, which start flows and show in their history.
	Events *EventsService
	// Segments manages the saved segments of a list.
	Segments *SegmentsService
	// Forms manages signup forms.
	Forms *FormsService
	// Goals manages the goals a campaign is measured against.
	Goals *GoalsService
	// Folders manages the folders for campaigns, flows and components.
	Folders *FoldersService
	// Campaigns manages newsletter campaigns.
	Campaigns *CampaignsService
	// Flows manages automated flows.
	Flows *FlowsService
	// Newsletters renders, checks and tests an email before it goes out.
	Newsletters *NewslettersService
	// Themes manages email themes.
	Themes *ThemesService
	// Components manages reusable blocks for emails.
	Components *ComponentsService
	// Footers manages email footers.
	Footers *FootersService
	// Assets manages images for emails.
	Assets *AssetsService
	// SendingAddresses lists the addresses a list can send from.
	SendingAddresses *SendingAddressesService

	t *transport
}

type config struct {
	baseURL    string
	timeout    time.Duration
	httpClient *http.Client
}

// Option configures a [Client].
type Option func(*config)

// WithBaseURL sets the API base URL, including the /v1 prefix. A trailing slash
// is removed. The default is [DefaultBaseURL]; the development server is
// https://api.prawnwire.dev/v1.
func WithBaseURL(baseURL string) Option {
	return func(c *config) { c.baseURL = baseURL }
}

// WithTimeout sets how long one request may take, response body included. When
// it elapses the request is aborted and the error has code [CodeTimeout]. Zero
// or less turns the timeout off, leaving only the caller's context. The default
// is [DefaultTimeout].
func WithTimeout(d time.Duration) Option {
	return func(c *config) { c.timeout = d }
}

// WithHTTPClient makes the client send its requests with h. Use it for a proxy,
// custom TLS settings or a test transport. The client's own Timeout, if set,
// applies besides [WithTimeout].
func WithHTTPClient(h *http.Client) Option {
	return func(c *config) { c.httpClient = h }
}

// New creates a client. apiKey is a pw_live_... or pw_test_... key; when it is
// empty the PRAWNWIRE_API_KEY environment variable is used. The key is
// trimmed. When both are empty New returns an [*Error] with code
// [CodeMissingAPIKey] and no request is made.
func New(apiKey string, opts ...Option) (*Client, error) {
	cfg := config{baseURL: DefaultBaseURL, timeout: DefaultTimeout}
	for _, opt := range opts {
		opt(&cfg)
	}
	if apiKey == "" {
		apiKey = os.Getenv(EnvAPIKey)
	}
	apiKey = strings.TrimSpace(apiKey)
	if apiKey == "" {
		return nil, &Error{
			Code:    CodeMissingAPIKey,
			Message: "No API key. Pass one to prawnwire.New(apiKey) or set the " + EnvAPIKey + " environment variable.",
		}
	}
	httpClient := cfg.httpClient
	if httpClient == nil {
		httpClient = &http.Client{}
	}
	t := &transport{
		apiKey:     apiKey,
		baseURL:    strings.TrimRight(cfg.baseURL, "/"),
		timeout:    cfg.timeout,
		httpClient: httpClient,
	}
	return &Client{
		Emails:           &EmailsService{t},
		Suppressions:     &SuppressionsService{t},
		Domains:          &DomainsService{t},
		Members:          &MembersService{t},
		Plans:            &PlansService{t},
		Contacts:         &ContactsService{t},
		Lists:            &ListsService{t},
		Fields:           &FieldsService{t},
		Tags:             &TagsService{t},
		Hooks:            &HooksService{t},
		AgentMailboxes:   newAgentMailboxesService(t),
		AgentWebhooks:    &AgentWebhooksService{t},
		Templates:        &TemplatesService{t},
		Events:           &EventsService{t},
		Segments:         &SegmentsService{t},
		Forms:            &FormsService{t},
		Goals:            &GoalsService{t},
		Folders:          &FoldersService{t},
		Campaigns:        &CampaignsService{t},
		Flows:            &FlowsService{t},
		Newsletters:      &NewslettersService{t},
		Themes:           &ThemesService{t},
		Components:       &ComponentsService{t},
		Footers:          &FootersService{t},
		Assets:           &AssetsService{t},
		SendingAddresses: &SendingAddressesService{t},
		t:                t,
	}, nil
}

// String describes the client without the API key.
func (c *Client) String() string {
	return "prawnwire.Client{baseURL: " + c.t.baseURL + "}"
}

// Me returns the organization and API key the client is authenticated as. It
// needs no scope.
func (c *Client) Me(ctx context.Context) (*Me, error) {
	return callInto[Me](ctx, c.t, request{method: http.MethodGet, path: "/me"})
}
