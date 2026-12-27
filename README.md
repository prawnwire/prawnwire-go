# prawnwire-go

The official Go client for the [Prawnwire](https://prawnwire.com) email API. It uses only the Go standard
library, takes a `context.Context` on every call, and needs Go 1.22 or newer.

```sh
go get github.com/prawnwire/prawnwire-go
```

```go
import "github.com/prawnwire/prawnwire-go"
```

The package is named `prawnwire`.

## Send an email

Create an API key in the Prawnwire console with the `email:send` scope. Send from an address on one of your
verified domains.

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/prawnwire/prawnwire-go"
)

func main() {
	// An empty key reads PRAWNWIRE_API_KEY. Or pass it: prawnwire.New("pw_live_...").
	client, err := prawnwire.New("")
	if err != nil {
		log.Fatal(err)
	}

	sent, err := client.Emails.Send(context.Background(), prawnwire.SendEmailParams{
		From:     "Ada <ada@example.com>",
		To:       []string{"grace@example.org"},
		Subject:  "Welcome",
		Text:     "Hi Grace, welcome aboard.",
		HTML:     "<p>Hi Grace, welcome aboard.</p>",
		Tag:      "welcome",
		Metadata: map[string]string{"plan": "pro"},
		Attachments: []prawnwire.Attachment{
			{Filename: "guide.pdf", Content: pdfBytes, ContentType: "application/pdf"},
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(sent.MessageID, sent.SubmittedAt)
}
```

A message needs `From`, at least one `To`, and `Text`, `HTML` or both. The other fields are `Cc`, `Bcc`,
`ReplyTo`, `Subject`, `Headers` (a list of `prawnwire.Header`, sent in order), `Tag`, `Metadata`, `Attachments`
and `TrackOpens` (accepted and ignored until open tracking ships). Several addresses are sent comma-separated,
so put a display name that contains a comma in quotes: `"\"Doe, Jane\" <jane@example.org>"`. An attachment
takes raw bytes in `Content`, or text that is already base64 in `ContentBase64`.

Limits: 50 recipients across `To`, `Cc` and `Bcc`, 10 MB per message including attachments.

### Omitted and zero values

A field you leave at its zero value is left out of the request. Where the API gives a zero value a meaning, the
field is a pointer, and `prawnwire.Int`, `prawnwire.Bool` and `prawnwire.String` make one:

```go
client.Emails.List(ctx, &prawnwire.ListEmailsParams{Offset: prawnwire.Int(0)}) // sends offset=0
client.AgentMailboxes.UpdatePolicy(ctx, address, prawnwire.UpdateAgentPolicyParams{
	Paused: prawnwire.Bool(false), // unpause; nil would leave the switch as it is
})
```

Where the API also accepts `null` (a contact's name), the field is a `prawnwire.Optional`: leave it alone, set it
with `prawnwire.Some("Grace")`, or clear it with `prawnwire.Null[string]()`.

Dates in filters are strings, a day (`"2026-10-01"`) or a timestamp. `prawnwire.FormatTime` writes a
`time.Time` the way the API reads it.

## Send a batch

`Emails.SendBatch` sends up to 500 messages in one request and returns one result per message, in order. A
message the API refuses does not make the call fail; check `OK`.

```go
messages := make([]prawnwire.SendEmailParams, len(users))
for i, user := range users {
	messages[i] = prawnwire.SendEmailParams{
		From:    "Ada <ada@example.com>",
		To:      []string{user.Email},
		Subject: "Your weekly summary",
		Text:    summaryFor(user),
	}
}

results, err := client.Emails.SendBatch(ctx, messages)
if err != nil {
	return err // the whole request failed
}
for i, result := range results {
	if result.OK {
		fmt.Println(users[i].Email, result.MessageID)
	} else {
		fmt.Println(users[i].Email, result.ErrorCode, result.Message)
	}
}
```

## Send with a template

Write a template once, then send it with the values for each message.

```go
_, err = client.Templates.Create(ctx, map[string]any{
	"Name":     "Receipt",
	"Alias":    "receipt",
	"Subject":  "Receipt {{receipt_id}}",
	"HtmlBody": "<p>Hi {{name}}, thanks for your order.</p>",
})

sent, err := client.Emails.SendWithTemplate(ctx, prawnwire.SendWithTemplateParams{
	From:          "Northwind <billing@example.com>",
	To:            []string{"ada@example.com"},
	TemplateAlias: "receipt", // or TemplateID: prawnwire.Int(7)
	TemplateModel: map[string]any{"name": "Ada", "receipt_id": "R-7"},
})
```

`SendWithTemplateParams` takes the fields of `SendEmailParams` except `Subject`, `HTML` and `Text`, plus `TemplateID` or
`TemplateAlias` and `TemplateModel`. The keys of `TemplateModel` are yours and are sent as they are. A value the template writes
outside any section is required: leave it out and the call returns an `*Error` with code `"1120"`. `Emails.SendBatchWithTemplates`
sends up to 500 and returns one result per message, like `SendBatch`.

The template routes are Postmark style, so `Templates.List`, `Get`, `Edit`, `Delete`, `Stats` and `Validate` take and return maps with
PascalCase keys (`TemplateId`, `HtmlBody`). They need the `templates` scope.

## Other methods

| Call | Does | Key scope |
|---|---|---|
| `client.Me(ctx)` | The organization and key you are authenticated as | none |
| `client.Plans.List(ctx)` | The plans and Newsletters tiers (public) | none |
| `client.Domains.List(ctx)` | The organization's domains | `domains:read` |
| `client.Members.List(ctx)` | The organization's members | `members:read` |
| `client.Emails.List(ctx, &params)` | Page of sent and queued messages: `TotalCount`, `Messages` | `email:read` |
| `client.Emails.Get(ctx, id)` | One message with bodies and delivery events | `email:read` |
| `client.Suppressions.List(ctx, &params)` | Addresses the organization will not send to | `email:read` |
| `client.Suppressions.Create(ctx, addresses...)` | Suppress addresses by hand | `email:send` |
| `client.Suppressions.Delete(ctx, addresses...)` | Reactivate addresses | `email:send` |
| `client.Contacts.Upsert`, `List`, `Recent`, `Get`, `AddTag`, `RemoveTag` | Newsletters contacts | `contacts:read`, `contacts:write` |
| `client.Lists.List`, `client.Fields.List`, `client.Tags.List` | Contact lists, fields and tags | `contacts:read` |
| `client.Hooks.Create`, `Delete` | Newsletters webhook endpoints | `contacts:write` |

The Newsletters calls need an organization with Newsletters turned on. Results use Go names (`MessageID`,
`SubmittedAt`, `TotalCount`) and keep timestamps as the ISO 8601 strings the API sends. A value the API sends
as `null` is a nil pointer.

## Events, audiences and campaigns

The rest of the Newsletters API has one service each. A call takes its body or query as a `map[string]any` and returns a map (or a slice
of maps) with the names the API uses, such as `user_id` and `created_at`, with a lone `data` unwrapped. Documents you write (`blocks`, `steps`,
`criteria`, `fields`, `properties`) are never touched. A contact is also found by `UserID`.

| Service | Methods |
|---|---|
| `Events` | `Send`, `Batch`, `Names`, `Declare` |
| `Contacts` | `Batch`, `Delete`, `Suppression`, `SuppressionRemove`, `AddTagByUserID`, `RemoveTagByUserID` |
| `Lists`, `Fields` | `Get`, `Create`, `Update`, `Delete`, `SetFooter`; `Fields.Create`, `Fields.Delete` |
| `Segments`, `Forms`, `Goals` | `List`, `Create`, `Update`, `Delete`; `Segments.Count` |
| `Folders` | `List`, `Create`, `Rename`, `Delete`, `Move` |
| `Campaigns` | `List`, `Create`, `Get`, `Update`, `Duplicate`, `Submit`, `Schedule`, `Pause`, `Resume`, `Cancel`, `Report`, `AttachGoal` |
| `Flows` | `List`, `Create`, `Get`, `Update`, `Duplicate`, `TurnOn`, `TurnOff`, `Pause`, `Resume`, `Stop`, `Backfill`, `Report` |
| `Newsletters` | `Render`, `Check`, `Test` |
| `Themes`, `Footers`, `Components`, `Assets` | `List`, `Create`, `Update`, `Delete`, plus `SetDefault`, `Get` and `Upload` where they apply |
| `SendingAddresses` | `List` |
| `Suppressions` | `Settings`, `UpdateSettings` |

```go
_, err = client.Events.Send(ctx, map[string]any{
	"name":            "plan_upgraded",
	"user_id":         "usr_42",
	"properties":      map[string]any{"plan": "pro"},
	"idempotency_key": "evt-1",
})
campaign, err := client.Campaigns.Get(ctx, campaignID)
```

## Agent mailboxes

Give an AI agent or a test runner a mailbox of its own on your verified domain. Create a key with the
`agent_mailboxes` scope in the Prawnwire console (it creates mailboxes and uses the ones it created;
`agent_mailboxes:all` uses every one in the organization). See the
[agent mailbox docs](https://docs.prawnwire.com/agents/overview/) for kept and throwaway mailboxes, limits and rules.

```go
// A throwaway mailbox for a sign-up test: it only receives, and deletes itself after an hour.
startedAt := time.Now()
mailbox, err := client.AgentMailboxes.Create(ctx, prawnwire.CreateAgentMailboxParams{
	LocalPart: "walk-3",
	Domain:    "example.com",
	Name:      "Sign-up walk 3",
	Kind:      prawnwire.MailboxKindThrowaway,
	ExpiresIn: prawnwire.Int(3600),
})
if err != nil {
	return err
}

// ...trigger the email to mailbox.Address, then read what arrived:
page, err := client.AgentMailboxes.Messages.List(ctx, mailbox.Address, &prawnwire.ListAgentMessagesParams{
	Since: prawnwire.FormatTime(startedAt),
})
if err != nil {
	return err
}
mail, err := client.AgentMailboxes.Messages.Get(ctx, mailbox.Address, page.Messages[0].ID)
fmt.Println(mail.Links) // [{URL Text}]

// A kept mailbox can send and answer in a thread:
_, err = client.AgentMailboxes.Messages.Send(ctx, "support-agent@example.com", prawnwire.SendAgentMessageParams{
	To:               []prawnwire.AgentRecipient{{Address: "ada@example.com"}},
	Text:             "Thanks, we are looking into it.",
	ReplyToMessageID: mail.ID, // the API's reply_to; it is not a Reply-To header
})
```

| Call | Does | Endpoint |
|---|---|---|
| `AgentMailboxes.Create(ctx, params)` | Create a kept or throwaway mailbox, with a mailbox key if asked | `POST /agent-mailboxes` |
| `AgentMailboxes.List(ctx, &params)` | The mailboxes the key may use: `Mailboxes`, `NextCursor` | `GET /agent-mailboxes` |
| `AgentMailboxes.Get(ctx, address)` | One mailbox | `GET /agent-mailboxes/{address}` |
| `AgentMailboxes.Update(ctx, address, params)` | Rename, or move a throwaway mailbox's expiry | `PATCH /agent-mailboxes/{address}` |
| `AgentMailboxes.Delete(ctx, address)` | Queue the deletion; its keys stop at once | `DELETE /agent-mailboxes/{address}` |
| `AgentMailboxes.CreateKey(ctx, address, &options)` | A `pwmk_` key for hosted MCP and the `prawnwire` command | `POST /agent-mailboxes/{address}/keys` |
| `AgentMailboxes.GetPolicy(ctx, address)` | Caps, pause switch, allow and block lists | `GET /agent-mailboxes/{address}/policy` |
| `AgentMailboxes.UpdatePolicy(ctx, address, params)` | Change the caps, loop guard setting or pause switch | `PATCH /agent-mailboxes/{address}/policy` |
| `AgentMailboxes.ReplaceRules(ctx, address, params)` | Replace the allow and block lists you pass | `PUT /agent-mailboxes/{address}/rules` |
| `AgentMailboxes.Messages.List(ctx, address, &params)` | Inbox and Junk, newest arrival first | `GET /agent-mailboxes/{address}/messages` |
| `AgentMailboxes.Messages.Get(ctx, address, id)` | One message with `Text`, `HTML`, `Links` and `Attachments` | `GET /agent-mailboxes/{address}/messages/{id}` |
| `AgentMailboxes.Messages.Send(ctx, address, params)` | Send, or reply with `ReplyToMessageID` | `POST /agent-mailboxes/{address}/messages` |
| `AgentMailboxes.Messages.DownloadAttachment(ctx, address, id, attachmentID)` | `Content`, `ContentType`, `Filename` | `GET /agent-mailboxes/{address}/messages/{id}/attachments/{attachmentId}` |
| `AgentMailboxes.Messages.Move(ctx, address, id, folder)` | Move to a folder; the answer has the new id | `POST /agent-mailboxes/{address}/messages/{id}/move` |
| `AgentMailboxes.Messages.SetLabels(ctx, address, id, changes)` | Add and remove labels | `POST /agent-mailboxes/{address}/messages/{id}/labels` |
| `AgentMailboxes.Threads.List(ctx, address, &params)` | Conversations, newest activity first | `GET /agent-mailboxes/{address}/threads` |
| `AgentMailboxes.Threads.Get(ctx, address, threadID)` | One conversation with its messages | `GET /agent-mailboxes/{address}/threads/{threadId}` |

When you ask `Create` for a mailbox key, `CreatedAgentMailbox.MailboxKey` holds it. If the mailbox was made and the
key was not, `MailboxKey` is nil and `MailboxKeyFailed` is true; call `CreateKey` again. A mailbox that is still
being created answers with `Status` `"creating"`: call `Get` until it is `"ready"`.

Refusals are `*prawnwire.Error`s whose `Code` is the API's string code: `daily_cap`, `thread_cap`, `allowance`,
`paused`, `receive_only`, `loop_guard`, `recipient_blocked`, `recipient_not_allowed`, `quota_throwaways`,
`mailbox_not_ready`, `not_found` and the rest listed in the docs.

## Webhooks

Agent mailbox events are delivered to webhook endpoints you register:

```go
endpoint, err := client.AgentWebhooks.Create(ctx, prawnwire.CreateAgentWebhookParams{
	URL:    "https://example.com/webhooks/prawnwire",
	Events: []string{prawnwire.EventMessageReceived, prawnwire.EventMessageBounced},
})
// endpoint.Secret signs the deliveries. It is in this answer only: store it.
```

`AgentWebhooks` also has `List`, `Get`, `Delete`, `Deliveries` (the delivery log), `Test` and `Resend`.
`Hooks.Create` registers a Newsletters endpoint the same way.

Every delivery carries a `Prawnwire-Signature` header, `t=<unix seconds>,v1=<hex>`. Check it against the raw
request body, before you parse it:

```go
func handle(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "unreadable body", http.StatusBadRequest)
		return
	}
	header := r.Header.Get(prawnwire.SignatureHeader)
	if !prawnwire.VerifyWebhookSignature(body, header, webhookSecret) {
		http.Error(w, "bad signature", http.StatusUnauthorized)
		return
	}
	// The body is genuine. Parse it and answer with any 2xx within 10 seconds.
}
```

`VerifyWebhookSignature` is a pure function: it makes no request and never panics, and any malformed input gives
`false`. It rejects a signature more than five minutes from now in either direction; change that with
`prawnwire.WithTolerance(d)`. `prawnwire.WithNow(t)` sets the clock for tests.

## Errors

Every failure is a `*prawnwire.Error`, including a missing API key, a network failure and a timeout. Read it with
`errors.As`:

```go
_, err := client.Emails.Send(ctx, message)
var apiErr *prawnwire.Error
if errors.As(err, &apiErr) {
	log.Println(apiErr.Status, apiErr.Code, apiErr.Message)
	if apiErr.Status == http.StatusTooManyRequests {
		time.Sleep(apiErr.RetryAfter) // zero when the answer carried no Retry-After
	}
}
```

| Field | Meaning |
|---|---|
| `Status` | HTTP status. `0` when there was no response. |
| `Code` | The API's string code (`"unauthorized"`, `"insufficient_scope"`), the number of an email style error as text (`"10"` invalid key, `"300"` invalid message, `"400"` From domain not verified, `"405"` allowance spent, `"406"` all recipients suppressed, `"701"` message not found), or a client code. |
| `Message` | A human readable message. |
| `RetryAfter` | The wait from `Retry-After` on a 429, as a `time.Duration`. |

`apiErr.NumericCode()` returns the email style code as an `int`. `Unwrap` returns the underlying error of a network
failure, a timeout or an ended context, so `errors.Is(err, context.Canceled)` works.

Client codes: `missing_api_key` (no key passed and `PRAWNWIRE_API_KEY` empty), `network_error`, `timeout`
(default 30 seconds, set it with `WithTimeout`), `invalid_response` (a success answer that is not the JSON the route
returns) and `http_error` (an error answer that is not the API's JSON, such as a proxy's HTML page). The package
exports a constant for each, such as `prawnwire.CodeTimeout`.

The API answers errors in two JSON shapes, and a third for an oversized body. The client reads the shape of the
body, not the route, so one `*Error` covers all of them.

### No automatic retries

The client never retries a request: not a send, not a read, not a 429 and not a network failure. A send has no
idempotency key, so a retry after a timeout could deliver the message twice. `RetryAfter` is there so you can
decide. (Go's `net/http` itself may replay an idempotent GET once on a keep-alive connection the server had
already closed; that is the standard library, and no request was processed.)

## Test keys

A key that starts with `pw_test_` runs every check a live key does and answers like a real send, with a
`MessageID`, but queues nothing and counts toward no limit. Use it in CI and local development. Test-key message
ids do not exist in activity, so `Emails.Get` on one answers code `"701"`.

## Options

```go
client, err := prawnwire.New(apiKey,
	prawnwire.WithBaseURL("https://api.prawnwire.com/v1"), // the default
	prawnwire.WithTimeout(30*time.Second),                  // the default; 0 turns the timeout off
	prawnwire.WithHTTPClient(&http.Client{Transport: proxy}), // default: a plain http.Client
)
```

The timeout covers the whole exchange, response body included. The `context.Context` you pass can end a request
sooner. A `Client` is safe for concurrent use; create one and share it.

The client never writes the API key to an error, a log or its `String` output.

## The API

Prawnwire's send API is Postmark-compatible: same paths under `https://api.prawnwire.com/v1`, same field names,
same error codes. See the [Postmark Email API](https://postmarkapp.com/developer/api/email-api) for the wire
format. This package maps it to Go names, and Postmark's own libraries also work against Prawnwire by changing the
base URL and token.

## Development

```sh
go vet ./...
go test -race ./...
```

The tests run the shared SDK conformance suite (`testdata/cases.json`, 168 request and response cases and 19
webhook signature vectors) against `httptest` servers. The suite needs no network and no key.

## Releasing (maintainers)

Go modules are released by git tag; there is no registry upload.

1. Update `Version` in `client.go` and add the release to `CHANGELOG.md`.
2. Make sure CI is green on `main`.
3. Tag the merge commit with the same version, with a leading `v`, and push the tag:

   ```sh
   git tag v0.1.0
   git push origin v0.1.0
   ```

4. Ask the module proxy to fetch it, so that pkg.go.dev lists it right away:

   ```sh
   GOPROXY=https://proxy.golang.org go list -m github.com/prawnwire/prawnwire-go@v0.1.0
   ```

Never move or delete a pushed tag: the module proxy caches it for good. Fix forward with a new patch version. A
breaking change after 1.0 needs a new major version and a `/v2` module path.

## License

MIT
