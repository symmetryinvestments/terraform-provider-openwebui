package provider

import (
	"context"
	"fmt"
	"regexp"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/nickcecere/terraform-provider-openwebui/internal/client"
)

var _ resource.Resource = &toolServersConfigResource{}
var _ resource.ResourceWithConfigure = &toolServersConfigResource{}
var _ resource.ResourceWithImportState = &toolServersConfigResource{}
var _ resource.ResourceWithValidateConfig = &toolServersConfigResource{}
var _ resource.ResourceWithModifyPlan = &toolServersConfigResource{}

// optionalToolServerIDPattern allows an empty ID (OpenAPI connections may omit it).
var optionalToolServerIDPattern = regexp.MustCompile(`^[^:|]*$`)

// toolServersConfigResource manages the complete tool server connection list.
type toolServersConfigResource struct {
	client *client.Client
}

type toolServersConfigModel struct {
	ID          types.String      `tfsdk:"id"`
	Connections []toolServerModel `tfsdk:"connections"`
}

// NewToolServersConfigResource constructs a new tool servers config resource.
func NewToolServersConfigResource() resource.Resource {
	return &toolServersConfigResource{}
}

// Metadata sets the resource type name.
func (r *toolServersConfigResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_tool_servers_config"
}

// Schema defines the tool servers config schema.
func (r *toolServersConfigResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	connAttrs := toolServerResourceAttributes()
	connAttrs["id"] = schema.StringAttribute{
		Optional:    true,
		Computed:    true,
		Default:     stringdefault.StaticString(""),
		Description: toolServerAttributeDescriptions["id"] + " Required for MCP connections.",
		Validators: []validator.String{
			stringvalidator.RegexMatches(optionalToolServerIDPattern, "must not contain ':' or '|'"),
		},
	}

	resp.Schema = schema.Schema{
		Description: "Manages the complete list of Open WebUI tool server connections (OpenAPI and MCP). Connections not listed are removed.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "Singleton identifier for the tool servers config.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"connections": schema.ListNestedAttribute{
				Required:     true,
				Description:  "Tool server connections, in display order.",
				NestedObject: schema.NestedAttributeObject{Attributes: connAttrs},
			},
		},
	}
}

// Configure assigns the API client.
func (r *toolServersConfigResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	if client, ok := req.ProviderData.(*client.Client); ok {
		r.client = client
	}
}

// knownConnections reads the connections list when it is fully known.
func knownConnections(ctx context.Context, get func(context.Context, path.Path, any) diag.Diagnostics, diags *diag.Diagnostics) ([]toolServerModel, bool) {
	var list types.List
	diags.Append(get(ctx, path.Root("connections"), &list)...)
	if diags.HasError() || list.IsNull() || list.IsUnknown() {
		return nil, false
	}

	var conns []toolServerModel
	diags.Append(list.ElementsAs(ctx, &conns, false)...)
	return conns, !diags.HasError()
}

// ValidateConfig enforces per-connection constraints and unique IDs.
func (r *toolServersConfigResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	conns, ok := knownConnections(ctx, req.Config.GetAttribute, &resp.Diagnostics)
	if !ok {
		return
	}

	seen := map[string]int{}
	for i, conn := range conns {
		base := path.Root("connections").AtListIndex(i)
		validateToolServerModel(conn, base, &resp.Diagnostics)

		id, known := knownString(conn.ID)
		if !known || id == "" {
			continue
		}
		if first, dup := seen[id]; dup {
			resp.Diagnostics.AddAttributeError(base.AtName("id"), "Duplicate connection ID",
				fmt.Sprintf("Connection ID %q is also used by connections[%d].", id, first))
			continue
		}
		seen[id] = i
	}
}

// ModifyPlan decides, per connection, when OAuth clients must be (re-)registered.
func (r *toolServersConfigResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() {
		return
	}

	planConns, ok := knownConnections(ctx, req.Plan.GetAttribute, &resp.Diagnostics)
	if !ok {
		return
	}
	cfgConns, ok := knownConnections(ctx, req.Config.GetAttribute, &resp.Diagnostics)
	if !ok || len(cfgConns) != len(planConns) {
		return
	}

	priorByID := map[string]*toolServerModel{}
	if !req.State.Raw.IsNull() {
		stateConns, _ := knownConnections(ctx, req.State.GetAttribute, &resp.Diagnostics)
		for i := range stateConns {
			if id := stateConns[i].ID.ValueString(); id != "" {
				priorByID[id] = &stateConns[i]
			}
		}
	}

	for i, conn := range planConns {
		var prior *toolServerModel
		if id, known := knownString(conn.ID); known && id != "" {
			prior = priorByID[id]
		}
		value := plannedOAuthClientInfo(conn, cfgConns[i].OAuthClientInfo, prior)
		target := path.Root("connections").AtListIndex(i).AtName("oauth_client_info")
		resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, target, value)...)
	}
}

// Create replaces the tool server list.
func (r *toolServersConfigResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	if r.client == nil {
		resp.Diagnostics.AddError("Unconfigured API client", "Expected provider to configure the Open WebUI client before managing tool servers config.")
		return
	}

	var plan toolServersConfigModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	state, diags := applyToolServersConfig(ctx, r.client, plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Read refreshes the tool server list.
func (r *toolServersConfigResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	if r.client == nil {
		resp.Diagnostics.AddError("Unconfigured API client", "Expected provider to configure the Open WebUI client before managing tool servers config.")
		return
	}

	connections, err := r.client.ListToolServerConnections(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Read tool servers config failed", err.Error())
		return
	}

	state, diags := flattenToolServersConfig(ctx, r.client, connections)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update replaces the tool server list.
func (r *toolServersConfigResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	if r.client == nil {
		resp.Diagnostics.AddError("Unconfigured API client", "Expected provider to configure the Open WebUI client before managing tool servers config.")
		return
	}

	var plan toolServersConfigModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	state, diags := applyToolServersConfig(ctx, r.client, plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Delete removes the resource from state without changing remote configuration.
func (r *toolServersConfigResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	if r.client == nil {
		resp.Diagnostics.AddError("Unconfigured API client", "Expected provider to configure the Open WebUI client before managing tool servers config.")
		return
	}
}

// ImportState maps import identifiers onto the id attribute.
func (r *toolServersConfigResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func applyToolServersConfig(ctx context.Context, apiClient *client.Client, plan toolServersConfigModel) (toolServersConfigModel, diag.Diagnostics) {
	var diags diag.Diagnostics

	for i := range plan.Connections {
		target := path.Root("connections").AtListIndex(i).AtName("oauth_client_info")
		ensureToolServerOAuthClientInfo(ctx, apiClient, &plan.Connections[i], target, &diags)
	}
	if diags.HasError() {
		return toolServersConfigModel{}, diags
	}

	stored, err := apiClient.UpdateToolServerConnections(ctx, func(current []map[string]any) ([]map[string]any, error) {
		// Keep unmanaged keys (for example ones added by newer UI versions) on matching connections.
		existingByID := map[string]map[string]any{}
		for _, conn := range current {
			if id := client.ToolServerConnectionID(conn); id != "" {
				existingByID[id] = conn
			}
		}

		result := make([]map[string]any, 0, len(plan.Connections))
		for _, m := range plan.Connections {
			var existing map[string]any
			if id := m.ID.ValueString(); id != "" {
				existing = existingByID[id]
			}
			result = append(result, buildToolServerConnection(ctx, apiClient, m, existing, &diags))
		}
		if diags.HasError() {
			return nil, fmt.Errorf("invalid tool server configuration")
		}
		return result, nil
	})
	if diags.HasError() {
		return toolServersConfigModel{}, diags
	}
	if err != nil {
		diags.AddError("Update tool servers config failed", err.Error())
		return toolServersConfigModel{}, diags
	}

	state, flattenDiags := flattenToolServersConfig(ctx, apiClient, stored)
	diags.Append(flattenDiags...)
	return state, diags
}

func flattenToolServersConfig(ctx context.Context, apiClient *client.Client, connections []map[string]any) (toolServersConfigModel, diag.Diagnostics) {
	var diags diag.Diagnostics

	state := toolServersConfigModel{
		ID:          types.StringValue("tool_servers"),
		Connections: make([]toolServerModel, 0, len(connections)),
	}
	for _, conn := range connections {
		m, d := flattenToolServerConnection(ctx, apiClient, conn)
		diags.Append(d...)
		state.Connections = append(state.Connections, m)
	}

	return state, diags
}
