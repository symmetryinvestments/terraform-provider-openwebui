---
layout: data-source
page_title: "openwebui_tool_server Data Source"
sidebar_current: docs-openwebui-data-source-tool-server
description: |-
  Looks up an Open WebUI tool server connection by ID.
---

# openwebui_tool_server (Data Source)

Reads one tool server connection (OpenAPI or MCP) by its connection ID. The read fails if no connection has that ID.

## Example Usage

```hcl
data "openwebui_tool_server" "github" {
  id = "github"
}

output "github_mcp_url" {
  value = data.openwebui_tool_server.github.url
}
```

## Argument Reference

* `id` (Required) – Connection ID (`info.id`).

## Attribute Reference

The data source exports the same attributes as the [`openwebui_tool_server`](../resources/tool_server.md) resource: `type`, `url`, `path`, `spec_type`, `spec`, `auth_type`, `key`, `forward_cookies`, `headers`, `name`, `description`, `icon_url`, `show_in_menu`, `enable`, `function_name_filter_list`, `access_grants`, `oauth_server_url`, `oauth_scope`, `oauth_resource_parameter`, `oauth_client_id`, `oauth_client_secret`, and `oauth_client_info`. `key`, `headers`, `oauth_client_secret`, and `oauth_client_info` are sensitive.
