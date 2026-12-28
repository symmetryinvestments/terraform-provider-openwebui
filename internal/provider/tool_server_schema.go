package provider

import (
	"context"
	"fmt"
	"regexp"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/nickcecere/terraform-provider-openwebui/internal/client"
)

// toolServerIDPattern matches a non-empty connection ID without ':' or '|'.
var toolServerIDPattern = regexp.MustCompile(`^[^:|]+$`)

// toolServerResourceAttributes returns the resource schema attributes describing a
// tool server connection, excluding "id" which callers define for their context.
func toolServerResourceAttributes() map[string]schema.Attribute {
	d := toolServerAttributeDescriptions
	nonEmpty := []validator.String{stringvalidator.LengthAtLeast(1)}

	return map[string]schema.Attribute{
		"type": schema.StringAttribute{
			Optional:    true,
			Computed:    true,
			Default:     stringdefault.StaticString(toolServerTypeOpenAPI),
			Description: d["type"] + " Defaults to `openapi`.",
			Validators:  []validator.String{stringvalidator.OneOf(toolServerTypes...)},
		},
		"url": schema.StringAttribute{
			Required:    true,
			Description: d["url"],
			Validators:  nonEmpty,
		},
		"path": schema.StringAttribute{
			Optional:    true,
			Computed:    true,
			Default:     stringdefault.StaticString("openapi.json"),
			Description: d["path"] + " Defaults to `openapi.json`.",
		},
		"spec_type": schema.StringAttribute{
			Optional:    true,
			Computed:    true,
			Default:     stringdefault.StaticString("url"),
			Description: d["spec_type"] + " Defaults to `url`.",
			Validators:  []validator.String{stringvalidator.OneOf("url", "json")},
		},
		"spec": schema.StringAttribute{
			Optional:    true,
			Description: d["spec"],
			Validators:  nonEmpty,
		},
		"auth_type": schema.StringAttribute{
			Optional:    true,
			Computed:    true,
			Default:     stringdefault.StaticString("none"),
			Description: d["auth_type"] + " Defaults to `none`.",
			Validators:  []validator.String{stringvalidator.OneOf(toolServerAuthTypes...)},
		},
		"key": schema.StringAttribute{
			Optional:    true,
			Sensitive:   true,
			Description: d["key"],
			Validators:  nonEmpty,
		},
		"forward_cookies": schema.BoolAttribute{
			Optional:    true,
			Computed:    true,
			Default:     booldefault.StaticBool(false),
			Description: d["forward_cookies"] + " Defaults to `false`.",
		},
		"headers": schema.MapAttribute{
			Optional:    true,
			Sensitive:   true,
			ElementType: types.StringType,
			Description: d["headers"],
		},
		"name": schema.StringAttribute{
			Optional:    true,
			Computed:    true,
			Default:     stringdefault.StaticString(""),
			Description: d["name"],
		},
		"description": schema.StringAttribute{
			Optional:    true,
			Computed:    true,
			Default:     stringdefault.StaticString(""),
			Description: d["description"],
		},
		"icon_url": schema.StringAttribute{
			Optional:    true,
			Description: d["icon_url"],
			Validators:  nonEmpty,
		},
		"show_in_menu": schema.BoolAttribute{
			Optional:    true,
			Computed:    true,
			Default:     booldefault.StaticBool(false),
			Description: d["show_in_menu"] + " Defaults to `false`.",
		},
		"enable": schema.BoolAttribute{
			Optional:    true,
			Computed:    true,
			Default:     booldefault.StaticBool(true),
			Description: d["enable"] + " Defaults to `true`.",
		},
		"function_name_filter_list": schema.StringAttribute{
			Optional:    true,
			Computed:    true,
			Default:     stringdefault.StaticString(""),
			Description: d["function_name_filter_list"],
		},
		"access_grants": schema.ListNestedAttribute{
			Optional:    true,
			Computed:    true,
			Default:     listdefault.StaticValue(emptyAccessGrants),
			Description: d["access_grants"],
			NestedObject: schema.NestedAttributeObject{
				Attributes: map[string]schema.Attribute{
					"permission":     schema.StringAttribute{Required: true, Description: "Permission level: \"read\" or \"write\"."},
					"principal_id":   schema.StringAttribute{Required: true, Description: "Group name (for groups) or user email/username (for users). Use \"*\" to grant all users."},
					"principal_type": schema.StringAttribute{Required: true, Description: "Principal type: \"group\" or \"user\"."},
				},
			},
		},
		"oauth_server_url": schema.StringAttribute{
			Optional:    true,
			Description: d["oauth_server_url"],
			Validators:  nonEmpty,
		},
		"oauth_scope": schema.StringAttribute{
			Optional:    true,
			Description: d["oauth_scope"],
			Validators:  nonEmpty,
		},
		"oauth_resource_parameter": schema.StringAttribute{
			Optional:    true,
			Description: d["oauth_resource_parameter"],
			Validators:  []validator.String{stringvalidator.OneOf("auto", "include", "omit")},
		},
		"oauth_client_id": schema.StringAttribute{
			Optional:    true,
			Description: d["oauth_client_id"],
			Validators:  nonEmpty,
		},
		"oauth_client_secret": schema.StringAttribute{
			Optional:    true,
			Sensitive:   true,
			Description: d["oauth_client_secret"],
			Validators:  nonEmpty,
		},
		"oauth_client_info": schema.StringAttribute{
			Optional:    true,
			Computed:    true,
			Sensitive:   true,
			Description: d["oauth_client_info"],
			Validators:  nonEmpty,
		},
	}
}

// validateToolServerModel enforces cross-attribute constraints on one connection.
func validateToolServerModel(cfg toolServerModel, base path.Path, diags *diag.Diagnostics) {
	authType, authKnown := knownString(cfg.AuthType)
	connType, typeKnown := knownString(cfg.Type)
	if cfg.Type.IsNull() {
		connType, typeKnown = toolServerTypeOpenAPI, true
	}

	if authKnown && typeKnown && isToolServerOAuthAuthType(authType) && connType != toolServerTypeMCP {
		diags.AddAttributeError(base.AtName("auth_type"), "OAuth 2.1 requires an MCP connection",
			fmt.Sprintf("auth_type %q is only supported when type is %q.", authType, toolServerTypeMCP))
	}

	if authKnown && authType == toolServerAuthOAuth21Static {
		if cfg.OAuthClientID.IsNull() {
			diags.AddAttributeError(base.AtName("oauth_client_id"), "Missing OAuth client ID",
				"oauth_client_id is required when auth_type is \"oauth_2.1_static\".")
		}
		if cfg.OAuthClientSecret.IsNull() {
			diags.AddAttributeError(base.AtName("oauth_client_secret"), "Missing OAuth client secret",
				"oauth_client_secret is required when auth_type is \"oauth_2.1_static\".")
		}
	}

	if typeKnown && connType == toolServerTypeMCP {
		if id, ok := knownString(cfg.ID); cfg.ID.IsNull() || (ok && id == "") {
			diags.AddAttributeError(base.AtName("id"), "Missing connection ID", "MCP connections require a non-empty id.")
		}
	}
}

// plannedOAuthClientInfo computes the planned oauth_client_info for a connection.
// configured is the value from configuration; prior is the prior state (nil on create).
// Unknown means the provider will register a new OAuth client during apply.
func plannedOAuthClientInfo(plan toolServerModel, configured types.String, prior *toolServerModel) types.String {
	if !configured.IsNull() {
		return configured
	}
	if plan.AuthType.IsUnknown() {
		return types.StringUnknown()
	}
	if !isToolServerOAuthAuthType(plan.AuthType.ValueString()) {
		return types.StringNull()
	}
	if prior == nil || prior.OAuthClientInfo.IsNull() || prior.OAuthClientInfo.IsUnknown() {
		return types.StringUnknown()
	}

	// Keep the existing registration unless something that affects it changed.
	unchanged := plan.ID.Equal(prior.ID) &&
		plan.Type.Equal(prior.Type) &&
		plan.URL.Equal(prior.URL) &&
		plan.AuthType.Equal(prior.AuthType) &&
		plan.OAuthServerURL.Equal(prior.OAuthServerURL) &&
		plan.OAuthScope.Equal(prior.OAuthScope) &&
		plan.OAuthClientID.Equal(prior.OAuthClientID) &&
		plan.OAuthClientSecret.Equal(prior.OAuthClientSecret)
	if unchanged {
		return prior.OAuthClientInfo
	}
	return types.StringUnknown()
}

// ensureToolServerOAuthClientInfo resolves an unknown oauth_client_info during apply,
// registering an OAuth client for OAuth 2.1 connections.
func ensureToolServerOAuthClientInfo(ctx context.Context, apiClient *client.Client, m *toolServerModel, attribute path.Path, diags *diag.Diagnostics) {
	if !m.OAuthClientInfo.IsUnknown() {
		return
	}
	if !isToolServerOAuthAuthType(m.AuthType.ValueString()) {
		m.OAuthClientInfo = types.StringNull()
		return
	}

	info, err := registerToolServerOAuthClient(ctx, apiClient, *m)
	if err != nil {
		diags.AddAttributeError(attribute, "Register tool server OAuth client failed",
			fmt.Sprintf("Connection %q: %v", m.ID.ValueString(), err))
		return
	}
	m.OAuthClientInfo = types.StringValue(info)
}

// emptyAccessGrants is the default for access_grants: admin-only access.
var emptyAccessGrants = types.ListValueMust(accessGrantObjectType, []attr.Value{})
