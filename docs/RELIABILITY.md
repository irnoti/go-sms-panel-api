# Reliability and API guarantees

What you can and cannot rely on. Reviewed 2026-12-29; gaps are stated as gaps.

## Versioning

- The API version is in the path: `https://api.irnoti.com/v1/…`.
- Within `v1`, changes are additive. Removing or changing existing behaviour is announced **at least 6 months** ahead.
- A route that is going away says so on every answer: `Deprecation` ([RFC 9745](https://www.rfc-editor.org/rfc/rfc9745)), `Sunset` ([RFC 8594](https://www.rfc-editor.org/rfc/rfc8594)) and `Link: <…>; rel="deprecation"` to the replacement. Log these headers if you call the API directly.
- A security or legal fix can come sooner, and is announced as such.
- The SDKs are versioned separately from the API, with [Semantic Versioning](https://semver.org/). See `CHANGELOG.md`.

## Contract tests

- **Platform:** tests check that the API reference matches the routes, that no request rule of a key-authenticated route becomes stricter or disappears, and that the answers of the main SMS and wallet endpoints keep their fields and types.
- **SDKs:** tests with a fake transport run on every pull request and push to `main`.
- **Not covered:** answers of other endpoints, webhook and push payloads, and inputs that are not validated by a schema; the SDK tests do not call a live server.

## Breaking changes

**Breaking** means a change that can stop a working integration: a removed route or field, a changed type or meaning, a new required input, a stricter rule, or a changed default. New routes, optional inputs, fields, event names and error codes are **not** breaking. To stay safe:

- Pin a version (or a compatible range) of the SDK.
- Read `CHANGELOG.md` before upgrading.
- Ignore fields you do not know in responses and webhook payloads, and handle unknown values (statuses, error codes, event names) without failing.
- Try upgrades with an `irn_test_…` key first.

## Retry policy

**This SDK:** 1 extra attempt by default. A network error or `5xx` is retried **immediately**, only for `GET`/`HEAD`, or with an idempotency key on an endpoint that honors it (list below). A `429` whose `Retry-After` is 10 seconds or less is waited out and retried, for any call; a longer one is returned to you. Default timeout: 15 seconds. 

| Client | Automatic retry |
|---|---|
| Server SDKs (PHP, Laravel, Node, Python, Go, Rust, .NET) and `laravel-sms-panel-api` | as above |
| Android and iOS SDKs | delivery and click reports are queued and retried later (network, `5xx`, `429`) |
| WordPress plugin | none |
| Webhooks sent by irnoti | 5 retries with backoff (see Webhooks) |

### Which calls can be repeated safely

The server de-duplicates an idempotency key **only** on these calls:

- `POST /sms/send`, `/sms/pattern`, `/sms/sos`
- `POST /project-sms/send`, `/project-sms/pattern`
- `POST /email/send`
- `POST /botbuilder/bots/{id}/send`, `/botbuilder/bots/{id}/otp`
- `POST /number-banks/send`
- `POST /video/jobs`

On any other write the server ignores the key, and the SDKs do not repeat such a call after a network error or `5xx`, key or not. Do not repeat it blindly yourself either. Keep keys short (60 characters or fewer) and derive them from your own data (order id and event), so your own retries reuse them.

## Rate limits

| Limit | Counted per | Value |
|---|---|---|
| Default | client IP, per endpoint | 120 requests/min |
| `POST /sms/send`, `POST /project-sms/send` | client IP | 600 requests/min |
| `POST /sms/pattern`, `POST /project-sms/pattern` | client IP | 1200 requests/min |
| `POST /sms/sos` | client IP | 60 requests/min |
| Other endpoints | client IP | some are higher or lower than the default, see [irnoti.com/docs](https://irnoti.com/docs) |
| Daily API quota (only if one is set for your account) | account, all `irn_…` keys together | resets at midnight Tehran time; sandbox keys are exempt |

- The per-minute limits are **not** separated by account or by access key: servers or keys that share one public IP share the same allowance.
- Each endpoint has its own counter.
- A `429` from a per-minute limit carries `Retry-After` (seconds); normal responses carry `X-RateLimit-Limit`, `X-RateLimit-Remaining` and `X-RateLimit-Reset`.
- A `429` from the daily quota has the code `usage_limit_exceeded` and a `Retry-After` header.
- Some services also have their own quotas (for example daily text-to-speech characters).

## Webhooks

- **Success** is any `2xx` within **8 seconds**. Redirects are not followed; the URL must be `https`.
- **Retries:** after a failed attempt the delivery is retried after 1 min, 5 min, 30 min, 2 h and 6 h (6 attempts in total, about 8.5 hours), then marked `failed`.
- **Automatic disable:** 20 failed deliveries in a row switch the endpoint off. Turn it on again in the panel.
- **Duplicates:** a retry has the same `X-Irnoti-Delivery` id. A slow handler can receive an event twice, so store the id and ignore repeats. Do not rely on ordering.
- **Signature:** `X-Irnoti-Signature: t=<unix>,v1=<hex>`, signed again on every attempt.
- **Replay:** a delivered or failed delivery can be sent again from the panel (the delivery report of the webhook, among the last 50). It keeps the same id and payload, is signed again, and restarts the retry schedule. It is a panel action, not available to access keys. For older events, read the current state from the API (for example `GET /sms/messages/{id}`).

## SLA and response time

- **No SLA and no response-time or uptime commitment is published.**
- Live service status, with the last measured response time, is at [irnoti.com/server-status](https://irnoti.com/server-status) (checked every 5 minutes). It is information, not a guarantee.
