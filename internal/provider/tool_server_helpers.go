package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/nickcecere/terraform-provider-openwebui/internal/client"
)

const (
	toolServerTypeOpenAPI = "openapi"
	toolServerTypeMCP     = "mcp"

	toolServerAuthOAuth21       = "oauth_2.1"
	toolServerAuthOAuth21Static = "oauth_2.1_static"
)

var toolServerTypes = []string{toolServerTypeOpenAPI, toolServerTypeMCP}

var toolServerAuthTypes = []string{"none", "bearer", "session", "system_oauth", toolServerAuthOAuth21, toolServerAuthOAuth21Static}

// toolServerModel is the Terraform view of a single tool server connection.
// It is shared by the openwebui_tool_server resource and data sources.
type toolServerModel struct {
	ID                     types.String `tfsdk:"id"`
	Type                   types.String `tfsdk:"type"`
	URL                    types.String `tfsdk:"url"`
	Path                   types.String `tfsdk:"path"`
	SpecType               types.String `tfsdk:"spec_type"`
	Spec                   types.String `tfsdk:"spec"`
	AuthType               types.String `tfsdk:"auth_type"`
	Key                    types.String `tfsdk:"key"`
	ForwardCookies         types.Bool   `tfsdk:"forward_cookies"`
	Headers                types.Map    `tfsdk:"headers"`
	Name                   types.String `tfsdk:"name"`
	Description            types.String `tfsdk:"description"`
	IconURL                types.String `tfsdk:"icon_url"`
	ShowInMenu             types.Bool   `tfsdk:"show_in_menu"`
	Enable                 types.Bool   `tfsdk:"enable"`
	FunctionNameFilterList types.String `tfsdk:"function_name_filter_list"`
	AccessGrants           types.List   `tfsdk:"access_grants"`
	OAuthServerURL         types.String `tfsdk:"oauth_server_url"`
	OAuthScope             types.String `tfsdk:"oauth_scope"`
	OAuthResourceParameter types.String `tfsdk:"oauth_resource_parameter"`
	OAuthClientID          types.String `tfsdk:"oauth_client_id"`
	OAuthClientSecret      types.String `tfsdk:"oauth_client_secret"`
	OAuthClientInfo        types.String `tfsdk:"oauth_client_info"`
}

// toolServerAttributeDescriptions documents each attribute once for the resource and data sources.
var toolServerAttributeDescriptions = map[string]string{
	"id":                        "Connection ID (stored as `info.id`). Must not contain `:` or `|`. MCP tools are referenced as `server:mcp:<id>`.",
	"type":                      "Connection type: `openapi` or `mcp`.",
	"url":                       "Base URL of the tool server. For MCP this is the full streamable HTTP endpoint.",
	"path":                      "OpenAPI spec path relative to `url` (used when `spec_type` is `url`). Ignored for MCP.",
	"spec_type":                 "Where the OpenAPI spec comes from: `url` (fetch from `path`) or `json` (inline `spec`).",
	"spec":                      "Inline OpenAPI spec JSON, used when `spec_type` is `json`.",
	"auth_type":                 "Authentication type: `none`, `bearer`, `session`, `system_oauth`, `oauth_2.1`, or `oauth_2.1_static` (the OAuth 2.1 types are MCP only).",
	"key":                       "Bearer token used when `auth_type` is `bearer`.",
	"forward_cookies":           "Forward the user's cookies to the tool server (OpenAPI only).",
	"headers":                   "Additional HTTP headers sent to the tool server.",
	"name":                      "Display name.",
	"description":               "Description shown to users.",
	"icon_url":                  "Icon shown for the server in the chat menu and input chip: an image URL or `data:` URI.",
	"show_in_menu":              "List this server directly in the chat `+` menu instead of under the Tools submenu.",
	"enable":                    "Whether the connection is enabled.",
	"function_name_filter_list": "Comma-separated list of tool names to allow; prefix an entry with `!` to block it. Empty allows all tools.",
	"access_grants":             "Access grants controlling who can use the connection. An empty list makes it available to admins only.",
	"oauth_server_url":          "OAuth authorization server URL, when it differs from `url`.",
	"oauth_scope":               "OAuth scope to request.",
	"oauth_resource_parameter":  "How the OAuth `resource` parameter is sent: `auto`, `include`, or `omit`.",
	"oauth_client_id":           "Pre-registered OAuth client ID (required for `oauth_2.1_static`).",
	"oauth_client_secret":       "Pre-registered OAuth client secret (required for `oauth_2.1_static`).",
	"oauth_client_info":         "Encrypted OAuth client registration blob produced by Open WebUI. Registered automatically for OAuth 2.1 auth types when not supplied.",
}

func isToolServerOAuthAuthType(authType string) bool {
	return authType == toolServerAuthOAuth21 || authType == toolServerAuthOAuth21Static
}

// findToolServerConnection returns the index of the connection with the given info.id, or -1.
func findToolServerConnection(connections []map[string]any, id string) int {
	for i, conn := range connections {
		if client.ToolServerConnectionID(conn) == id {
			return i
		}
	}
	return -1
}

// buildToolServerConnection renders the model into a raw connection object.
// Keys present in existing that the provider does not manage are preserved.
func buildToolServerConnection(ctx context.Context, apiClient *client.Client, m toolServerModel, existing map[string]any, diags *diag.Diagnostics) map[string]any {
	conn := maps.Clone(existing)
	if conn == nil {
		conn = map[string]any{}
	}

	conn["type"] = m.Type.ValueString()
	conn["url"] = m.URL.ValueString()
	conn["path"] = m.Path.ValueString()
	conn["spec_type"] = m.SpecType.ValueString()
	setOrDeleteString(conn, "spec", m.Spec)
	conn["auth_type"] = m.AuthType.ValueString()
	conn["forward_cookies"] = m.ForwardCookies.ValueBool()

	// key is a required (nullable) field in the API schema.
	conn["key"] = nil
	if s, ok := knownString(m.Key); ok {
		conn["key"] = s
	}

	if m.Headers.IsNull() || m.Headers.IsUnknown() {
		delete(conn, "headers")
	} else {
		var headers map[string]string
		diags.Append(m.Headers.ElementsAs(ctx, &headers, false)...)
		conn["headers"] = headers
	}

	config, _ := existing["config"].(map[string]any)
	config = maps.Clone(config)
	if config == nil {
		config = map[string]any{}
	}
	config["enable"] = m.Enable.ValueBool()
	config["function_name_filter_list"] = m.FunctionNameFilterList.ValueString()
	grants := expandAccessGrants(ctx, apiClient, m.AccessGrants, path.Root("access_grants"), diags)
	if grants == nil {
		grants = []client.AccessGrant{}
	}
	config["access_grants"] = grants
	conn["config"] = config

	info, _ := existing["info"].(map[string]any)
	info = maps.Clone(info)
	if info == nil {
		info = map[string]any{}
	}
	info["id"] = m.ID.ValueString()
	info["name"] = m.Name.ValueString()
	info["description"] = m.Description.ValueString()
	setOrDeleteString(info, "icon_url", m.IconURL)
	// The UI only stores show_in_menu when it is enabled.
	if m.ShowInMenu.ValueBool() {
		info["show_in_menu"] = true
	} else {
		delete(info, "show_in_menu")
	}
	setOrDeleteString(info, "oauth_server_url", m.OAuthServerURL)
	setOrDeleteString(info, "oauth_scope", m.OAuthScope)
	setOrDeleteString(info, "oauth_resource_parameter", m.OAuthResourceParameter)
	setOrDeleteString(info, "oauth_client_id", m.OAuthClientID)
	setOrDeleteString(info, "oauth_client_secret", m.OAuthClientSecret)
	setOrDeleteString(info, "oauth_client_info", m.OAuthClientInfo)
	conn["info"] = info

	return conn
}

// flattenToolServerConnection converts a raw connection object into the Terraform model.
// Empty strings for optional values map to null so they match unset configuration.
func flattenToolServerConnection(ctx context.Context, apiClient *client.Client, conn map[string]any) (toolServerModel, diag.Diagnostics) {
	var diags diag.Diagnostics

	info, _ := conn["info"].(map[string]any)
	config, _ := conn["config"].(map[string]any)

	m := toolServerModel{
		ID:                     types.StringValue(stringOr(info["id"], "")),
		Type:                   types.StringValue(stringOr(conn["type"], toolServerTypeOpenAPI)),
		URL:                    types.StringValue(stringOr(conn["url"], "")),
		Path:                   types.StringValue(stringOr(conn["path"], "")),
		SpecType:               types.StringValue(stringOr(conn["spec_type"], "url")),
		Spec:                   optionalString(conn["spec"]),
		AuthType:               types.StringValue(stringOr(conn["auth_type"], "none")),
		Key:                    optionalString(conn["key"]),
		ForwardCookies:         types.BoolValue(boolOr(conn["forward_cookies"], false)),
		Name:                   types.StringValue(stringOr(info["name"], "")),
		Description:            types.StringValue(stringOr(info["description"], "")),
		IconURL:                optionalString(info["icon_url"]),
		ShowInMenu:             types.BoolValue(truthy(info["show_in_menu"])),
		Enable:                 types.BoolValue(boolOr(config["enable"], false)),
		FunctionNameFilterList: types.StringValue(filterListString(config["function_name_filter_list"])),
		OAuthServerURL:         optionalString(info["oauth_server_url"]),
		OAuthScope:             optionalString(info["oauth_scope"]),
		OAuthResourceParameter: optionalString(info["oauth_resource_parameter"]),
		OAuthClientID:          optionalString(info["oauth_client_id"]),
		OAuthClientSecret:      optionalString(info["oauth_client_secret"]),
		OAuthClientInfo:        optionalString(info["oauth_client_info"]),
	}

	m.Headers = flattenHeaders(conn["headers"], &diags)

	grants := parseAccessGrants(config["access_grants"])
	grantsList, grantDiags := flattenAccessGrants(ctx, apiClient, grants)
	diags.Append(grantDiags...)
	m.AccessGrants = grantsList

	return m, diags
}

// registerToolServerOAuthClient registers an OAuth client for an MCP connection
// the same way the Open WebUI admin UI does, returning the encrypted client info.
func registerToolServerOAuthClient(ctx context.Context, apiClient *client.Client, m toolServerModel) (string, error) {
	form := client.OAuthClientRegistrationForm{
		URL:      m.URL.ValueString(),
		ClientID: m.ID.ValueString(),
	}
	if s, ok := knownString(m.OAuthScope); ok {
		form.OAuthScope = &s
	}
	if m.AuthType.ValueString() == toolServerAuthOAuth21Static {
		if s, ok := knownString(m.OAuthClientSecret); ok {
			form.ClientSecret = &s
		}
		if s, ok := knownString(m.OAuthServerURL); ok {
			form.OAuthServerURL = &s
		}
	}

	clientType := m.Type.ValueString()
	resp, err := apiClient.RegisterOAuthClient(ctx, form, &clientType)
	if err != nil {
		return "", err
	}

	info, ok := resp["oauth_client_info"].(string)
	if !ok || info == "" {
		return "", fmt.Errorf("registration response did not include oauth_client_info")
	}
	return info, nil
}

func knownString(v types.String) (string, bool) {
	if v.IsNull() || v.IsUnknown() {
		return "", false
	}
	return v.ValueString(), true
}

func setOrDeleteString(target map[string]any, key string, v types.String) {
	if s, ok := knownString(v); ok {
		target[key] = s
		return
	}
	delete(target, key)
}

func stringOr(v any, fallback string) string {
	if s, ok := v.(string); ok {
		return s
	}
	return fallback
}

func boolOr(v any, fallback bool) bool {
	if b, ok := v.(bool); ok {
		return b
	}
	return fallback
}

// truthy mirrors the backend's show_in_menu parsing: true, "true", "1", or "yes".
func truthy(v any) bool {
	switch val := v.(type) {
	case bool:
		return val
	case string:
		switch strings.ToLower(strings.TrimSpace(val)) {
		case "true", "1", "yes":
			return true
		}
	case float64:
		return val == 1
	}
	return false
}

func optionalString(v any) types.String {
	if s, ok := v.(string); ok && s != "" {
		return types.StringValue(s)
	}
	return types.StringNull()
}

// filterListString normalises function_name_filter_list, which the API accepts as a string or list.
func filterListString(v any) string {
	switch val := v.(type) {
	case string:
		return val
	case []any:
		parts := make([]string, 0, len(val))
		for _, item := range val {
			if s, ok := item.(string); ok {
				parts = append(parts, s)
			}
		}
		return strings.Join(parts, ",")
	}
	return ""
}

// flattenHeaders converts the API headers value (object or JSON string) into a string map.
func flattenHeaders(v any, diags *diag.Diagnostics) types.Map {
	var raw map[string]any
	switch val := v.(type) {
	case map[string]any:
		raw = val
	case string:
		if strings.TrimSpace(val) == "" {
			return types.MapNull(types.StringType)
		}
		if err := json.Unmarshal([]byte(val), &raw); err != nil {
			diags.AddWarning("Unparseable tool server headers", fmt.Sprintf("Headers are stored as a string that is not a JSON object: %v", err))
			return types.MapNull(types.StringType)
		}
	default:
		return types.MapNull(types.StringType)
	}

	if len(raw) == 0 {
		return types.MapNull(types.StringType)
	}

	headers := make(map[string]string, len(raw))
	for k, value := range raw {
		if s, ok := value.(string); ok {
			headers[k] = s
		} else {
			encoded, _ := json.Marshal(value)
			headers[k] = string(encoded)
		}
	}

	result, d := types.MapValueFrom(context.Background(), types.StringType, headers)
	diags.Append(d...)
	return result
}

func parseAccessGrants(v any) []client.AccessGrant {
	items, _ := v.([]any)
	grants := make([]client.AccessGrant, 0, len(items))
	for _, item := range items {
		obj, ok := item.(map[string]any)
		if !ok {
			continue
		}
		grants = append(grants, client.AccessGrant{
			Permission:    stringOr(obj["permission"], ""),
			PrincipalID:   stringOr(obj["principal_id"], ""),
			PrincipalType: stringOr(obj["principal_type"], ""),
		})
	}
	return grants
}
