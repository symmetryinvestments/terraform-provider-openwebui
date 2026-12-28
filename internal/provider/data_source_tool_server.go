package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/nickcecere/terraform-provider-openwebui/internal/client"
)

var _ datasource.DataSource = &toolServerDataSource{}
var _ datasource.DataSourceWithConfigure = &toolServerDataSource{}

// toolServerDataSource looks up a single tool server connection by ID.
type toolServerDataSource struct {
	client *client.Client
}

// NewToolServerDataSource constructs a new tool server data source.
func NewToolServerDataSource() datasource.DataSource {
	return &toolServerDataSource{}
}

// Metadata sets the data source type name.
func (d *toolServerDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_tool_server"
}

// Schema defines the tool server data source schema.
func (d *toolServerDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	attrs := toolServerDataSourceAttributes()
	attrs["id"] = schema.StringAttribute{
		Required:    true,
		Description: toolServerAttributeDescriptions["id"],
	}

	resp.Schema = schema.Schema{
		Description: "Looks up an Open WebUI tool server connection (OpenAPI or MCP) by its connection ID.",
		Attributes:  attrs,
	}
}

// Configure assigns the API client.
func (d *toolServerDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	if client, ok := req.ProviderData.(*client.Client); ok {
		d.client = client
	}
}

// Read fetches the connection.
func (d *toolServerDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	if d.client == nil {
		resp.Diagnostics.AddError("Unconfigured API client", "Expected provider to configure the Open WebUI client before using the tool server data source.")
		return
	}

	var id types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("id"), &id)...)
	if resp.Diagnostics.HasError() {
		return
	}

	connections, err := d.client.ListToolServerConnections(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Read tool servers failed", err.Error())
		return
	}

	idx := findToolServerConnection(connections, id.ValueString())
	if idx < 0 {
		resp.Diagnostics.AddError("Tool server not found", fmt.Sprintf("No tool server connection with id %q exists.", id.ValueString()))
		return
	}

	state, diags := flattenToolServerConnection(ctx, d.client, connections[idx])
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// toolServerDataSourceAttributes returns computed attributes describing a tool server connection.
func toolServerDataSourceAttributes() map[string]schema.Attribute {
	desc := toolServerAttributeDescriptions
	str := func(name string, sensitive bool) schema.Attribute {
		return schema.StringAttribute{Computed: true, Sensitive: sensitive, Description: desc[name]}
	}
	boolean := func(name string) schema.Attribute {
		return schema.BoolAttribute{Computed: true, Description: desc[name]}
	}

	return map[string]schema.Attribute{
		"id":                        str("id", false),
		"type":                      str("type", false),
		"url":                       str("url", false),
		"path":                      str("path", false),
		"spec_type":                 str("spec_type", false),
		"spec":                      str("spec", false),
		"auth_type":                 str("auth_type", false),
		"key":                       str("key", true),
		"forward_cookies":           boolean("forward_cookies"),
		"headers":                   schema.MapAttribute{Computed: true, Sensitive: true, ElementType: types.StringType, Description: desc["headers"]},
		"name":                      str("name", false),
		"description":               str("description", false),
		"icon_url":                  str("icon_url", false),
		"show_in_menu":              boolean("show_in_menu"),
		"enable":                    boolean("enable"),
		"function_name_filter_list": str("function_name_filter_list", false),
		"access_grants": schema.ListNestedAttribute{
			Computed:    true,
			Description: desc["access_grants"],
			NestedObject: schema.NestedAttributeObject{
				Attributes: map[string]schema.Attribute{
					"permission":     schema.StringAttribute{Computed: true, Description: "Permission level."},
					"principal_id":   schema.StringAttribute{Computed: true, Description: "Group name or user email/username (or \"*\")."},
					"principal_type": schema.StringAttribute{Computed: true, Description: "Principal type: \"group\" or \"user\"."},
				},
			},
		},
		"oauth_server_url":         str("oauth_server_url", false),
		"oauth_scope":              str("oauth_scope", false),
		"oauth_resource_parameter": str("oauth_resource_parameter", false),
		"oauth_client_id":          str("oauth_client_id", false),
		"oauth_client_secret":      str("oauth_client_secret", true),
		"oauth_client_info":        str("oauth_client_info", true),
	}
}
