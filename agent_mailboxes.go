package prawnwire

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/url"
)

// Agent mailbox kinds, for [CreateAgentMailboxParams.Kind].
const (
	// MailboxKindKept is a mailbox that lasts until it is deleted and can send.
	MailboxKindKept = "kept"
	// MailboxKindThrowaway is a mailbox that only receives and deletes itself.
	MailboxKindThrowaway = "throwaway"
)

// Mailbox key access levels, for [MailboxKeyOptions.Access].
const (
	KeyAccessRead  = "read"
	KeyAccessDraft = "draft"
	KeyAccessAct   = "act"
)

// AgentMailboxesService manages the mailboxes your software creates for AI
// agents and test runners. Use [Client.AgentMailboxes]. Every call needs a key
// with the agent_mailboxes scope, or agent_mailboxes:all to use mailboxes that
// other keys created.
type AgentMailboxesService struct {
	// Messages reads and sends the messages of a mailbox.
	Messages *AgentMessagesService
	// Threads reads the conversations of a mailbox.
	Threads *AgentThreadsService

	t *transport
}

func newAgentMailboxesService(t *transport) *AgentMailboxesService {
	return &AgentMailboxesService{
		Messages: &AgentMessagesService{t},
		Threads:  &AgentThreadsService{t},
		t:        t,
	}
}

func mailboxPath(address string) string { return "/agent-mailboxes/" + escape(address) }

// AgentMailbox is an agent mailbox.
type AgentMailbox struct {
	Address string `json:"address"`
	Name    string `json:"name"`
	// Kind is "kept" or "throwaway".
	Kind string `json:"kind"`
	// Status is "creating", "ready", "deleting" or "failed". The API may add
	// values.
	Status string `json:"status"`
	// Paused is whether sending is switched off.
	Paused bool `json:"paused"`
	// ExpiresAt is when a throwaway mailbox is deleted. It is nil for a kept
	// mailbox.
	ExpiresAt *string `json:"expires_at"`
	CreatedAt string  `json:"created_at"`
}

// MailboxKey is a key that opens one agent mailbox in hosted MCP and the
// prawnwire command.
type MailboxKey struct {
	ID string `json:"id"`
	// Key is the pwmk_ key. The API shows it once.
	Key string `json:"key"`
	// Access is "read", "draft" or "act".
	Access    string `json:"access"`
	ExpiresAt string `json:"expires_at"`
}

// MailboxKeyOptions are the options of a mailbox key. Zero values are left out
// and the API's defaults apply.
type MailboxKeyOptions struct {
	// Access is [KeyAccessRead] (the default), [KeyAccessDraft] or
	// [KeyAccessAct].
	Access string `json:"access,omitempty"`
	// Days is how long the key lasts, 1 to 365. The API defaults to 7.
	Days *int `json:"days,omitempty"`
	// Name is 1 to 60 characters.
	Name string `json:"name,omitempty"`
}

func (o MailboxKeyOptions) wire() wire {
	m := wire{}
	setString(m, "access", o.Access)
	setPtr(m, "days", o.Days)
	setString(m, "name", o.Name)
	return m
}

// CreateAgentMailboxParams is a new agent mailbox.
type CreateAgentMailboxParams struct {
	// LocalPart is the part before the @, up to 64 characters.
	LocalPart string `json:"localPart"`
	// Domain is one of your organization's verified, hosted domains.
	Domain string `json:"domain"`
	// Name is 1 to 60 characters.
	Name string `json:"name"`
	// Kind is [MailboxKindKept] or [MailboxKindThrowaway].
	Kind string `json:"kind"`
	// ExpiresIn is, for a throwaway mailbox, the seconds until it is deleted,
	// 600 to 604800. The API defaults to 86400.
	ExpiresIn *int `json:"expiresIn,omitempty"`
	// MailboxKey, when not nil, also makes a mailbox key for the new mailbox.
	// An empty value asks for a key with the defaults.
	MailboxKey *MailboxKeyOptions `json:"mailboxKey,omitempty"`
}

// CreatedAgentMailbox is the mailbox just created.
type CreatedAgentMailbox struct {
	AgentMailbox
	// MailboxKey is the key made with the mailbox. It is nil when none was asked
	// for, and when the key could not be made (see MailboxKeyFailed).
	MailboxKey *MailboxKey `json:"mailbox_key,omitempty"`
	// MailboxKeyFailed is true when a key was asked for and the API could not
	// make it: the mailbox exists, and [AgentMailboxesService.CreateKey] can try
	// again.
	MailboxKeyFailed bool `json:"-"`
}

// UnmarshalJSON reads the mailbox and tells apart the three states of the
// mailbox_key member: absent, an object, and null.
func (m *CreatedAgentMailbox) UnmarshalJSON(data []byte) error {
	var mailbox AgentMailbox
	if err := json.Unmarshal(data, &mailbox); err != nil {
		return err
	}
	var extra struct {
		MailboxKey json.RawMessage `json:"mailbox_key"`
	}
	if err := json.Unmarshal(data, &extra); err != nil {
		return err
	}
	*m = CreatedAgentMailbox{AgentMailbox: mailbox}
	switch {
	case extra.MailboxKey == nil:
	case bytes.Equal(bytes.TrimSpace(extra.MailboxKey), []byte("null")):
		m.MailboxKeyFailed = true
	default:
		var key MailboxKey
		if err := json.Unmarshal(extra.MailboxKey, &key); err != nil {
			return err
		}
		m.MailboxKey = &key
	}
	return nil
}

// Create creates a kept or throwaway mailbox. The returned Status is "ready"
// once the mail server has the mailbox, or "creating" when that takes more than
// about 20 seconds: call [AgentMailboxesService.Get] until it is ready.
func (s *AgentMailboxesService) Create(ctx context.Context, params CreateAgentMailboxParams) (*CreatedAgentMailbox, error) {
	body := wire{"local_part": params.LocalPart, "domain": params.Domain, "name": params.Name, "kind": params.Kind}
	setPtr(body, "expires_in", params.ExpiresIn)
	if params.MailboxKey != nil {
		body["mailbox_key"] = params.MailboxKey.wire()
	}
	return callInto[CreatedAgentMailbox](ctx, s.t, request{method: http.MethodPost, path: "/agent-mailboxes", body: body})
}

// ListAgentMailboxesParams pages [AgentMailboxesService.List].
type ListAgentMailboxesParams struct {
	// Limit is 1 to 100. The API defaults to 50.
	Limit *int `json:"limit,omitempty"`
	// Cursor is the NextCursor of the previous page, unchanged.
	Cursor string `json:"cursor,omitempty"`
}

// AgentMailboxPage is a page of mailboxes.
type AgentMailboxPage struct {
	Mailboxes []AgentMailbox `json:"mailboxes"`
	// NextCursor is nil on the last page.
	NextCursor *string `json:"nextCursor"`
}

// List returns the mailboxes the key may use, newest first. params may be nil.
func (s *AgentMailboxesService) List(ctx context.Context, params *ListAgentMailboxesParams) (*AgentMailboxPage, error) {
	q := url.Values{}
	if params != nil {
		addInt(q, "limit", params.Limit)
		addString(q, "cursor", params.Cursor)
	}
	return pageOf(ctx, s.t, "/agent-mailboxes", q, func(mailboxes []AgentMailbox, next *string) *AgentMailboxPage {
		return &AgentMailboxPage{Mailboxes: mailboxes, NextCursor: next}
	})
}

// Get returns one mailbox.
func (s *AgentMailboxesService) Get(ctx context.Context, address string) (*AgentMailbox, error) {
	return callInto[AgentMailbox](ctx, s.t, request{method: http.MethodGet, path: mailboxPath(address)})
}

// UpdateAgentMailboxParams changes a mailbox. Zero values are left out.
type UpdateAgentMailboxParams struct {
	Name string `json:"name,omitempty"`
	// ExpiresIn is, for a throwaway mailbox, the seconds from now until it is
	// deleted, 600 to 604800.
	ExpiresIn *int `json:"expiresIn,omitempty"`
}

// Update renames a mailbox, or gives a throwaway mailbox a new expiry counted
// from now.
func (s *AgentMailboxesService) Update(ctx context.Context, address string, params UpdateAgentMailboxParams) (*AgentMailbox, error) {
	body := wire{}
	setString(body, "name", params.Name)
	setPtr(body, "expires_in", params.ExpiresIn)
	return callInto[AgentMailbox](ctx, s.t, request{method: http.MethodPatch, path: mailboxPath(address), body: body})
}

// Delete queues the deletion of a mailbox and its mail. Its mailbox keys stop
// working at once. It returns the mailbox with Status "deleting".
func (s *AgentMailboxesService) Delete(ctx context.Context, address string) (*AgentMailbox, error) {
	return callInto[AgentMailbox](ctx, s.t, request{method: http.MethodDelete, path: mailboxPath(address)})
}

// CreateKey makes a pwmk_ key that opens only this mailbox in hosted MCP and
// the prawnwire command. The key is shown once. options may be nil.
func (s *AgentMailboxesService) CreateKey(ctx context.Context, address string, options *MailboxKeyOptions) (*MailboxKey, error) {
	body := wire{} // the API refuses a request without a body
	if options != nil {
		body = options.wire()
	}
	return callInto[MailboxKey](ctx, s.t, request{method: http.MethodPost, path: mailboxPath(address) + "/keys", body: body})
}

// RuleLists are allow and block lists of addresses or domains. A domain covers
// its subdomains.
type RuleLists struct {
	Allow []string `json:"allow"`
	Block []string `json:"block"`
}

// AgentRules are a mailbox's inbound and outbound rules.
type AgentRules struct {
	Inbound  RuleLists `json:"inbound"`
	Outbound RuleLists `json:"outbound"`
}

// AgentPolicy is a mailbox's limits and rules.
type AgentPolicy struct {
	// CanSend is true for a kept mailbox.
	CanSend bool `json:"can_send"`
	Paused  bool `json:"paused"`
	// SendDailyCap is the messages the mailbox may send in one UTC day.
	SendDailyCap int `json:"send_daily_cap"`
	SentToday    int `json:"sent_today"`
	// ThreadReplyCap is the replies the agent may send in one thread.
	ThreadReplyCap   int        `json:"thread_reply_cap"`
	ReplyToAutomated bool       `json:"reply_to_automated"`
	Rules            AgentRules `json:"rules"`
}

// GetPolicy returns the mailbox's caps, pause switch and allow and block lists.
func (s *AgentMailboxesService) GetPolicy(ctx context.Context, address string) (*AgentPolicy, error) {
	return callInto[AgentPolicy](ctx, s.t, request{method: http.MethodGet, path: mailboxPath(address) + "/policy"})
}

// UpdateAgentPolicyParams changes a mailbox's policy. A field that is nil stays
// as it is, which is why the numbers and flags are pointers: use [Int] and
// [Bool], so that false and 0 can be sent.
type UpdateAgentPolicyParams struct {
	// SendDailyCap is 1 to 10000.
	SendDailyCap *int `json:"sendDailyCap,omitempty"`
	// ThreadReplyCap is 1 to 1000.
	ThreadReplyCap   *int  `json:"threadReplyCap,omitempty"`
	ReplyToAutomated *bool `json:"replyToAutomated,omitempty"`
	Paused           *bool `json:"paused,omitempty"`
}

// UpdatePolicy changes the caps, the loop guard setting or the pause switch.
// What is left nil stays as it is.
func (s *AgentMailboxesService) UpdatePolicy(ctx context.Context, address string, params UpdateAgentPolicyParams) (*AgentPolicy, error) {
	body := wire{}
	setPtr(body, "send_daily_cap", params.SendDailyCap)
	setPtr(body, "thread_reply_cap", params.ThreadReplyCap)
	setPtr(body, "reply_to_automated", params.ReplyToAutomated)
	setPtr(body, "paused", params.Paused)
	return callInto[AgentPolicy](ctx, s.t, request{method: http.MethodPatch, path: mailboxPath(address) + "/policy", body: body})
}

// RuleListsUpdate replaces the lists that are not nil, at most 200 entries
// each. A nil list is kept as it is; an empty non-nil list clears it.
type RuleListsUpdate struct {
	Allow []string `json:"allow,omitempty"`
	Block []string `json:"block,omitempty"`
}

func (u *RuleListsUpdate) wire() wire {
	m := wire{}
	setSlice(m, "allow", u.Allow)
	setSlice(m, "block", u.Block)
	return m
}

// ReplaceRulesParams are the rules to replace. A direction that is nil is kept.
type ReplaceRulesParams struct {
	Inbound  *RuleListsUpdate `json:"inbound,omitempty"`
	Outbound *RuleListsUpdate `json:"outbound,omitempty"`
}

// ReplaceRules replaces the allow and block lists that are set in params and
// returns the policy. A list left nil is kept; an empty list clears it.
func (s *AgentMailboxesService) ReplaceRules(ctx context.Context, address string, params ReplaceRulesParams) (*AgentPolicy, error) {
	body := wire{}
	if params.Inbound != nil {
		body["inbound"] = params.Inbound.wire()
	}
	if params.Outbound != nil {
		body["outbound"] = params.Outbound.wire()
	}
	return callInto[AgentPolicy](ctx, s.t, request{method: http.MethodPut, path: mailboxPath(address) + "/rules", body: body})
}

// pageOf reads the API's {"data": [...], "next_cursor": ...} page bodies.
func pageOf[T, P any](ctx context.Context, t *transport, path string, query url.Values, build func([]T, *string) *P) (*P, error) {
	var out struct {
		Data       []T     `json:"data"`
		NextCursor *string `json:"next_cursor"`
	}
	if err := t.call(ctx, request{method: http.MethodGet, path: path, query: query}, &out); err != nil {
		return nil, err
	}
	return build(out.Data, out.NextCursor), nil
}
