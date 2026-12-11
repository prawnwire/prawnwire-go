// Package prawnwire is the official Go client for the Prawnwire email API.
//
// It uses only the standard library. Create a [Client] with [New], then call
// the services on it. Every call takes a [context.Context] first.
//
//	client, err := prawnwire.New("") // reads PRAWNWIRE_API_KEY
//	if err != nil {
//		log.Fatal(err)
//	}
//
//	sent, err := client.Emails.Send(ctx, prawnwire.SendEmailParams{
//		From:    "Ada <ada@example.com>",
//		To:      []string{"grace@example.org"},
//		Subject: "Welcome",
//		Text:    "Hi Grace, welcome aboard.",
//	})
//	if err != nil {
//		var apiErr *prawnwire.Error
//		if errors.As(err, &apiErr) {
//			log.Printf("refused: status %d, code %s: %s", apiErr.Status, apiErr.Code, apiErr.Message)
//		}
//		return err
//	}
//	log.Println(sent.MessageID)
//
// # Errors
//
// Every failure is a [*Error], including network failures, timeouts and a
// missing API key. Use [errors.As] to read its Status, Code, Message and
// RetryAfter.
//
// # No automatic retries
//
// The client never retries a request. The send routes have no idempotency key,
// so a retry after a timeout could deliver the message twice. A 429 carries
// Error.RetryAfter so that the caller can decide.
//
// # Optional fields
//
// A request field the caller leaves at its zero value is left out of the
// request. Where the API treats a zero value as meaningful (a count of 0, a
// paused flag of false, an empty lookup email) the field is a pointer: use
// [Int], [Bool] and [String]. Where the API also accepts null, the field is an
// [Optional]: use [Some] and [Null].
//
// # Webhooks
//
// [VerifyWebhookSignature] checks the Prawnwire-Signature header of a
// delivery.
package prawnwire
