package provider

import (
	"context"
	"errors"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"

	"github.com/nickcecere/terraform-provider-openwebui/internal/client"
)

var _ resource.Resource = &toolServerResource{}
var _ resource.ResourceWithConfigure = &toolServerResource{}
var _ resource.ResourceWithImportState = &toolServerResource{}
var _ resource.ResourceWithValidateConfig = &toolServerResource{}
var _ resource.ResourceWithModifyPlan = &toolServerResource{}

var errToolServerExists = errors.New("tool server connection already exists")

// toolServerResource manages a single entry in the tool server connection list.
type toolServerResource struct {
	client *client.Client
}

// NewToolServerResource constructs a new tool server resource.
func NewToolServerResource() resource.Resource {
	return &toolServerResource{}
}

// Metadata sets the resource type name.
func (r *toolServerResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_tool_server"
}

// Schema defines the tool server schema.
func (r *toolServerResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	attrs := toolServerResourceAttributes()
	attrs["id"] = schema.StringAttribute{
		Required:      true,
		Description:   toolServerAttributeDescriptions["id"],
		PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
		Validators: []validator.String{
			// Open WebUI uses ':' and '|' as separators in tool identifiers.
			stringvalidator.RegexMatches(toolServerIDPattern, "must be non-empty and must not contain ':' or '|'"),
		},
	}

	resp.Schema = schema.Schema{
		Description: "Manages a single Open WebUI tool server connection (OpenAPI or MCP), identified by its connection ID.",
		Attributes:  attrs,
	}
}

// Configure assigns the API client.
func (r *toolServerResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	if client, ok := req.ProviderData.(*client.Client); ok {
		r.client = client
	}
}

// ValidateConfig enforces cross-attribute constraints.
func (r *toolServerResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var cfg toolServerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}

	validateToolServerModel(cfg, path.Empty(), &resp.Diagnostics)
}

// ModifyPlan decides when the OAuth client must be (re-)registered.
func (r *toolServerResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() {
		return
	}

	var plan, cfg toolServerModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var prior *toolServerModel
	if !req.State.Raw.IsNull() {
		var state toolServerModel
		resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
		if resp.Diagnostics.HasError() {
			return
		}
		prior = &state
	}

	value := plannedOAuthClientInfo(plan, cfg.OAuthClientInfo, prior)
	resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("oauth_client_info"), value)...)
}

// Create adds the connection to the tool server list.
func (r *toolServerResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	if r.client == nil {
		resp.Diagnostics.AddError("Unconfigured API client", "Expected provider to configure the Open WebUI client before managing tool servers.")
		return
	}

	var plan toolServerModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	state, diags := r.apply(ctx, plan, true)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Read refreshes the connection from the tool server list.
func (r *toolServerResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	if r.client == nil {
		resp.Diagnostics.AddError("Unconfigured API client", "Expected provider to configure the Open WebUI client before managing tool servers.")
		return
	}

	var current toolServerModel
	resp.Diagnostics.Append(req.State.Get(ctx, &current)...)
	if resp.Diagnostics.HasError() {
		return
	}

	connections, err := r.client.ListToolServerConnections(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Read tool server failed", err.Error())
		return
	}

	idx := findToolServerConnection(connections, current.ID.ValueString())
	if idx < 0 {
		resp.State.RemoveResource(ctx)
		return
	}

	state, diags := flattenToolServerConnection(ctx, r.client, connections[idx])
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update replaces the connection in the tool server list.
func (r *toolServerResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	if r.client == nil {
		resp.Diagnostics.AddError("Unconfigured API client", "Expected provider to configure the Open WebUI client before managing tool servers.")
		return
	}

	var plan toolServerModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	state, diags := r.apply(ctx, plan, false)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Delete removes the connection from the tool server list.
func (r *toolServerResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	if r.client == nil {
		resp.Diagnostics.AddError("Unconfigured API client", "Expected provider to configure the Open WebUI client before managing tool servers.")
		return
	}

	var state toolServerModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.ID.ValueString()
	_, err := r.client.UpdateToolServerConnections(ctx, func(connections []map[string]any) ([]map[string]any, error) {
		result := make([]map[string]any, 0, len(connections))
		for _, conn := range connections {
			if client.ToolServerConnectionID(conn) != id {
				result = append(result, conn)
			}
		}
		return result, nil
	})
	if err != nil {
		resp.Diagnostics.AddError("Delete tool server failed", err.Error())
	}
}

// ImportState imports a connection by its ID.
func (r *toolServerResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// apply registers OAuth when needed, then writes the connection into the list.
func (r *toolServerResource) apply(ctx context.Context, plan toolServerModel, create bool) (toolServerModel, diag.Diagnostics) {
	var diags diag.Diagnostics

	ensureToolServerOAuthClientInfo(ctx, r.client, &plan, path.Root("oauth_client_info"), &diags)
	if diags.HasError() {
		return toolServerModel{}, diags
	}

	id := plan.ID.ValueString()
	stored, err := r.client.UpdateToolServerConnections(ctx, func(connections []map[string]any) ([]map[string]any, error) {
		idx := findToolServerConnection(connections, id)
		if create && idx >= 0 {
			return nil, errToolServerExists
		}

		var existing map[string]any
		if idx >= 0 {
			existing = connections[idx]
		}

		conn := buildToolServerConnection(ctx, r.client, plan, existing, &diags)
		if diags.HasError() {
			return nil, errors.New("invalid tool server configuration")
		}

		if idx >= 0 {
			connections[idx] = conn
		} else {
			connections = append(connections, conn)
		}
		return connections, nil
	})
	if errors.Is(err, errToolServerExists) {
		diags.AddAttributeError(path.Root("id"), "Tool server already exists",
			fmt.Sprintf("A tool server connection with id %q already exists. Import it with `terraform import` to manage it.", id))
		return toolServerModel{}, diags
	}
	if diags.HasError() {
		return toolServerModel{}, diags
	}
	if err != nil {
		diags.AddError("Update tool servers failed", err.Error())
		return toolServerModel{}, diags
	}

	idx := findToolServerConnection(stored, id)
	if idx < 0 {
		diags.AddError("Tool server missing after update", fmt.Sprintf("Open WebUI did not return a connection with id %q.", id))
		return toolServerModel{}, diags
	}

	state, flattenDiags := flattenToolServerConnection(ctx, r.client, stored[idx])
	diags.Append(flattenDiags...)
	return state, diags
}
