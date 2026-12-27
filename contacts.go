package prawnwire

import (
	"context"
	"net/http"
	"net/url"
)

// The Newsletters routes need an organization with Newsletters turned on;
// otherwise they answer an [*Error] with code "1235".

// ContactsService manages Newsletters contacts. Use [Client.Contacts].
type ContactsService struct{ t *transport }

// ContactConsent records where a contact agreed to hear from you.
type ContactConsent struct {
	// Source is "import", "form", "manual", "api" or "store". The API may add
	// values.
	Source string `json:"source"`
	At     string `json:"at"`
}

// Contact is a newsletter contact.
type Contact struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	// UserID is your own id for the contact, or nil.
	UserID *string `json:"user_id"`
	Name   *string `json:"name"`
	// Language is the contact's language tag, such as "en" or "pt-BR". Nil
	// when the API sends none.
	Language *string `json:"language"`
	// Status is "subscribed", "unsubscribed", "bounced" or "complained".
	Status string   `json:"status"`
	Tags   []string `json:"tags"`
	// Fields holds the field values by field key. Its keys are user data.
	Fields map[string]string `json:"fields"`
	// Lists holds list ids. It is set on the contact an upsert returns, on a
	// lookup by id or email, and on the tag routes; it is nil on a paged
	// listing and on [ContactsService.Recent].
	Lists           []string       `json:"lists"`
	Consent         ContactConsent `json:"consent"`
	CreatedAt       string         `json:"created_at"`
	StatusChangedAt string         `json:"status_changed_at"`
}

// UpsertContactParams creates or updates a contact, found by Email or UserID.
type UpsertContactParams struct {
	// Email is trimmed and lowercased by the server. A new contact needs one.
	Email string `json:"email,omitempty"`
	// UserID is your own id for the contact, unique in the organization. Set
	// Email, UserID or both.
	UserID string `json:"userId,omitempty"`
	// Language is a language tag such as "en" or "pt-BR": not set, a value,
	// or [Null].
	Language Optional[string] `json:"language"`
	// Subscribed false keeps a new contact out of the audience, or
	// unsubscribes an existing one. Nil leaves it out; use [Bool].
	Subscribed *bool `json:"subscribed,omitempty"`
	// Name is not set (left alone), set to a value, or [Null] (cleared).
	Name Optional[string] `json:"name"`
	// Fields sets values by field key. A value is a string, a number, or nil to
	// clear the field. Nil leaves the fields alone.
	Fields map[string]any `json:"fields,omitempty"`
	// Tags are added to the contact's tags.
	Tags []string `json:"tags,omitempty"`
	// Lists are list ids to put the contact on.
	Lists []string `json:"lists,omitempty"`
	// ConsentStatement says where the person agreed to hear from you. A new
	// contact needs one.
	ConsentStatement string `json:"consentStatement,omitempty"`
}

func (p UpsertContactParams) wire() wire {
	m := wire{}
	setString(m, "email", p.Email)
	setString(m, "user_id", p.UserID)
	switch {
	case p.Name.IsNull():
		m["name"] = nil
	case p.Name.IsSet():
		m["name"], _ = p.Name.Value()
	}
	switch {
	case p.Language.IsNull():
		m["language"] = nil
	case p.Language.IsSet():
		m["language"], _ = p.Language.Value()
	}
	setPtr(m, "subscribed", p.Subscribed)
	setSlice(m, "tags", p.Tags)
	setSlice(m, "lists", p.Lists)
	if p.Fields != nil {
		m["fields"] = p.Fields
	}
	setString(m, "consent_statement", p.ConsentStatement)
	return m
}

// ContactUpsertResult is the answer of [ContactsService.Upsert].
type ContactUpsertResult struct {
	// Created is true when the contact was new.
	Created bool    `json:"created"`
	Contact Contact `json:"contact"`
}

// Upsert creates or updates a newsletter contact. It needs the contacts:write
// scope. A contact that unsubscribed, bounced or complained is never
// resubscribed: the call is an [*Error] with code "1241".
func (s *ContactsService) Upsert(ctx context.Context, params UpsertContactParams) (*ContactUpsertResult, error) {
	var out struct {
		Created bool    `json:"created"`
		Data    Contact `json:"data"`
	}
	if err := s.t.call(ctx, request{method: http.MethodPost, path: "/contacts", body: params.wire()}, &out); err != nil {
		return nil, err
	}
	return &ContactUpsertResult{Created: out.Created, Contact: out.Data}, nil
}

// ListContactsParams filters [ContactsService.List].
type ListContactsParams struct {
	// Email makes the call an exact lookup that ignores the other filters. It
	// is a pointer because an empty email is still a lookup.
	Email *string `json:"email,omitempty"`
	// UserID is an exact lookup by your own id, like Email.
	UserID *string `json:"userId,omitempty"`
	// Limit is 1 to 200. The API defaults to 50.
	Limit *int `json:"limit,omitempty"`
	// Offset is 0 to 10000.
	Offset *int   `json:"offset,omitempty"`
	Status string `json:"status,omitempty"`
	Tag    string `json:"tag,omitempty"`
}

// ContactsPage is the answer of [ContactsService.List].
type ContactsPage struct {
	Contacts []Contact `json:"contacts"`
	// Total counts every match. It is nil for a lookup by email.
	Total *int `json:"total"`
}

// List returns contacts, paged by email address, or looks one up by
// params.Email. It needs the contacts:read scope. params may be nil.
func (s *ContactsService) List(ctx context.Context, params *ListContactsParams) (*ContactsPage, error) {
	q := url.Values{}
	if params != nil {
		if params.Email != nil {
			q.Set("email", *params.Email)
		}
		if params.UserID != nil {
			q.Set("user_id", *params.UserID)
		}
		addInt(q, "limit", params.Limit)
		addInt(q, "offset", params.Offset)
		addString(q, "status", params.Status)
		addString(q, "tag", params.Tag)
	}
	var out struct {
		Data  []Contact `json:"data"`
		Total *int      `json:"total"`
	}
	if err := s.t.call(ctx, request{method: http.MethodGet, path: "/contacts", query: q}, &out); err != nil {
		return nil, err
	}
	return &ContactsPage{Contacts: out.Data, Total: out.Total}, nil
}

// RecentContactsParams selects the newest subscribers or the latest leavers.
type RecentContactsParams struct {
	// Event is "subscribed" or "unsubscribed".
	Event string `json:"event"`
	// Limit is 1 to 100. The API defaults to 25.
	Limit *int `json:"limit,omitempty"`
}

// Recent returns the newest subscribers or the most recent leavers, newest
// first. It needs the contacts:read scope.
func (s *ContactsService) Recent(ctx context.Context, params RecentContactsParams) ([]Contact, error) {
	q := url.Values{"event": {params.Event}}
	addInt(q, "limit", params.Limit)
	return listData[Contact](ctx, s.t, "/contacts/recent", q)
}

// Get returns one contact, with its lists. It needs the contacts:read scope. An
// unknown contact is an [*Error] with code "1240".
func (s *ContactsService) Get(ctx context.Context, contactID string) (*Contact, error) {
	return s.one(ctx, request{method: http.MethodGet, path: "/contacts/" + escape(contactID)})
}

// AddTag adds a tag to the contact with this email and returns the contact. It
// needs the contacts:write scope. Tags are trimmed and lowercased, 1 to 50
// characters. A contact that is not subscribed is an [*Error] with code "1241".
func (s *ContactsService) AddTag(ctx context.Context, email, tag string) (*Contact, error) {
	return s.one(ctx, request{method: http.MethodPost, path: "/contacts/tags", body: wire{"email": email, "tag": tag}})
}

// RemoveTag removes a tag from the contact with this email and returns the
// contact. It needs the contacts:write scope. Unlike [ContactsService.AddTag]
// it works for a contact that is not subscribed. The API answers a POST route
// for this.
func (s *ContactsService) RemoveTag(ctx context.Context, email, tag string) (*Contact, error) {
	return s.one(ctx, request{method: http.MethodPost, path: "/contacts/tags/remove", body: wire{"email": email, "tag": tag}})
}

// AddTagByUserID adds a tag to the contact with this user id, like
// [ContactsService.AddTag].
func (s *ContactsService) AddTagByUserID(ctx context.Context, userID, tag string) (*Contact, error) {
	return s.one(ctx, request{method: http.MethodPost, path: "/contacts/tags", body: wire{"user_id": userID, "tag": tag}})
}

// RemoveTagByUserID removes a tag from the contact with this user id, like
// [ContactsService.RemoveTag].
func (s *ContactsService) RemoveTagByUserID(ctx context.Context, userID, tag string) (*Contact, error) {
	return s.one(ctx, request{method: http.MethodPost, path: "/contacts/tags/remove", body: wire{"user_id": userID, "tag": tag}})
}

func (s *ContactsService) one(ctx context.Context, r request) (*Contact, error) {
	var out struct {
		Data Contact `json:"data"`
	}
	if err := s.t.call(ctx, r, &out); err != nil {
		return nil, err
	}
	return &out.Data, nil
}

// ListsService lists the organization's contact lists. Use [Client.Lists].
type ListsService struct{ t *transport }

// MailingList is a contact list.
type MailingList struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	DoubleOptIn bool   `json:"double_opt_in"`
	// MemberCount counts subscribed members only.
	MemberCount int    `json:"member_count"`
	CreatedAt   string `json:"created_at"`
}

// List returns the organization's contact lists. It needs the contacts:read
// scope.
func (s *ListsService) List(ctx context.Context) ([]MailingList, error) {
	return listData[MailingList](ctx, s.t, "/lists", nil)
}

// FieldsService lists the organization's contact fields. Use [Client.Fields].
type FieldsService struct{ t *transport }

// ContactField is a custom field of a contact.
type ContactField struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	// Type is "text", "number" or "date". The API may add values.
	Type string `json:"type"`
}

// List returns the organization's contact fields. It needs the contacts:read
// scope.
func (s *FieldsService) List(ctx context.Context) ([]ContactField, error) {
	return listData[ContactField](ctx, s.t, "/fields", nil)
}

// TagsService lists the contact tags in use. Use [Client.Tags].
type TagsService struct{ t *transport }

// TagCount is a tag and the number of contacts that have it.
type TagCount struct {
	Tag   string `json:"tag"`
	Count int    `json:"count"`
}

// List returns every tag in use with its count. It needs the contacts:read
// scope.
func (s *TagsService) List(ctx context.Context) ([]TagCount, error) {
	return listData[TagCount](ctx, s.t, "/tags", nil)
}

// HooksService manages Newsletters webhook endpoints. Use [Client.Hooks].
type HooksService struct{ t *transport }

// CreateHookParams subscribes an endpoint to one Newsletters event.
type CreateHookParams struct {
	// Event is "subscribed", "unsubscribed", "tag_added", "tag_removed",
	// "consent_changed", "status_changed", "sent", "bounced", "complained",
	// "clicked" or "opened".
	Event string `json:"event"`
	// TargetURL is a public https address.
	TargetURL string `json:"targetUrl"`
}

// Hook is a Newsletters webhook endpoint, as returned when it is created.
type Hook struct {
	ID        string `json:"id"`
	Event     string `json:"event"`
	TargetURL string `json:"target_url"`
	CreatedAt string `json:"created_at"`
	// Secret signs every delivery. It starts with whsec_ and is in this answer
	// only. Check deliveries with [VerifyWebhookSignature].
	Secret string `json:"secret"`
}

// Create subscribes a webhook endpoint to one Newsletters event. It needs the
// contacts:write scope.
func (s *HooksService) Create(ctx context.Context, params CreateHookParams) (*Hook, error) {
	var out struct {
		Data Hook `json:"data"`
	}
	body := wire{"event": params.Event, "target_url": params.TargetURL}
	if err := s.t.call(ctx, request{method: http.MethodPost, path: "/hooks", body: body}, &out); err != nil {
		return nil, err
	}
	return &out.Data, nil
}

// Delete deletes a hook and its pending deliveries. It needs the contacts:write
// scope.
func (s *HooksService) Delete(ctx context.Context, hookID string) error {
	return s.t.call(ctx, request{method: http.MethodDelete, path: "/hooks/" + escape(hookID)}, nil)
}
