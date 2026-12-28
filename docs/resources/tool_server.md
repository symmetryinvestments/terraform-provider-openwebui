---
layout: resource
page_title: "openwebui_tool_server Resource"
sidebar_current: docs-openwebui-resource-tool-server
description: |-
  Manages a single Open WebUI tool server connection (OpenAPI or MCP).
---

# openwebui_tool_server (Resource)

Manages one entry in Open WebUI's tool server connections (**Admin Settings → Integrations → Manage Tool Servers**). Use it to add, update, and remove MCP servers and OpenAPI tool servers individually.

Open WebUI stores every connection in one list. This resource reads the list, changes only its own entry (matched by `id`), and writes the list back. It leaves other connections, including ones added in the UI, unchanged.

~> **Do not combine** this resource with `openwebui_tool_servers_config`. That resource replaces the whole list and removes connections managed here.

## Example Usage

### MCP server with a bearer token

```hcl
resource "openwebui_tool_server" "github" {
  id           = "github"
  type         = "mcp"
  url          = "https://api.githubcopilot.com/mcp/"
  name         = "GitHub"
  icon_url     = "https://github.githubassets.com/favicons/favicon.svg"
  show_in_menu = true
  auth_type    = "bearer"
  key          = var.github_token

  access_grants = [
    { principal_type = "group", principal_id = "Engineering", permission = "read" },
  ]
}
```

### MCP server with OAuth 2.1 (dynamic client registration)

```hcl
resource "openwebui_tool_server" "notion" {
  id        = "notion"
  type      = "mcp"
  url       = "https://mcp.notion.com/mcp"
  name      = "Notion"
  auth_type = "oauth_2.1"

  access_grants = [
    { principal_type = "user", principal_id = "*", permission = "read" },
  ]
}
```

When `auth_type` is `oauth_2.1` or `oauth_2.1_static`, the provider registers the OAuth client through Open WebUI, as the **Register Client** button does, and stores the encrypted result in `oauth_client_info`. It registers again when `id`, `type`, `url`, `auth_type`, or an `oauth_*` setting changes. Each user still authorizes the connection in the Open WebUI UI.

### MCP server with static OAuth 2.1 credentials

```hcl
resource "openwebui_tool_server" "internal" {
  id                  = "internal-tools"
  type                = "mcp"
  url                 = "https://tools.internal.example.com/mcp"
  name                = "Internal Tools"
  auth_type           = "oauth_2.1_static"
  oauth_client_id     = var.oauth_client_id
  oauth_client_secret = var.oauth_client_secret
  oauth_server_url    = "https://login.example.com"
  oauth_scope         = "tools.read"
}
```

### OpenAPI tool server

```hcl
resource "openwebui_tool_server" "weather" {
  id        = "weather"
  url       = "https://weather-tools.example.com"
  path      = "openapi.json"
  name      = "Weather"
  auth_type = "session"

  function_name_filter_list = "get_forecast,!delete_station"
  headers = {
    "X-Client" = "open-webui"
  }
}
```

## Argument Reference

* `id` (Required, forces replacement) – Connection ID, stored as `info.id`. Must not contain `:` or `|`. MCP tools are referenced as `server:mcp:<id>`.
* `url` (Required) – Server URL. For MCP, use the full streamable HTTP endpoint. The provider does not strip trailing slashes.
* `type` (Optional) – `openapi` (default) or `mcp`.
* `path` (Optional) – OpenAPI spec path relative to `url`. Defaults to `openapi.json`. Ignored for MCP.
* `spec_type` (Optional) – `url` (default) or `json`.
* `spec` (Optional) – Inline OpenAPI spec JSON when `spec_type = "json"`.
* `auth_type` (Optional) – `none` (default), `bearer`, `session`, `system_oauth`, `oauth_2.1`, or `oauth_2.1_static`. The OAuth 2.1 types require `type = "mcp"`.
* `key` (Optional, Sensitive) – Bearer token for `auth_type = "bearer"`.
* `forward_cookies` (Optional) – Forward user cookies to the server (OpenAPI only). Defaults to `false`.
* `headers` (Optional, Sensitive) – Map of extra HTTP headers.
* `name` (Optional) – Display name.
* `description` (Optional) – Description.
* `icon_url` (Optional) – Icon shown for the server in the chat `+` menu and on the input chip. Accepts an image URL or a `data:` URI.
* `show_in_menu` (Optional) – List the server directly in the chat `+` menu instead of under the Tools submenu. Defaults to `false`.
* `enable` (Optional) – Whether the connection is enabled. Defaults to `true`.
* `function_name_filter_list` (Optional) – Comma-separated tool names to allow. Prefix a name with `!` to block it. Empty allows all.
* `access_grants` (Optional) – Who can use the connection. **An empty list (the default) limits the connection to admins.** Each entry has:
  * `principal_type` – `user` or `group`.
  * `principal_id` – Group name, user email or username, or `*` for all users.
  * `permission` – `read` or `write`.
* `oauth_server_url` (Optional) – OAuth authorization server URL, if it differs from `url`.
* `oauth_scope` (Optional) – OAuth scope to request.
* `oauth_resource_parameter` (Optional) – `auto`, `include`, or `omit`. If unset, Open WebUI uses `auto`.
* `oauth_client_id` (Optional) – Static OAuth client ID. Required for `oauth_2.1_static`.
* `oauth_client_secret` (Optional, Sensitive) – Static OAuth client secret. Required for `oauth_2.1_static`.
* `oauth_client_info` (Optional, Computed, Sensitive) – Encrypted OAuth client registration blob. Leave unset to have the provider register the client.

## Import

Import a connection by its ID:

```bash
tofu import openwebui_tool_server.github github
```

The provider can't import connections with an empty ID, such as some older OpenAPI connections. Give them an ID in the UI first.
