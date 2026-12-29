package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// TestAccToolServer exercises openwebui_tool_server and the tool server data sources.
//
// Prerequisites: TF_ACC=1, OPENWEBUI_TOKEN (admin), optionally OPENWEBUI_ENDPOINT.
// The connections are created disabled and point at unreachable URLs, so no
// real tool server is needed. Do not run this alongside tests that manage
// openwebui_tool_servers_config, which replaces the whole connection list.
func TestAccToolServer(t *testing.T) {
	suffix := acctest.RandStringFromCharSet(8, acctest.CharSetAlphaNum)
	mcpID := "tfacc-mcp-" + suffix
	openapiID := "tfacc-openapi-" + suffix

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccToolServerConfig(mcpID, openapiID, "MCP Test", "search"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("openwebui_tool_server.mcp", "id", mcpID),
					resource.TestCheckResourceAttr("openwebui_tool_server.mcp", "type", "mcp"),
					resource.TestCheckResourceAttr("openwebui_tool_server.mcp", "auth_type", "bearer"),
					resource.TestCheckResourceAttr("openwebui_tool_server.mcp", "enable", "false"),
					resource.TestCheckResourceAttr("openwebui_tool_server.mcp", "headers.X-Team", "eng"),
					resource.TestCheckResourceAttr("openwebui_tool_server.mcp", "show_in_menu", "true"),
					resource.TestCheckResourceAttr("openwebui_tool_server.mcp", "icon_url", "data:image/svg+xml;base64,PHN2Zy8+"),
					resource.TestCheckResourceAttr("openwebui_tool_server.openapi", "show_in_menu", "false"),
					resource.TestCheckNoResourceAttr("openwebui_tool_server.openapi", "icon_url"),
					resource.TestCheckResourceAttr("openwebui_tool_server.mcp", "access_grants.#", "1"),
					resource.TestCheckResourceAttr("openwebui_tool_server.mcp", "access_grants.0.principal_id", "*"),
					resource.TestCheckResourceAttr("openwebui_tool_server.openapi", "type", "openapi"),
					resource.TestCheckResourceAttr("openwebui_tool_server.openapi", "path", "openapi.json"),
					resource.TestCheckResourceAttr("openwebui_tool_server.openapi", "auth_type", "none"),
					resource.TestCheckResourceAttr("openwebui_tool_server.openapi", "access_grants.#", "0"),
					resource.TestCheckResourceAttr("data.openwebui_tool_server.mcp", "name", "MCP Test"),
					resource.TestCheckResourceAttr("data.openwebui_tool_server.mcp", "function_name_filter_list", "search"),
					resource.TestCheckTypeSetElemAttr("data.openwebui_tool_servers.mcp", "ids.*", mcpID),
				),
			},
			{
				Config: testAccToolServerConfig(mcpID, openapiID, "MCP Renamed", "search,!delete"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("openwebui_tool_server.mcp", "name", "MCP Renamed"),
					resource.TestCheckResourceAttr("openwebui_tool_server.mcp", "function_name_filter_list", "search,!delete"),
					resource.TestCheckResourceAttr("openwebui_tool_server.openapi", "name", ""),
				),
			},
			{
				ResourceName:      "openwebui_tool_server.mcp",
				ImportState:       true,
				ImportStateId:     mcpID,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccToolServerConfig(mcpID, openapiID, name, filter string) string {
	return fmt.Sprintf(`%s
resource "openwebui_tool_server" "mcp" {
  id                        = %q
  type                      = "mcp"
  url                       = "http://127.0.0.1:9/mcp"
  name                      = %q
  description               = "Terraform acceptance test"
  icon_url                  = "data:image/svg+xml;base64,PHN2Zy8+"
  show_in_menu              = true
  auth_type                 = "bearer"
  key                       = "not-a-real-token"
  enable                    = false
  function_name_filter_list = %q
  headers = {
    "X-Team" = "eng"
  }
  access_grants = [
    { principal_type = "user", principal_id = "*", permission = "read" },
  ]
}

resource "openwebui_tool_server" "openapi" {
  id     = %q
  url    = "http://127.0.0.1:9"
  enable = false
}

data "openwebui_tool_server" "mcp" {
  id         = openwebui_tool_server.mcp.id
  depends_on = [openwebui_tool_server.mcp, openwebui_tool_server.openapi]
}

data "openwebui_tool_servers" "mcp" {
  type       = "mcp"
  depends_on = [openwebui_tool_server.mcp, openwebui_tool_server.openapi]
}
`, testAccProviderConfig(), mcpID, name, filter, openapiID)
}
