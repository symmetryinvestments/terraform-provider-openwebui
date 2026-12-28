---
layout: data-source
page_title: "openwebui_tool_servers Data Source"
sidebar_current: docs-openwebui-data-source-tool-servers
description: |-
  Lists Open WebUI tool server connections.
---

# openwebui_tool_servers (Data Source)

Lists all tool server connections (OpenAPI and MCP) in configured order. You can filter by type.

## Example Usage

```hcl
data "openwebui_tool_servers" "mcp" {
  type = "mcp"
}

output "mcp_server_ids" {
  value = data.openwebui_tool_servers.mcp.ids
}
```

## Argument Reference

* `type` (Optional) – Only return connections of this type: `openapi` or `mcp`.

## Attribute Reference

* `ids` – Connection IDs, in the same order as `connections`. A connection without an ID appears as an empty string.
* `connections` – List of connections. Each entry has the same attributes as the [`openwebui_tool_server`](tool_server.md) data source.
