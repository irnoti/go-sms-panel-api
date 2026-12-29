# Changelog

All notable changes to this package are documented here. This project follows [Semantic Versioning](https://semver.org/).

## [Unreleased]

- Retry: a network error or `5xx` is retried only for `GET`/`HEAD`, or with an idempotency key on an endpoint that honors it (other endpoints are no longer repeated just because a key was sent). A `429` whose `Retry-After` is 10 seconds or less is waited out, for any call.
- Docs: `docs/RELIABILITY.md` states what you can rely on (versioning, contract tests, breaking changes, retry policy, rate limits, webhooks, SLA), gaps included. No code change.

## [1.2.0] - 2026-10-14

### Changed
- `LineID` is now optional (`SMS.Send`, `SMS.Quote`, number banks; link tracker takes a free-form body). When empty it is not sent and the server chooses the sender line. Passing it still works exactly as before.

## [1.1.0] - 2026-10-12

### Added
- Telegram broker (`broker.*` scopes): register/rename/delete bots, replace token, rotate relay link, call any Bot API method (`request`), pull `updates`, and manage the return webhook.

## [1.0.0] - 2026-10-10

### Added
- Initial release of the official irnoti Go SDK for the platform API (`https://api.irnoti.com/v1`).
- SMS: send (single, bulk, group, scheduled, gradual, idempotent), quote, pattern, SOS.
- Messages, batches, lines, wallet, phonebook (groups, contacts, CSV import).
- Provider services (regional, targeted, peyamap, smart, messenger, voice, international), link tracker, number banks, verify sessions, bots, VoIP.
- Typed error with stable `code` and helpers; webhook signature verification.
