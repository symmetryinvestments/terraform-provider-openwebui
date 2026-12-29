package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/nickcecere/terraform-provider-openwebui/internal/client"
)

var _ datasource.DataSource = &toolServerVerifyDataSource{}
var _ datasource.DataSourceWithConfigure = &toolServerVerifyDataSource{}

// toolServerVerifyDataSource verifies tool server connectivity.
type toolServerVerifyDataSource struct {
	client *client.Client
}

type toolServerVerifyModel struct {
	URL            types.String `tfsdk:"url"`
	Path           types.String `tfsdk:"path"`
	Type           types.String `tfsdk:"type"`
	AuthType       types.String `tfsdk:"auth_type"`
	Key            types.String `tfsdk:"key"`
	Headers        types.Map    `tfsdk:"headers"`
	ForwardCookies types.Bool   `tfsdk:"forward_cookies"`
	OAuthServerURL types.String `tfsdk:"oauth_server_url"`
	Verified       types.Bool   `tfsdk:"verified"`
	ToolNames      types.List   `tfsdk:"tool_names"`
	ResponseJSON   types.String `tfsdk:"response_json"`
}

// NewToolServerVerifyDataSource constructs a new tool server verify data source.
func NewToolServerVerifyDataSource() datasource.DataSource {
	return &toolServerVerifyDataSource{}
}

// Metadata sets the data source type name.
func (d *toolServerVerifyDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_tool_server_verify"
}

// Schema defines the tool server verify schema.
func (d *toolServerVerifyDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	desc := toolServerAttributeDescriptions

	resp.Schema = schema.Schema{
		Description: "Verifies that Open WebUI can reach a tool server (OpenAPI or MCP) with the given settings.",
		Attributes: map[string]schema.Attribute{
			"url": schema.StringAttribute{
				Required:    true,
				Description: desc["url"],
			},
			"path": schema.StringAttribute{
				Optional:    true,
				Description: desc["path"] + " Sent as an empty string when omitted.",
			},
			"type": schema.StringAttribute{
				Optional:    true,
				Description: desc["type"] + " Defaults to `openapi`.",
				Validators:  []validator.String{stringvalidator.OneOf(toolServerTypes...)},
			},
			"auth_type": schema.StringAttribute{
				Optional:    true,
				Description: desc["auth_type"] + " For the OAuth 2.1 types only OAuth discovery is checked.",
				Validators:  []validator.String{stringvalidator.OneOf(toolServerAuthTypes...)},
			},
			"key": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: desc["key"],
			},
			"headers": schema.MapAttribute{
				Optional:    true,
				Sensitive:   true,
				ElementType: types.StringType,
				Description: desc["headers"],
			},
			"forward_cookies": schema.BoolAttribute{
				Optional:    true,
				Description: desc["forward_cookies"],
			},
			"oauth_server_url": schema.StringAttribute{
				Optional:    true,
				Description: desc["oauth_server_url"] + " Used for OAuth 2.1 discovery.",
			},
			"verified": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the tool server verification succeeded.",
			},
			"tool_names": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "Names of the tools reported by an MCP server. Null for OpenAPI servers and OAuth discovery.",
			},
			"response_json": schema.StringAttribute{
				Computed:    true,
				Description: "Raw verification response: the OpenAPI document, MCP tool specs (`specs`), or OAuth server metadata (`oauth_server_metadata`).",
			},
		},
	}
}

// Configure assigns the API client.
func (d *toolServerVerifyDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	if client, ok := req.ProviderData.(*client.Client); ok {
		d.client = client
	}
}

// Read verifies tool server connectivity.
func (d *toolServerVerifyDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	if d.client == nil {
		resp.Diagnostics.AddError("Unconfigured API client", "Expected provider to configure the Open WebUI client before using the tool server verify data source.")
		return
	}

	var config toolServerVerifyModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// auth_type, key, and config are required (nullable) fields in the API schema.
	connection := map[string]any{
		"url":       config.URL.ValueString(),
		"path":      config.Path.ValueString(),
		"auth_type": nil,
		"key":       nil,
		"config":    nil,
	}
	if s, ok := knownString(config.Type); ok {
		connection["type"] = s
	}
	if s, ok := knownString(config.AuthType); ok {
		connection["auth_type"] = s
	}
	if s, ok := knownString(config.Key); ok {
		connection["key"] = s
	}
	if !config.ForwardCookies.IsNull() && !config.ForwardCookies.IsUnknown() {
		connection["forward_cookies"] = config.ForwardCookies.ValueBool()
	}
	if !config.Headers.IsNull() && !config.Headers.IsUnknown() {
		var headers map[string]string
		resp.Diagnostics.Append(config.Headers.ElementsAs(ctx, &headers, false)...)
		connection["headers"] = headers
	}
	if s, ok := knownString(config.OAuthServerURL); ok {
		connection["info"] = map[string]any{"oauth_server_url": s}
	}
	if resp.Diagnostics.HasError() {
		return
	}

	result, err := d.client.VerifyToolServer(ctx, connection)
	if err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("url"), "Verify tool server failed", err.Error())
		return
	}

	responseJSON, err := encodeOptionalJSON(result)
	if err != nil {
		resp.Diagnostics.AddError("Serialize verification response", err.Error())
		return
	}

	state := config
	state.Verified = types.BoolValue(true)
	state.ResponseJSON = responseJSON
	state.ToolNames = types.ListNull(types.StringType)
	if specs, ok := result["specs"].([]any); ok {
		names := make([]string, 0, len(specs))
		for _, spec := range specs {
			if obj, ok := spec.(map[string]any); ok {
				if name, ok := obj["name"].(string); ok {
					names = append(names, name)
				}
			}
		}
		list, diags := types.ListValueFrom(ctx, types.StringType, names)
		resp.Diagnostics.Append(diags...)
		state.ToolNames = list
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
