---
layout: data-source
page_title: "openwebui_tool_server_verify Data Source"
sidebar_current: docs-openwebui-data-source-tool-server-verify
description: |-
  Verifies Open WebUI tool server connectivity.
---

# openwebui_tool_server_verify (Data Source)

Checks that Open WebUI can reach a tool server with the given settings, like the **Verify Connection** button in the UI. The read fails if verification fails.

## Example Usage

### OpenAPI

```hcl
data "openwebui_tool_server_verify" "server" {
  url  = "https://tools.example.com"
  path = "openapi.json"
}
```

### MCP

```hcl
data "openwebui_tool_server_verify" "mcp" {
  url       = "https://mcp.example.com/mcp"
  type      = "mcp"
  auth_type = "bearer"
  key       = var.mcp_token
  headers = {
    "X-Client" = "terraform"
  }
}

output "mcp_tools" {
  value = data.openwebui_tool_server_verify.mcp.tool_names
}
```

### MCP OAuth 2.1 discovery

```hcl
data "openwebui_tool_server_verify" "oauth" {
  url              = "https://mcp.example.com/mcp"
  type             = "mcp"
  auth_type        = "oauth_2.1"
  oauth_server_url = "https://login.example.com"
}
```

## Argument Reference

* `url` (Required) – Tool server URL.
* `path` (Optional) – OpenAPI spec path. MCP doesn't use it.
* `type` (Optional) – `openapi` (default) or `mcp`.
* `auth_type` (Optional) – `none`, `bearer`, `session`, `system_oauth`, `oauth_2.1`, or `oauth_2.1_static`. For the OAuth 2.1 types, only OAuth discovery is checked.
* `key` (Optional, Sensitive) – Bearer token for `auth_type = "bearer"`.
* `headers` (Optional, Sensitive) – Map of extra HTTP headers.
* `forward_cookies` (Optional) – Forward user cookies (OpenAPI only).
* `oauth_server_url` (Optional) – OAuth authorization server URL used for discovery, if it differs from `url`.

## Attribute Reference

* `verified` – Always `true`. The read fails if verification fails.
* `tool_names` – Tool names reported by an MCP server. Null for OpenAPI servers and OAuth discovery.
* `response_json` – Raw verification response: the OpenAPI document, `{"status": true, "specs": [...]}` for MCP, or `{"status": true, "oauth_server_metadata": {...}}` for OAuth discovery.

## Notes

* Verification is a live API call that runs on every plan.
