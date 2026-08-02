# Changelog

All notable changes to this project are documented here. The format is based on
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project
adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.3.3]

### Fixed
- Numeric fields are now `float64` instead of `float32`. float32 truncated the
  API's full-precision values (e.g. 14.4 -> 14.399999), which broke round-trips.

## [0.3.2]

### Fixed
- Timestamps are now typed as `string` instead of `time.Time`. The API serializes
  datetimes tz-naive (no `Z`/offset), which `time.Time` cannot unmarshal, so any
  typed response containing a timestamp (projects, channels, ...) failed to decode.

## [0.3.1]

### Changed
- `Organizations.CreateOrgAgentRegistrationToken` now returns a typed
  `*models.AgentRegistrationTokenResponse` instead of `json.RawMessage`.

## [0.3.0]

### Changed
- Seven resources now return typed responses instead of `json.RawMessage`, after
  the backend gained OpenAPI 200/201 schemas for them: `Teams`, `Services`,
  `Oncall` (escalation policies + schedules), `Playbooks`, `Lifecycle` (watches)
  and check SLOs. E.g. `GetTeam` → `*models.TeamDetailResponse`,
  `GetPolicy` → `*models.EscalationPolicyResponse`. This is a breaking change to
  those methods' return types.

## [0.2.0]

### Added
- `sc.IntegrationKeys` namespace — inbound integration key management
  (`CreateIntegrationKey` / `ListIntegrationKeys` / `RevokeIntegrationKey`). This
  customer-managed resource was previously excluded from the client spec by
  mistake; it is now covered, restoring full parity with the Python SDK.

### Changed
- Removed the `Default.Home` root-probe method and the `Default` namespace — it is
  not a resource operation and the Python SDK omits it.

## [0.1.1]

### Added
- `sc.WarRooms.UploadAttachment(ctx, orgID, roomID, filename, content)` — the
  multipart war-room attachment upload, completing facade coverage of the full
  client API surface.

## [0.1.0]

Initial release.

### Added
- Typed HTTP core and models generated from the curated Syschecks OpenAPI spec.
- Fluent resource facade over the core: `sc.<Resource>.<Operation>(ctx, ...)`,
  covering 271 endpoints across 23 resource namespaces.
- Bearer-token authentication, configurable HTTP client and per-request editors.
- `*syschecks.Error` for unexpected (non-2xx) HTTP statuses.
- `sc.Events.EventStream(ctx)` — a streaming reader over the `/api/events`
  server-sent event stream.

### Known limitations
- The war-room attachment upload (`POST .../attachments`, multipart) is not on
  the facade yet; it is reachable through the low-level `models` client.

[Unreleased]: https://github.com/systeampl/syschecks-go/compare/v0.1.1...HEAD
[0.1.1]: https://github.com/systeampl/syschecks-go/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/systeampl/syschecks-go/releases/tag/v0.1.0
