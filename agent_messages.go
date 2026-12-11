package prawnwire

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/url"
)

// Agent mailbox folders, for [AgentMessagesService.Move].
const (
	FolderInbox   = "inbox"
	FolderArchive = "archive"
	FolderTrash   = "trash"
	FolderJunk    = "junk"
)

// AgentMessagesService reads and sends the messages of an agent mailbox. Use
// [AgentMailboxesService.Messages].
type AgentMessagesService struct{ t *transport }

// AgentAddress is an address as an agent mailbox message lists it.
type AgentAddress struct {
	Name    *string `json:"name"`
	Address string  `json:"address"`
}

// AgentMessageSummary is a message in an agent mailbox.
type AgentMessageSummary struct {
	// ID is opaque. Moving the message gives it a new one.
	ID       string  `json:"id"`
	ThreadID *string `json:"thread_id"`
	// Folder is "inbox", "junk", "sent", "archive" or "trash".
	Folder  string         `json:"folder"`
	From    []AgentAddress `json:"from"`
	To      []AgentAddress `json:"to"`
	Subject string         `json:"subject"`
	// Date is the message's own Date header.
	Date string `json:"date"`
	// ReceivedAt is when it arrived in the mailbox.
	ReceivedAt string   `json:"received_at"`
	Snippet    string   `json:"snippet"`
	Labels     []string `json:"labels"`
}

// AgentMessageLink is a web link found in a message.
type AgentMessageLink struct {
	URL  string `json:"url"`
	Text string `json:"text"`
}

// AgentAttachment describes an attachment of a message.
type AgentAttachment struct {
	ID          string `json:"id"`
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	// Size is in bytes.
	Size int `json:"size"`
}

// AgentMessage is one message in full.
type AgentMessage struct {
	AgentMessageSummary
	CC   []AgentAddress `json:"cc"`
	Text string         `json:"text"`
	// HTML is nil when the message has no HTML part.
	HTML *string `json:"html"`
	// Links is every web link in the message, each once.
	Links       []AgentMessageLink `json:"links"`
	Attachments []AgentAttachment  `json:"attachments"`
}

// AgentMessagePage is a page of messages.
type AgentMessagePage struct {
	Messages []AgentMessageSummary `json:"messages"`
	// NextCursor is nil on the last page.
	NextCursor *string `json:"nextCursor"`
}

// ListAgentMessagesParams filters [AgentMessagesService.List].
type ListAgentMessagesParams struct {
	// Since keeps mail that arrived at or after this time. Use [FormatTime] to
	// write a time.Time.
	Since   string `json:"since,omitempty"`
	To      string `json:"to,omitempty"`
	From    string `json:"from,omitempty"`
	Subject string `json:"subject,omitempty"`
	// Limit is 1 to 100. The API defaults to 20.
	Limit  *int   `json:"limit,omitempty"`
	Cursor string `json:"cursor,omitempty"`
}

// List returns what arrived in the Inbox and Junk folders, newest arrival
// first. params may be nil.
func (s *AgentMessagesService) List(ctx context.Context, address string, params *ListAgentMessagesParams) (*AgentMessagePage, error) {
	q := url.Values{}
	if params != nil {
		addString(q, "since", params.Since)
		addString(q, "to", params.To)
		addString(q, "from", params.From)
		addString(q, "subject", params.Subject)
		addInt(q, "limit", params.Limit)
		addString(q, "cursor", params.Cursor)
	}
	return pageOf(ctx, s.t, mailboxPath(address)+"/messages", q, func(messages []AgentMessageSummary, next *string) *AgentMessagePage {
		return &AgentMessagePage{Messages: messages, NextCursor: next}
	})
}

// Get returns one message with its text, HTML, links and attachments.
func (s *AgentMessagesService) Get(ctx context.Context, address, id string) (*AgentMessage, error) {
	return callInto[AgentMessage](ctx, s.t, request{method: http.MethodGet, path: messagePath(address, id)})
}

func messagePath(address, id string) string { return mailboxPath(address) + "/messages/" + escape(id) }

// AgentRecipient is a recipient of an agent mailbox message. With no Name it is
// sent as a plain address; with a Name, set or [Null], it is sent as an object
// with a name and an address.
type AgentRecipient struct {
	Address string           `json:"address"`
	Name    Optional[string] `json:"name"`
}

// UnmarshalJSON reads an address string, or an object with an address and an
// optional name. An object without a name keeps its object form, with a null
// name.
func (r *AgentRecipient) UnmarshalJSON(data []byte) error {
	if bytes.HasPrefix(bytes.TrimSpace(data), []byte(`"`)) {
		*r = AgentRecipient{}
		return json.Unmarshal(data, &r.Address)
	}
	var obj struct {
		Address string           `json:"address"`
		Name    Optional[string] `json:"name"`
	}
	if err := json.Unmarshal(data, &obj); err != nil {
		return err
	}
	if !obj.Name.IsSet() {
		obj.Name = Null[string]()
	}
	*r = AgentRecipient(obj)
	return nil
}

func recipientsWire(list []AgentRecipient) []any {
	out := make([]any, len(list))
	for i, r := range list {
		if r.Name.state == stateUnset {
			out[i] = r.Address
			continue
		}
		name, _ := r.Name.Value()
		if r.Name.IsNull() {
			out[i] = wire{"name": nil, "address": r.Address}
		} else {
			out[i] = wire{"name": name, "address": r.Address}
		}
	}
	return out
}

// SendAgentMessageParams is a message to send from a kept agent mailbox.
type SendAgentMessageParams struct {
	To  []AgentRecipient `json:"to,omitempty"`
	CC  []AgentRecipient `json:"cc,omitempty"`
	BCC []AgentRecipient `json:"bcc,omitempty"`
	// Subject is up to 998 characters. A new message needs one; a reply may
	// leave it out.
	Subject string `json:"subject,omitempty"`
	Text    string `json:"text,omitempty"`
	HTML    string `json:"html,omitempty"`
	// ReplyToMessageID is the ID of a message in this mailbox to answer. It is
	// the API's reply_to, and not a Reply-To header.
	ReplyToMessageID string `json:"replyToMessageId,omitempty"`
}

// AgentSendResult is the answer to a message the mailbox accepted for delivery.
type AgentSendResult struct {
	// MessageID is the message's Message-ID header. Delivery events name the
	// message by it.
	MessageID string `json:"message_id"`
	ThreadKey string `json:"thread_key"`
	// To is every recipient address, including Cc and Bcc.
	To []string `json:"to"`
}

// Send sends from a kept mailbox, or answers a message with ReplyToMessageID.
// It returns when the mailbox has accepted the message for delivery, which is
// not the same as delivered.
//
// A rule or a limit that refuses the send is an [*Error] whose Code is
// "daily_cap", "thread_cap", "allowance", "paused", "receive_only",
// "recipient_blocked", "recipient_not_allowed" or "loop_guard". Send is never
// retried, because a send has no idempotency key.
func (s *AgentMessagesService) Send(ctx context.Context, address string, params SendAgentMessageParams) (*AgentSendResult, error) {
	body := wire{}
	if len(params.To) > 0 {
		body["to"] = recipientsWire(params.To)
	}
	if len(params.CC) > 0 {
		body["cc"] = recipientsWire(params.CC)
	}
	if len(params.BCC) > 0 {
		body["bcc"] = recipientsWire(params.BCC)
	}
	setString(body, "subject", params.Subject)
	setString(body, "text", params.Text)
	setString(body, "html", params.HTML)
	setString(body, "reply_to", params.ReplyToMessageID)
	return callInto[AgentSendResult](ctx, s.t, request{method: http.MethodPost, path: mailboxPath(address) + "/messages", body: body})
}

// AttachmentDownload is an attachment's bytes.
type AttachmentDownload struct {
	Content []byte
	// ContentType is the Content-Type header, or empty when there was none.
	ContentType string
	// Filename comes from Content-Disposition, or is empty when there was none.
	Filename string
}

// DownloadAttachment returns an attachment's bytes, with the type and file name
// the mailbox kept. The API refuses sizes over 25 MB with the code
// "attachment_too_large".
func (s *AgentMessagesService) DownloadAttachment(ctx context.Context, address, id, attachmentID string) (*AttachmentDownload, error) {
	return s.t.download(ctx, messagePath(address, id)+"/attachments/"+escape(attachmentID))
}

// AgentMoved is the answer to a move.
type AgentMoved struct {
	// ID is the message's new id.
	ID     string `json:"id"`
	Folder string `json:"folder"`
}

// Move moves a message to [FolderInbox], [FolderArchive], [FolderTrash] or
// [FolderJunk]. The answer carries the message's new id.
func (s *AgentMessagesService) Move(ctx context.Context, address, id, folder string) (*AgentMoved, error) {
	return callInto[AgentMoved](ctx, s.t, request{method: http.MethodPost, path: messagePath(address, id) + "/move", body: wire{"folder": folder}})
}

// LabelChanges are labels to add and to remove.
type LabelChanges struct {
	// Add lists up to 20 labels to add.
	Add []string `json:"add,omitempty"`
	// Remove lists up to 20 labels to remove.
	Remove []string `json:"remove,omitempty"`
}

// AgentLabels is the answer to a label change.
type AgentLabels struct {
	ID string `json:"id"`
	// Labels is all of the message's labels now.
	Labels []string `json:"labels"`
}

// SetLabels adds and removes labels in one call and returns all of the
// message's labels.
func (s *AgentMessagesService) SetLabels(ctx context.Context, address, id string, changes LabelChanges) (*AgentLabels, error) {
	body := wire{}
	setSlice(body, "add", changes.Add)
	setSlice(body, "remove", changes.Remove)
	return callInto[AgentLabels](ctx, s.t, request{method: http.MethodPost, path: messagePath(address, id) + "/labels", body: body})
}

// AgentThreadsService reads the conversations of an agent mailbox, sent mail
// included. Use [AgentMailboxesService.Threads].
type AgentThreadsService struct{ t *transport }

// AgentThread is a conversation without its messages.
type AgentThread struct {
	ID            string         `json:"id"`
	Subject       string         `json:"subject"`
	Participants  []AgentAddress `json:"participants"`
	MessageCount  int            `json:"message_count"`
	LastMessageAt string         `json:"last_message_at"`
	Labels        []string       `json:"labels"`
}

// AgentThreadSummary is a conversation as a listing shows it.
type AgentThreadSummary struct {
	AgentThread
	Snippet string `json:"snippet"`
}

// AgentThreadDetails is one conversation with its messages.
type AgentThreadDetails struct {
	AgentThread
	// Messages are the thread's messages, oldest first.
	Messages []AgentMessageSummary `json:"messages"`
}

// ListAgentThreadsParams pages [AgentThreadsService.List].
type ListAgentThreadsParams struct {
	// Limit is 1 to 100. The API defaults to 20.
	Limit  *int   `json:"limit,omitempty"`
	Cursor string `json:"cursor,omitempty"`
}

// AgentThreadPage is a page of conversations.
type AgentThreadPage struct {
	Threads []AgentThreadSummary `json:"threads"`
	// NextCursor is nil on the last page.
	NextCursor *string `json:"nextCursor"`
}

// List returns conversations, newest activity first. params may be nil.
func (s *AgentThreadsService) List(ctx context.Context, address string, params *ListAgentThreadsParams) (*AgentThreadPage, error) {
	q := url.Values{}
	if params != nil {
		addInt(q, "limit", params.Limit)
		addString(q, "cursor", params.Cursor)
	}
	return pageOf(ctx, s.t, mailboxPath(address)+"/threads", q, func(threads []AgentThreadSummary, next *string) *AgentThreadPage {
		return &AgentThreadPage{Threads: threads, NextCursor: next}
	})
}

// Get returns one conversation with its messages, oldest first.
func (s *AgentThreadsService) Get(ctx context.Context, address, threadID string) (*AgentThreadDetails, error) {
	return callInto[AgentThreadDetails](ctx, s.t, request{method: http.MethodGet, path: mailboxPath(address) + "/threads/" + escape(threadID)})
}
