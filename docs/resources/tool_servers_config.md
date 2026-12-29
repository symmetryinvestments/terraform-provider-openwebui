---
layout: resource
page_title: "openwebui_tool_servers_config Resource"
sidebar_current: docs-openwebui-resource-tool-servers-config
description: |-
  Manages the complete list of Open WebUI tool server connections.
---

# openwebui_tool_servers_config (Resource)

Replaces the full list of tool server connections (OpenAPI and MCP) in Open WebUI. Connections not listed here are removed.

~> To manage connections one at a time, or alongside connections created in the UI, use [`openwebui_tool_server`](tool_server.md) instead. Do not use both resources.

## Example Usage

### Minimal

```hcl
resource "openwebui_tool_servers_config" "default" {
  connections = [
    {
      url = "https://tools.example.com"
    }
  ]
}
```

### Full

```hcl
resource "openwebui_tool_servers_config" "default" {
  connections = [
    {
      id        = "tools"
      url       = "https://tools.example.com"
      path      = "openapi.json"
      name      = "Tools"
      auth_type = "bearer"
      key       = var.tool_server_token
      headers = {
        "X-Client" = "terraform"
      }
    },
    {
      id           = "github"
      type         = "mcp"
      url          = "https://api.githubcopilot.com/mcp/"
      name         = "GitHub"
      icon_url     = "https://github.githubassets.com/favicons/favicon.svg"
      show_in_menu = true
      auth_type    = "oauth_2.1"

      function_name_filter_list = "search_code,get_file_contents"
      access_grants = [
        { principal_type = "group", principal_id = "Engineering", permission = "read" },
      ]
    }
  ]
}
```

## Argument Reference

* `connections` (Required) – Tool server connections in display order. Each entry accepts the same arguments as the [`openwebui_tool_server`](tool_server.md) resource, except:
  * `id` is optional (default `""`) because OpenAPI connections may omit it. MCP connections require it, and IDs must be unique.
  * Changing `id` updates the entry in place instead of replacing the resource.

Like the per-connection resource, this resource registers OAuth 2.1 clients automatically for connections that use `oauth_2.1` or `oauth_2.1_static` and don't set `oauth_client_info`.

## Attribute Reference

* `id` – Singleton identifier for the tool servers config.

## Import

Tool servers config can be imported with any ID:

```bash
tofu import openwebui_tool_servers_config.default tool_servers
```
