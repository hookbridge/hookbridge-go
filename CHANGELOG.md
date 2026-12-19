# Changelog

## 3.0.0

### Breaking changes
- The module path is now `github.com/hookbridge/hookbridge-go/v3`. Upgrade with `go get github.com/hookbridge/hookbridge-go/v3` and change your imports from `/v2` to `/v3`.
- `DeleteEndpoint` and `DeleteAPIKey` now return `(*ToggleResourceResponse, error)` with the server reply (`Deleted`, and `ID` for endpoints) instead of just `error`.
- Removed `DLQMessage.FailedAt`: the server never sent it.
- Removed `RotateEndpointSecret`. Use `CreateEndpointSigningKey`.
- Renamed `RotateSecretResponse` to `CreateSigningKeyResponse` (returned by `CreateEndpointSigningKey` and `CreateInboundSigningKey`).

### Added
- `HMACSignatureScheme` on inbound and pull endpoints (create requests, update requests and responses). Values are `body` (default, HMAC of the raw request body) and `stripe` (Stripe webhook verification, which needs the `whsec_...` signing secret as `HMACSecret`).
- `Health(ctx)` for `GET /health`. It needs no authentication.

## 2.4.0

### Added
- `GetEndpointMetrics(ctx, window, endpointID)` to filter aggregated metrics by endpoint (`GetMetrics` is unchanged).
- `ListInvoices(ctx, *InvoicesFilter)` with `Limit` and `StartingAfter`; `GetInvoices` now calls it with no filter.
- `DLQMessage` now carries the message summary fields the server sends (event info is never sent for DLQ items): `Status`, `DeliveredAt`, `FirstAttemptAt`, `ResponseStatus`, `ResponseLatencyMs`, `ProcessingMs`, `TotalDeliveryMs`, `QueueWaitMs`, `DeletedAt`.

### Fixed
- `ReplayInboundMessage` now decodes the server response: `Message` is set, and `Data.Results` holds the replayed message ID and status (`Data.Replayed` is 1). Previously `Data` was always empty.
- `RetryNow` and `CancelRetry` now set `Message.ID` and `Message.Status` from the server response. Previously `ID` was blank.

### Deprecated
- `DLQMessage.FailedAt`: the server never sends it, so it is always empty.
