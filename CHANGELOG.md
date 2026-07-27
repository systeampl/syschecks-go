# Changelog

All notable changes to this project are documented here. The format is based on
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project
adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.1.0]

Initial release.

### Added
- Typed HTTP core and models generated from the curated Syschecks OpenAPI spec
  (272 operations across 23 resource namespaces).
- Fluent resource facade: `sc.<Resource>.<Operation>(ctx, ...)`.
- Bearer-token authentication, configurable HTTP client and per-request editors.
- `*syschecks.Error` for unexpected (non-2xx) HTTP statuses.

[Unreleased]: https://github.com/systeampl/syschecks-go/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/systeampl/syschecks-go/releases/tag/v0.1.0
