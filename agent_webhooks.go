package prawnwire

import (
	"context"
	"net/http"
	"net/url"
)

// Agent webhook events, for [CreateAgentWebhookParams.Events].
const (
	EventMessageReceived  = "agent.message.received"
	EventMessageDelivered = "agent.message.delivered"
	EventMessageBounced   = "agent.message.bounced"
	EventMessageComplaint = "agent.message.complaint"
)

// AgentWebhooksService manages webhook endpoints that hear about agent mailbox
// events. Use [Client.AgentWebhooks]. Every call needs the agent_mailboxes
// scope. Check deliveries with [VerifyWebhookSignature].
type AgentWebhooksService struct{ t *transport }

func webhookPath(id string) string { return "/agent-webhooks/" + escape(id) }

// AgentWebhook is a webhook endpoint for agent mailbox events.
type AgentWebhook struct {
	ID          string   `json:"id"`
	URL         string   `json:"url"`
	Description *string  `json:"description"`
	Events      []string `json:"events"`
	// Mailboxes is "own", which hears only the mailboxes the endpoint's key
	// created, or "all".
	Mailboxes      string  `json:"mailboxes"`
	Enabled        bool    `json:"enabled"`
	DisabledReason *string `json:"disabled_reason"`
	// SecretHint is the last four characters of the signing secret.
	SecretHint string `json:"secret_hint"`
	CreatedAt  string `json:"created_at"`
}

// CreatedAgentWebhook is the endpoint just created, with its signing secret.
type CreatedAgentWebhook struct {
	AgentWebhook
	// Secret signs the endpoint's deliveries. It starts with whsec_ and is in
	// this answer only.
	Secret string `json:"secret"`
}

// CreateAgentWebhookParams is a new webhook endpoint.
type CreateAgentWebhookParams struct {
	// URL is a public https address.
	URL string `json:"url"`
	// Events lists the events to hear, such as [EventMessageReceived].
	Events []string `json:"events"`
	// Description is up to 200 characters. Empty leaves it out.
	Description string `json:"description,omitempty"`
}

// Create adds an endpoint. The Secret that signs its deliveries is in this
// answer only.
func (s *AgentWebhooksService) Create(ctx context.Context, params CreateAgentWebhookParams) (*CreatedAgentWebhook, error) {
	body := wire{"url": params.URL, "events": params.Events}
	setString(body, "description", params.Description)
	return callInto[CreatedAgentWebhook](ctx, s.t, request{method: http.MethodPost, path: "/agent-webhooks", body: body})
}

// List returns the endpoints this key may see.
func (s *AgentWebhooksService) List(ctx context.Context) ([]AgentWebhook, error) {
	return listData[AgentWebhook](ctx, s.t, "/agent-webhooks", nil)
}

// Get returns one endpoint.
func (s *AgentWebhooksService) Get(ctx context.Context, id string) (*AgentWebhook, error) {
	return callInto[AgentWebhook](ctx, s.t, request{method: http.MethodGet, path: webhookPath(id)})
}

// Delete deletes an endpoint with its delivery log.
func (s *AgentWebhooksService) Delete(ctx context.Context, id string) error {
	return s.t.call(ctx, request{method: http.MethodDelete, path: webhookPath(id)}, nil)
}

// WebhookDelivery is one attempt series to deliver an event to an endpoint.
type WebhookDelivery struct {
	ID string `json:"id"`
	// Event is the event type, or "webhook.test" for a test delivery.
	Event string `json:"event"`
	// Status is "pending", "delivered" or "failed". The API may add values.
	Status   string `json:"status"`
	Attempts int    `json:"attempts"`
	// LastStatus is the HTTP status your server answered with last.
	LastStatus    *int    `json:"last_status"`
	LastError     *string `json:"last_error"`
	LastAttemptAt *string `json:"last_attempt_at"`
	NextAttemptAt *string `json:"next_attempt_at"`
	DeliveredAt   *string `json:"delivered_at"`
	CreatedAt     string  `json:"created_at"`
}

// ListDeliveriesParams pages [AgentWebhooksService.Deliveries].
type ListDeliveriesParams struct {
	// Limit is 1 to 100. The API defaults to 25.
	Limit *int `json:"limit,omitempty"`
	// Offset is 0 to 10000.
	Offset *int `json:"offset,omitempty"`
}

// WebhookDeliveryPage is a page of an endpoint's delivery log.
type WebhookDeliveryPage struct {
	Deliveries []WebhookDelivery `json:"deliveries"`
	Total      int               `json:"total"`
}

// Deliveries returns an endpoint's delivery log, newest first. params may be
// nil.
func (s *AgentWebhooksService) Deliveries(ctx context.Context, id string, params *ListDeliveriesParams) (*WebhookDeliveryPage, error) {
	q := url.Values{}
	if params != nil {
		addInt(q, "limit", params.Limit)
		addInt(q, "offset", params.Offset)
	}
	var out struct {
		Data  []WebhookDelivery `json:"data"`
		Total int               `json:"total"`
	}
	if err := s.t.call(ctx, request{method: http.MethodGet, path: webhookPath(id) + "/deliveries", query: q}, &out); err != nil {
		return nil, err
	}
	return &WebhookDeliveryPage{Deliveries: out.Data, Total: out.Total}, nil
}

// Test queues a webhook.test delivery to the endpoint.
func (s *AgentWebhooksService) Test(ctx context.Context, id string) (*WebhookDelivery, error) {
	return callInto[WebhookDelivery](ctx, s.t, request{method: http.MethodPost, path: webhookPath(id) + "/test"})
}

// Resend queues a delivery of the same event again.
func (s *AgentWebhooksService) Resend(ctx context.Context, id, deliveryID string) (*WebhookDelivery, error) {
	return callInto[WebhookDelivery](ctx, s.t, request{method: http.MethodPost, path: webhookPath(id) + "/deliveries/" + escape(deliveryID) + "/resend"})
}
