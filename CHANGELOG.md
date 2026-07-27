# Changelog

All notable changes to this project are documented here. The format is based on
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project
adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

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
