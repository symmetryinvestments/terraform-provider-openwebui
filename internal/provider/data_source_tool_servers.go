package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/nickcecere/terraform-provider-openwebui/internal/client"
)

var _ datasource.DataSource = &toolServersDataSource{}
var _ datasource.DataSourceWithConfigure = &toolServersDataSource{}

// toolServersDataSource lists all tool server connections.
type toolServersDataSource struct {
	client *client.Client
}

type toolServersDataSourceModel struct {
	Type        types.String      `tfsdk:"type"`
	IDs         types.List        `tfsdk:"ids"`
	Connections []toolServerModel `tfsdk:"connections"`
}

// NewToolServersDataSource constructs a new tool servers data source.
func NewToolServersDataSource() datasource.DataSource {
	return &toolServersDataSource{}
}

// Metadata sets the data source type name.
func (d *toolServersDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_tool_servers"
}

// Schema defines the tool servers data source schema.
func (d *toolServersDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Lists Open WebUI tool server connections (OpenAPI and MCP) in configured order.",
		Attributes: map[string]schema.Attribute{
			"type": schema.StringAttribute{
				Optional:    true,
				Description: "Only return connections of this type (`openapi` or `mcp`).",
			},
			"ids": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "Connection IDs of the returned connections (empty strings for connections without an ID).",
			},
			"connections": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Tool server connections.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: toolServerDataSourceAttributes(),
				},
			},
		},
	}
}

// Configure assigns the API client.
func (d *toolServersDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	if client, ok := req.ProviderData.(*client.Client); ok {
		d.client = client
	}
}

// Read lists the connections.
func (d *toolServersDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	if d.client == nil {
		resp.Diagnostics.AddError("Unconfigured API client", "Expected provider to configure the Open WebUI client before using the tool servers data source.")
		return
	}

	var state toolServersDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	connections, err := d.client.ListToolServerConnections(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Read tool servers failed", err.Error())
		return
	}

	filter, filtered := knownString(state.Type)
	state.Connections = make([]toolServerModel, 0, len(connections))
	ids := make([]string, 0, len(connections))
	for _, conn := range connections {
		m, diags := flattenToolServerConnection(ctx, d.client, conn)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		if filtered && m.Type.ValueString() != filter {
			continue
		}
		state.Connections = append(state.Connections, m)
		ids = append(ids, m.ID.ValueString())
	}

	idList, diags := types.ListValueFrom(ctx, types.StringType, ids)
	resp.Diagnostics.Append(diags...)
	state.IDs = idList

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
