package prawnwire

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
)

// EmailsService sends messages and reads message activity. Use
// [Client.Emails].
type EmailsService struct{ t *transport }

// Header is one custom message header. Headers keep the order they are given in.
type Header struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// Attachment is a file attached to a message.
type Attachment struct {
	// Filename is shown to the recipient. The API refuses executable and
	// script types.
	Filename string `json:"filename"`
	// Content is the raw file bytes; the client base64 encodes them.
	Content []byte `json:"content,omitempty"`
	// ContentBase64 is the content already base64 encoded. It is sent
	// unchanged, and used instead of Content when both are set.
	ContentBase64 string `json:"contentBase64,omitempty"`
	// ContentType is the MIME type. The API defaults to
	// application/octet-stream.
	ContentType string `json:"contentType,omitempty"`
	// ContentID makes the attachment inline: reference it from the HTML as
	// cid:<ContentID>.
	ContentID string `json:"contentId,omitempty"`
}

func (a Attachment) wire() wire {
	content := a.ContentBase64
	if content == "" {
		content = base64.StdEncoding.EncodeToString(a.Content)
	}
	m := wire{"Name": a.Filename, "Content": content}
	setString(m, "ContentType", a.ContentType)
	setString(m, "ContentID", a.ContentID)
	return m
}

// SendEmailParams is one message to send. A message needs From, at least one
// To, and Text, HTML or both. Empty strings and nil slices are left out of the
// request.
type SendEmailParams struct {
	// From is a sender on one of your verified domains, for example
	// "Ada <ada@example.com>".
	From string `json:"from"`
	// To lists the recipients. At most 50 recipients across To, Cc and Bcc.
	// Several addresses are joined with ", " on the wire, so quote a display
	// name that contains a comma.
	To      []string `json:"to"`
	Cc      []string `json:"cc,omitempty"`
	Bcc     []string `json:"bcc,omitempty"`
	ReplyTo []string `json:"replyTo,omitempty"`
	Subject string   `json:"subject,omitempty"`
	HTML    string   `json:"html,omitempty"`
	Text    string   `json:"text,omitempty"`
	// Headers are custom headers, sent in the order given.
	Headers []Header `json:"headers,omitempty"`
	// Tag is a free-form tag of up to 1000 characters, filterable in activity.
	Tag string `json:"tag,omitempty"`
	// Metadata has up to 10 fields, with keys up to 20 characters and values
	// up to 80. Its keys are sent as they are.
	Metadata    map[string]string `json:"metadata,omitempty"`
	Attachments []Attachment      `json:"attachments,omitempty"`
	// TrackOpens is accepted and ignored by the API until open tracking ships.
	// Nil leaves it out; use [Bool] to send false.
	TrackOpens *bool `json:"trackOpens,omitempty"`
	// MessageStream is "outbound" (the default) or "broadcast" for newsletter
	// mail, which needs Newsletters turned on.
	MessageStream string `json:"messageStream,omitempty"`
}

// addEnvelope writes what every message has: the sender, the recipients joined with ", ", the headers in order and the attachments.
func addEnvelope(m wire, from string, to, cc, bcc, replyTo []string, headers []Header, attachments []Attachment) {
	m["From"] = from
	m["To"] = strings.Join(to, ", ")
	if len(cc) > 0 {
		m["Cc"] = strings.Join(cc, ", ")
	}
	if len(bcc) > 0 {
		m["Bcc"] = strings.Join(bcc, ", ")
	}
	if len(replyTo) > 0 {
		m["ReplyTo"] = strings.Join(replyTo, ", ")
	}
	if len(headers) > 0 {
		list := make([]wire, len(headers))
		for i, h := range headers {
			list[i] = wire{"Name": h.Name, "Value": h.Value}
		}
		m["Headers"] = list
	}
	if len(attachments) > 0 {
		list := make([]wire, len(attachments))
		for i, a := range attachments {
			list[i] = a.wire()
		}
		m["Attachments"] = list
	}
}

func (p SendEmailParams) wire() wire {
	m := wire{}
	addEnvelope(m, p.From, p.To, p.Cc, p.Bcc, p.ReplyTo, p.Headers, p.Attachments)
	setString(m, "Subject", p.Subject)
	setString(m, "HtmlBody", p.HTML)
	setString(m, "TextBody", p.Text)
	setString(m, "Tag", p.Tag)
	if p.Metadata != nil {
		m["Metadata"] = p.Metadata
	}
	setPtr(m, "TrackOpens", p.TrackOpens)
	setString(m, "MessageStream", p.MessageStream)
	return m
}

// RecipientResult is the outcome for one recipient of a broadcast.
type RecipientResult struct {
	To string `json:"To"`
	// ErrorCode is 0 for an accepted recipient, 405 for a spent limit and 406
	// for a recipient who is inactive after an unsubscribe, bounce or complaint.
	ErrorCode   int    `json:"ErrorCode"`
	Message     string `json:"Message"`
	MessageID   string `json:"MessageID,omitempty"`
	SubmittedAt string `json:"SubmittedAt,omitempty"`
}

// SendResult is the answer to a message the API accepted.
type SendResult struct {
	// To is the To string as submitted.
	To string `json:"To,omitempty"`
	// SubmittedAt is an ISO 8601 timestamp.
	SubmittedAt string `json:"SubmittedAt,omitempty"`
	// MessageID identifies the message; use it with [EmailsService.Get].
	MessageID string `json:"MessageID,omitempty"`
	// ErrorCode is 0 for an accepted message.
	ErrorCode int    `json:"ErrorCode"`
	Message   string `json:"Message"`
	// MessageStream is "broadcast" for a newsletter message, and empty
	// otherwise.
	MessageStream string `json:"MessageStream,omitempty"`
	// RecipientResults has one entry per recipient of a broadcast.
	RecipientResults []RecipientResult `json:"RecipientResults,omitempty"`
}

// BatchResult is the answer for one message of a batch, in the order sent.
type BatchResult struct {
	// OK is true when the message was accepted (ErrorCode 0). For a refused
	// message only ErrorCode and Message are set.
	OK bool `json:"ok"`
	SendResult
}

// Send sends one message. It returns when the API has accepted it for delivery.
//
// A refused message is an [*Error] with Status 422 and the refusal code in
// Code: for example "300" for an invalid field, "400" for a From domain that is
// not verified, "405" for a spent allowance and "406" when every recipient is
// suppressed. Send is never retried, because a send has no idempotency key.
func (s *EmailsService) Send(ctx context.Context, params SendEmailParams) (*SendResult, error) {
	return callInto[SendResult](ctx, s.t, request{method: http.MethodPost, path: "/email", body: params.wire()})
}

// SendBatch sends up to 500 messages in one request and returns one result per
// message, in order. A message the API refuses is not an error: check OK. An
// error means the whole request failed.
func (s *EmailsService) SendBatch(ctx context.Context, messages []SendEmailParams) ([]BatchResult, error) {
	body := make([]wire, len(messages))
	for i, m := range messages {
		body[i] = m.wire()
	}
	var results []SendResult
	if err := s.t.call(ctx, request{method: http.MethodPost, path: "/email/batch", body: body}, &results); err != nil {
		return nil, err
	}
	out := make([]BatchResult, len(results))
	for i, r := range results {
		out[i] = BatchResult{OK: r.ErrorCode == 0, SendResult: r}
	}
	return out, nil
}

// SendWithTemplateParams is one message to send with a template: the fields of
// [SendEmailParams] without a subject or a body, plus the template and the
// values it writes.
type SendWithTemplateParams struct {
	// From is a sender on one of your verified domains.
	From string `json:"from"`
	// To lists the recipients, joined with ", " on the wire.
	To      []string `json:"to"`
	Cc      []string `json:"cc,omitempty"`
	Bcc     []string `json:"bcc,omitempty"`
	ReplyTo []string `json:"replyTo,omitempty"`
	// TemplateID is the template's number. Set it or TemplateAlias. Nil
	// leaves it out; use [Int].
	TemplateID *int `json:"templateId,omitempty"`
	// TemplateAlias is the template's alias.
	TemplateAlias string `json:"templateAlias,omitempty"`
	// TemplateModel holds the values the template writes. Its keys are yours
	// and are sent as they are. A value written outside any section is
	// required: a model without it is refused with code "1120".
	TemplateModel map[string]any `json:"templateModel"`
	// Headers are custom headers, sent in the order given.
	Headers     []Header          `json:"headers,omitempty"`
	Tag         string            `json:"tag,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
	Attachments []Attachment      `json:"attachments,omitempty"`
	// MessageStream is "outbound", the only stream templates send on.
	MessageStream string `json:"messageStream,omitempty"`
	// InlineCSS is accepted and ignored by the API.
	InlineCSS *bool `json:"inlineCss,omitempty"`
	// AddToContacts adds the recipient to your contacts.
	AddToContacts *bool `json:"addToContacts,omitempty"`
}

func (p SendWithTemplateParams) wire() wire {
	m := wire{"TemplateModel": p.TemplateModel}
	addEnvelope(m, p.From, p.To, p.Cc, p.Bcc, p.ReplyTo, p.Headers, p.Attachments)
	setPtr(m, "TemplateId", p.TemplateID)
	setString(m, "TemplateAlias", p.TemplateAlias)
	setString(m, "Tag", p.Tag)
	if p.Metadata != nil {
		m["Metadata"] = p.Metadata
	}
	setString(m, "MessageStream", p.MessageStream)
	setPtr(m, "InlineCss", p.InlineCSS)
	setPtr(m, "AddToContacts", p.AddToContacts)
	return m
}

// SendWithTemplate sends one message with a template. It needs the email:send
// scope. A model that lacks a value the template needs is an [*Error] with
// code "1120"; a list of more than 100 items is "1121". Like [EmailsService.Send]
// it is never retried.
func (s *EmailsService) SendWithTemplate(ctx context.Context, params SendWithTemplateParams) (*SendResult, error) {
	return callInto[SendResult](ctx, s.t, request{method: http.MethodPost, path: "/email/withTemplate", body: params.wire()})
}

// SendBatchWithTemplates sends up to 500 template messages in one request and
// returns one result per message, in order, like [EmailsService.SendBatch].
func (s *EmailsService) SendBatchWithTemplates(ctx context.Context, messages []SendWithTemplateParams) ([]BatchResult, error) {
	list := make([]wire, len(messages))
	for i, m := range messages {
		list[i] = m.wire()
	}
	var results []SendResult
	if err := s.t.call(ctx, request{method: http.MethodPost, path: "/email/batchWithTemplates", body: wire{"Messages": list}}, &results); err != nil {
		return nil, err
	}
	out := make([]BatchResult, len(results))
	for i, r := range results {
		out[i] = BatchResult{OK: r.ErrorCode == 0, SendResult: r}
	}
	return out, nil
}

// ListEmailsParams filters [EmailsService.List]. Filters combine with AND.
type ListEmailsParams struct {
	// Count is the page size, 1 to 500. The API defaults to 50.
	Count *int `json:"count,omitempty"`
	// Offset is the number of messages to skip, 0 to 10000.
	Offset *int `json:"offset,omitempty"`
	// Status is "queued", "sent" ("processed" is an alias) or "failed".
	Status    string `json:"status,omitempty"`
	Recipient string `json:"recipient,omitempty"`
	FromEmail string `json:"fromEmail,omitempty"`
	Tag       string `json:"tag,omitempty"`
	// Subject is a case insensitive substring.
	Subject string `json:"subject,omitempty"`
	// FromDate and ToDate bound the submission time: a day ("2026-10-01") or a
	// timestamp. Use [FormatTime] to write a time.Time.
	FromDate string `json:"fromDate,omitempty"`
	ToDate   string `json:"toDate,omitempty"`
	// MessageStream is "outbound" (the default) or "broadcast".
	MessageStream string `json:"messageStream,omitempty"`
}

// EmailAddress is a recipient as message activity lists it.
type EmailAddress struct {
	Email string  `json:"Email"`
	Name  *string `json:"Name"`
}

// EmailSummary is a message in activity. Status is "Queued", "Sent" or
// "Failed"; the API may add values, so it is a plain string.
type EmailSummary struct {
	Tag           string            `json:"Tag"`
	MessageID     string            `json:"MessageID"`
	MessageStream string            `json:"MessageStream"`
	To            []EmailAddress    `json:"To"`
	Cc            []EmailAddress    `json:"Cc"`
	Bcc           []EmailAddress    `json:"Bcc"`
	Recipients    []string          `json:"Recipients"`
	ReceivedAt    string            `json:"ReceivedAt"`
	From          string            `json:"From"`
	Subject       string            `json:"Subject"`
	Status        string            `json:"Status"`
	Attachments   []string          `json:"Attachments"`
	TrackOpens    bool              `json:"TrackOpens"`
	TrackLinks    string            `json:"TrackLinks"`
	Metadata      map[string]string `json:"Metadata"`
	Sandboxed     bool              `json:"Sandboxed"`
}

// EmailEvent is one delivery event of a message. Type is "Queued", "Sent",
// "Delivered", "Deferred", "Bounced", "Suppressed" or "Failed", and on
// broadcasts also "SpamComplaint" and "SubscriptionChange".
type EmailEvent struct {
	// Recipient is empty for a message-wide event.
	Recipient  string `json:"Recipient"`
	Type       string `json:"Type"`
	ReceivedAt string `json:"ReceivedAt"`
	// Details is the event's summary, or nil when it has none.
	Details *string `json:"Details"`
}

// UnmarshalJSON reads the API's {"Summary": "..."} details object into Details.
func (e *EmailEvent) UnmarshalJSON(data []byte) error {
	var raw struct {
		Recipient  string `json:"Recipient"`
		Type       string `json:"Type"`
		ReceivedAt string `json:"ReceivedAt"`
		Details    struct {
			Summary *string `json:"Summary"`
		} `json:"Details"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	*e = EmailEvent{Recipient: raw.Recipient, Type: raw.Type, ReceivedAt: raw.ReceivedAt, Details: raw.Details.Summary}
	return nil
}

// EmailDetails is a message with its bodies and delivery events.
type EmailDetails struct {
	EmailSummary
	// TextBody and HTMLBody are empty when the message has none.
	TextBody string       `json:"TextBody"`
	HTMLBody string       `json:"HtmlBody"`
	Events   []EmailEvent `json:"MessageEvents"`
}

// EmailList is a page of message activity.
type EmailList struct {
	// TotalCount counts every match, not just this page.
	TotalCount int            `json:"TotalCount"`
	Messages   []EmailSummary `json:"Messages"`
}

// List returns sent and queued messages, newest first. It needs the email:read
// scope. params may be nil.
func (s *EmailsService) List(ctx context.Context, params *ListEmailsParams) (*EmailList, error) {
	q := url.Values{}
	if params != nil {
		addInt(q, "count", params.Count)
		addInt(q, "offset", params.Offset)
		addString(q, "status", params.Status)
		addString(q, "recipient", params.Recipient)
		addString(q, "fromemail", params.FromEmail)
		addString(q, "tag", params.Tag)
		addString(q, "subject", params.Subject)
		addString(q, "fromdate", params.FromDate)
		addString(q, "todate", params.ToDate)
		addString(q, "messagestream", params.MessageStream)
	}
	return callInto[EmailList](ctx, s.t, request{method: http.MethodGet, path: "/messages/outbound", query: q})
}

// Get returns one message with its bodies and delivery events. It needs the
// email:read scope. A message that does not exist, or that a test key sent, is
// an [*Error] with code "701".
func (s *EmailsService) Get(ctx context.Context, id string) (*EmailDetails, error) {
	return callInto[EmailDetails](ctx, s.t, request{method: http.MethodGet, path: "/messages/outbound/" + escape(id) + "/details"})
}
