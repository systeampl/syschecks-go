# Changelog

All notable changes to this project are documented here. The format is based on
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project
adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.8.0] - 2026-12-26

### Added
- Postmortems: review before publishing (`RequestReview`, `GetReview`, `SetApproval`, `AddComment`,
  `DeleteComment`, `RemoveReviewer`), publishing on a status page (`PublishOnStatusPage`,
  `ListPublications`, `RemoveFromStatusPage`), `CustomerPreview`, and `ExportPostmortemParams.Audience`.
- `ActionItems.CreateJiraTicket` creates a Jira ticket from an action item.
- `StatusPages.GetPrivatePostmortems` and `GetPrivatePostmortem`.
- `Organizations.ListOrgAgentRegistrationTokens` and `RevokeOrgAgentRegistrationToken`.
- `ListChecksParams` and the check, cover request, project and service models have the fields the
  server added since 0.7.0.

### Breaking Changes
- `models.CoverRequestCreate`: `StartTime` and `EndTime` are now `*string`, because an urgent
  request has no times.

## [0.7.0] - 2026-12-21

Regenerated from the curated OpenAPI spec on `pawel-cygal/healtchecks` main
(`tools/openapi/syschecks-openapi.json`, after PR #599). This is a minor release with
breaking changes to some generated signatures (see Breaking Changes).

### Added
- **Run Now**: `Checks.RunCheckNow` now returns `*models.CheckRunNowResponse` (`RunId`, `Status`,
  `RequestedAt`, `DeadlineAt`, `Locations`); new `Checks.GetCheckRun` (`*models.CheckRunResponse`
  with `Result` / `Error`) and the hand-written `Checks.WaitForCheckRun(ctx, checkId, runId,
  *RunWaitOptions)` that polls until `succeeded`, `failed` or `timeout`, waits `RetryAfter` on a
  rate-limited poll, and returns an error wrapping `ErrRunWaitTimeout` with the last run after
  the timeout. `PollInterval` has a 3 s floor (`MinRunPollInterval`; the status endpoint allows 30
  requests a minute). Plus `CheckRunTerminal`, `DefaultRunWaitTimeout`, `DefaultRunPollInterval`.
- `Error.RetryAfter` (from `Retry-After`, seconds or HTTP date, falling back to the body's
  `retry_after`), `Error.RateLimited()` (HTTP 429) and `Error.Detail()` (the API message). Set for
  every endpoint, so any 429 (Run Now cooldown, pending run, per-user or per-organization limits,
  or the general API rate limit) tells the caller when to retry.
- `CloudStatus.GetCloudStatusHistory` with `models.CloudStatusHistoryResponse`.
- `models.CheckResponse`: `BadgeId`, `EffectiveInterval`, `EscalationPolicyName` and other fields
  the backend added since 0.6.2; report period enums (`ReportGenerateRequestPeriod`,
  `ScheduledReportCreatePeriod`, `ScheduledReportUpdatePeriod`).

### Breaking Changes
- `Checks.RunCheckNow` returns `*models.CheckRunNowResponse` instead of `json.RawMessage`.
- New optional query parameters add a `params` argument (pass `nil` for the old behaviour):
  `NotificationChannels.DeleteChannel` / `UpdateChannel` (`acknowledge_zero_routes`),
  `Organizations.RemoveMember` / `UpdateMemberRole` (`force`, superadmin only).


## [0.6.2] - 2026-12-12

Regenerated from the fail-closed curated OpenAPI spec (`healtchecks/tools/openapi/syschecks-openapi.json`, `backend_source_sha: c517771afda6a14301eb6e105db057afb4fbc66e`, `curated_sha256: 6296a0c86cc5d24488456d9921aefa1b6fff31fbcb6fabdc1108521ce2569d45`).

### Added
- `models.CheckCreate.EscalationPolicyId` (`escalation_policy_id`) so checks can be assigned an active organization escalation policy at creation time (`POST /api/checks/`).
- Bumped `syschecks.Version` (`User-Agent`) to `"0.6.2"`.

## [0.6.1]

### Fixed
- Updated `README.md`, `doc.go`, `client.go` comments, and test fixtures to use the canonical `https://syschecks.com` API root and `pat_...` personal access token prefix instead of the non-existent `api` subdomain and `sk` prefix.
- Added a unit test and CI guard that fail if the non-existent `api` subdomain or `sk` token prefix reappears in repository files.
- Bumped `syschecks.Version` (`User-Agent`) to `"0.6.1"`.

## [0.6.0]

Regenerated from the fail-closed curated OpenAPI spec (`healtchecks/tools/openapi/syschecks-openapi.json`, `backend_source_sha: 092977b31a4501727e6a0468b49be86a3de856b4`, `curated_sha256: 23378ac9c04f8eb9bdc664a21b3e1895aa75919660165f460d9b219628104c7a`).

### Breaking Changes
- **Removed non-SDK / internal / public-web / credential-minting surfaces** under the fail-closed curation policy:
  - Removed the `Metrics` namespace (`GET /api/metrics/{metrics_key}` token-in-URL and project metrics-key management).
  - Removed `Profile.UpdatePassword`, `Checks.RotateCheckUuid`, `NotificationChannels.RotateWebhookSecret`, `NotificationChannels.TestSmtpConnection`, `Organizations` PAT token/invitation/import/export/transfer routes, `Incidents` token-in-URL ACK routes, `Postmortems` public share routes, and anonymous `/api/status-pages/public/*` / `by-domain` routes.
- **Renamed schema:** `MaintenanceWindowResponse` was renamed to `MaintenanceWindowOut` by the backend (`Maintenance` methods now return `*models.MaintenanceWindowOut`). A deprecated Go type alias `models.MaintenanceWindowResponse = models.MaintenanceWindowOut` is provided for source compatibility during v0.6.x.
- **Strict playbook schemas:** `PlaybookCreate` and `PlaybookUpdate` now use typed `PlaybookConditions` (`{logic, conditions}` with operator enum) instead of untyped maps, and the backend rejects unknown keys (`additionalProperties: false`).
- **Nullable on-call participant `UserId`:** `ParticipantSchema.UserId`, `OncallScheduleParticipantResponse.UserId`, and `OncallScheduleLayerParticipantResponse.UserId` are now `*int` to represent pending invited members (`pending_membership_id`).
- **Updated return type:** `ContactMethods.CreateContactMethod` now returns `*models.ContactMethodCreatedResponse` (which includes `verification_sent`) instead of `*models.ContactMethodResponse`. Update callers/helpers typed against `*models.ContactMethodResponse` to accept `*models.ContactMethodCreatedResponse` (all base contact-method fields are preserved).
- **Updated method signatures:** `StatusPages.GetDomainStatus`, `StatusPages.VerifyCustomDomain`, `WarRooms.TestWarroomBot`, and `Incidents.ListIncidents` accept new query parameter structs (`check_live`, `provider`, `check_id`).

### Added
- `CheckCreate` / `CheckUpdate` / `CheckResponse`: `bot_ua_comparison_enabled`, `bot_ua_interval`, `geo_excluded_locations` (now also on create), plus `Checks.BulkCheckAction`, `GetCheckHeatmap`, `GetRegionPercentiles`, `GetCheckAgentEvents`, `GetPingSource`, `GetStatusGrid`.
- `StatusPageCreate` / `StatusPageUpdate` / `StatusPageResponse`: `organization_id` (on create), `accent_color`, `theme`, `custom_domain_warning`, optional `check_ids`, plus Status Pages v2 components, component groups, incidents, maintenance announcements, and chat subscribers.
- `OrganizationSettingsResponse` / `OrganizationSettingsUpdate`: `uptime_exclude_maintenance`, `slo_exclude_maintenance`, `warroom_jitsi_base_url`, `warroom_msteams_organizer_user_id`.
- `EscalationPolicy*`: `reminder_interval_minutes`.
- `MaintenanceWindowCreate` / `Update` / `Out`: `show_on_status_page`, `managed_by_status_page_id`.
- `Schedule*` / `Layer*`: `rotation_start`, `rotation_end`, `rotation_length`, `rotation_unit`, `pending_membership_id`.
- `IntegrationKeys.UpdateIntegrationKey` (`PATCH`) and `alert_timeout_seconds`.
- `PlaybookCreate.IsActive`.
- Bumped `syschecks.Version` (`User-Agent`) to `"0.6.0"`.

## [0.5.0]

### Added
- Selector-scoped content matching (DOM assertions) on `CheckCreate`, `CheckUpdate`
  and `CheckResponse`: `content_match_selector`, `content_match_extract` and
  `content_match_attribute`. `content_match_type` additionally accepts `equals`,
  `exists` and `not_exists`; those three require a selector, as does any use of
  `content_match_extract`/`content_match_attribute` (enforced by the API).
- `Checks.AcknowledgeCheckSlo` for `POST /api/checks/{check_id}/slo/acknowledge`.

## [0.4.0]

### Changed
- **Breaking:** `Checks.ListChecks` returns `*[]models.CheckResponse` instead of
  `json.RawMessage`. Consumers decoding the raw payload themselves must drop that step.

### Added
- Content monitoring fields: `content_change_enabled`, `content_change_severity`,
  `content_ignore_patterns`, `geo_content_consistency_enabled`.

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

[Unreleased]: https://github.com/systeampl/syschecks-go/compare/v0.8.0...HEAD
[0.8.0]: https://github.com/systeampl/syschecks-go/compare/v0.7.0...v0.8.0
[0.7.0]: https://github.com/systeampl/syschecks-go/compare/v0.6.2...v0.7.0
[0.1.1]: https://github.com/systeampl/syschecks-go/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/systeampl/syschecks-go/releases/tag/v0.1.0
