## Unreleased

### Added
- `openwebui_tool_server` resource to manage individual tool server connections, including MCP servers. Supports bearer, session, system OAuth, and OAuth 2.1 (dynamic and static) authentication, access grants, headers, function name filters, icon URL, and "show in main menu". OAuth 2.1 clients are registered automatically.
- `openwebui_tool_server` and `openwebui_tool_servers` data sources for reading tool server connections.
- `openwebui_tool_server_verify` now exposes `tool_names` (MCP) and `response_json`, accepts `oauth_server_url` and `forward_cookies`, and no longer requires `path`.
- `openwebui_oauth_client` now supports `client_secret`, `oauth_server_url`, and `oauth_scope`, and exposes `oauth_client_info`.

### Changed (breaking)
- `openwebui_tool_servers_config` connections now use the same first-class attributes as `openwebui_tool_server` (`id`, `name`, `headers`, `enable`, `access_grants`, `icon_url`, OAuth settings, and so on). The `headers_json`, `config_json`, and `info_json` attributes are removed. Existing state is refreshed automatically, but configurations must be updated.
- `openwebui_tool_server_verify` takes `headers` as a map. The `headers_json`, `config_json`, and `info_json` attributes are removed.

## 2.7.2 - 2026-01-27

### Added
- Resources and data sources for tools, pipelines, files, knowledge attachments, admin configs, config import/export, OAuth client registration, and tool server verification.
- Acceptance test scaffolding and admin-focused test cases.
- Admin example configuration plus expanded docs with minimal and full examples.

### Changed
- Provider documentation now clarifies import patterns and highlights sensitive config export/import payloads.

### Fixed
- Model deletion now uses the POST endpoint required by the Open WebUI API.

## 2.0.0 - 2025-09-20

### Added
- GitHub Actions workflow that builds and publishes tagged releases to the Terraform Registry.
- CHANGELOG tracking notable provider updates.

### Changed
- Provider examples now target version `~> 2.0` and demonstrate the structured `params`/`capabilities` attributes.
- Default build version in the `Makefile` set to `2.0.0` for local compilation.

### Removed
- `data_json` / `meta_json` arguments from `openwebui_group` to align with current Open WebUI APIs.

### Fixed
- Prompt commands are normalised with a leading `/` for all API calls, preventing mismatches when creating, reading, or deleting prompts.
- Group member emails are sorted to ensure stable Terraform plans.
- Tests and documentation updated to reflect the newer schema expectations.

## 0.1.0 - 2025-09-20
- Initial experimental release of the Open WebUI Terraform provider.
