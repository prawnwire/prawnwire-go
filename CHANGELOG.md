# Changelog

All notable changes to this module are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the module follows
[Semantic Versioning](https://semver.org/).

## [Unreleased]

## [0.1.0] - 2026-12-11

### Added

- `prawnwire.New(apiKey, options...)` and a `Client` with a service for every route of the API: `Emails`
  (`Send`, `SendBatch`, `List`, `Get`), `Suppressions`, `Domains`, `Members`, `Plans`, `Contacts`, `Lists`,
  `Fields`, `Tags`, `Hooks`, `AgentMailboxes` (with `Messages` and `Threads`) and `AgentWebhooks`, plus
  `Client.Me`. 46 operations in all.
- `context.Context` on every call; a default 30 second timeout, and the options `WithBaseURL`, `WithTimeout`
  and `WithHTTPClient`.
- `*prawnwire.Error` with `Status`, `Code`, `Message` and `RetryAfter`, read from the email style, agent style
  and oversized-body answers by the shape of the body, with codes for a missing key, a network failure, a
  timeout and an answer that is not the API's JSON.
- `VerifyWebhookSignature` for the `Prawnwire-Signature` header of webhook deliveries.
- Request fields that tell an omitted value from a zero value: pointer fields with `Int`, `Bool` and `String`,
  and `Optional` with `Some` and `Null`.
- No automatic retries, a `prawnwire-go/<version>` User-Agent, and no dependencies outside the standard library.
- The shared conformance suite: 168 request and response cases and 19 webhook signature vectors.
