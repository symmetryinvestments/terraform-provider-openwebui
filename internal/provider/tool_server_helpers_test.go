package provider

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestToolServerSchemasValid(t *testing.T) {
	ctx := context.Background()

	for _, r := range []resource.Resource{NewToolServerResource(), NewToolServersConfigResource()} {
		var rs resource.SchemaResponse
		r.Schema(ctx, resource.SchemaRequest{}, &rs)
		if rs.Diagnostics.HasError() {
			t.Fatalf("resource schema: %v", rs.Diagnostics)
		}
		if diags := rs.Schema.ValidateImplementation(ctx); diags.HasError() {
			t.Fatalf("resource schema invalid: %v", diags)
		}
	}

	for _, ds := range []datasource.DataSource{NewToolServerDataSource(), NewToolServersDataSource(), NewToolServerVerifyDataSource()} {
		var resp datasource.SchemaResponse
		ds.Schema(ctx, datasource.SchemaRequest{}, &resp)
		if diags := resp.Schema.ValidateImplementation(ctx); diags.HasError() {
			t.Fatalf("data source schema invalid: %v", diags)
		}
	}
}

func testToolServerModel() toolServerModel {
	return toolServerModel{
		ID:                     types.StringValue("github"),
		Type:                   types.StringValue("mcp"),
		URL:                    types.StringValue("https://mcp.example.com/mcp"),
		Path:                   types.StringValue("openapi.json"),
		SpecType:               types.StringValue("url"),
		Spec:                   types.StringNull(),
		AuthType:               types.StringValue("bearer"),
		Key:                    types.StringValue("secret"),
		ForwardCookies:         types.BoolValue(false),
		Headers:                types.MapValueMust(types.StringType, map[string]attr.Value{"X-Team": types.StringValue("eng")}),
		Name:                   types.StringValue("GitHub"),
		Description:            types.StringValue(""),
		IconURL:                types.StringValue("data:image/svg+xml;base64,PHN2Zy8+"),
		ShowInMenu:             types.BoolValue(true),
		Enable:                 types.BoolValue(true),
		FunctionNameFilterList: types.StringValue("search,!delete"),
		AccessGrants:           types.ListValueMust(accessGrantObjectType, []attr.Value{}),
		OAuthServerURL:         types.StringNull(),
		OAuthScope:             types.StringNull(),
		OAuthResourceParameter: types.StringNull(),
		OAuthClientID:          types.StringNull(),
		OAuthClientSecret:      types.StringNull(),
		OAuthClientInfo:        types.StringNull(),
	}
}

// roundTrip simulates sending a connection to the API and reading it back as JSON.
func roundTrip(t *testing.T, conn map[string]any) map[string]any {
	t.Helper()
	raw, err := json.Marshal(conn)
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestToolServerBuildFlattenRoundTrip(t *testing.T) {
	ctx := context.Background()
	var diags diag.Diagnostics

	model := testToolServerModel()
	conn := roundTrip(t, buildToolServerConnection(ctx, nil, model, nil, &diags))
	if diags.HasError() {
		t.Fatalf("build: %v", diags)
	}

	got, d := flattenToolServerConnection(ctx, nil, conn)
	if d.HasError() {
		t.Fatalf("flatten: %v", d)
	}

	if !got.ID.Equal(model.ID) || !got.Type.Equal(model.Type) || !got.Key.Equal(model.Key) ||
		!got.Headers.Equal(model.Headers) || !got.FunctionNameFilterList.Equal(model.FunctionNameFilterList) ||
		!got.Enable.Equal(model.Enable) || !got.IconURL.Equal(model.IconURL) || !got.ShowInMenu.Equal(model.ShowInMenu) || !got.AccessGrants.Equal(model.AccessGrants) || !got.Spec.IsNull() {
		t.Fatalf("round trip mismatch:\nwant %+v\ngot  %+v", model, got)
	}
}

func TestToolServerBuildPreservesUnmanagedKeys(t *testing.T) {
	ctx := context.Background()
	var diags diag.Diagnostics

	existing := map[string]any{
		"url":             "https://old.example.com",
		"key":             "old",
		"custom":          "keep-me",
		"config":          map[string]any{"enable": false, "extra": 1.0},
		"info":            map[string]any{"id": "github", "oauth_client_info": "stale", "note": "keep"},
		"headers":         map[string]any{"Old": "x"},
		"spec":            "{}",
		"auth_type":       "oauth_2.1",
		"forward_cookies": true,
	}

	model := testToolServerModel()
	model.Key = types.StringNull()
	model.Headers = types.MapNull(types.StringType)

	conn := buildToolServerConnection(ctx, nil, model, existing, &diags)
	if diags.HasError() {
		t.Fatalf("build: %v", diags)
	}

	if conn["custom"] != "keep-me" {
		t.Errorf("unmanaged top-level key dropped")
	}
	if v, ok := conn["key"]; !ok || v != nil {
		t.Errorf("key must be present and null, got %v (present=%v)", v, ok)
	}
	if _, ok := conn["headers"]; ok {
		t.Errorf("headers should be removed when unset")
	}
	if _, ok := conn["spec"]; ok {
		t.Errorf("spec should be removed when unset")
	}
	info := conn["info"].(map[string]any)
	if info["note"] != "keep" {
		t.Errorf("unmanaged info key dropped")
	}
	if _, ok := info["oauth_client_info"]; ok {
		t.Errorf("stale oauth_client_info should be removed")
	}
	config := conn["config"].(map[string]any)
	if config["extra"] != 1.0 || config["enable"] != true {
		t.Errorf("config merge wrong: %v", config)
	}
	if existing["key"] != "old" {
		t.Errorf("existing map was mutated")
	}
}

func TestToolServerFlattenNormalisesValues(t *testing.T) {
	ctx := context.Background()
	conn := map[string]any{
		"url":     "https://x",
		"key":     "",
		"headers": `{"A":"b"}`,
		"config":  map[string]any{"function_name_filter_list": []any{"a", "b"}},
		"info":    map[string]any{"id": "x", "oauth_scope": ""},
	}

	got, diags := flattenToolServerConnection(ctx, nil, conn)
	if diags.HasError() {
		t.Fatalf("flatten: %v", diags)
	}
	if !got.Key.IsNull() || !got.OAuthScope.IsNull() {
		t.Errorf("empty strings should flatten to null")
	}
	if got.FunctionNameFilterList.ValueString() != "a,b" {
		t.Errorf("filter list = %q", got.FunctionNameFilterList.ValueString())
	}
	if got.Headers.IsNull() || len(got.Headers.Elements()) != 1 {
		t.Errorf("string headers not parsed: %v", got.Headers)
	}
	if got.Type.ValueString() != "openapi" || got.AuthType.ValueString() != "none" {
		t.Errorf("defaults wrong: type=%s auth=%s", got.Type, got.AuthType)
	}
}

func TestToolServerIDPattern(t *testing.T) {
	for id, want := range map[string]bool{"github": true, "my-server_1": true, "a:b": false, "a|b": false} {
		if got := toolServerIDPattern.MatchString(id); got != want {
			t.Errorf("%q: got %v want %v", id, got, want)
		}
	}
}

func TestToolServerShowInMenuOmittedWhenFalse(t *testing.T) {
	ctx := context.Background()
	var diags diag.Diagnostics

	model := testToolServerModel()
	model.ShowInMenu = types.BoolValue(false)
	model.IconURL = types.StringNull()
	existing := map[string]any{"info": map[string]any{"id": "github", "show_in_menu": true, "icon_url": "x"}}

	info := buildToolServerConnection(ctx, nil, model, existing, &diags)["info"].(map[string]any)
	if _, ok := info["show_in_menu"]; ok {
		t.Errorf("show_in_menu should be omitted when false, as the UI does")
	}
	if _, ok := info["icon_url"]; ok {
		t.Errorf("icon_url should be removed when unset")
	}

	for v, want := range map[any]bool{true: true, "yes": true, "1": true, "false": false, nil: false} {
		if got := truthy(v); got != want {
			t.Errorf("truthy(%v) = %v, want %v", v, got, want)
		}
	}
}

func TestPlannedOAuthClientInfo(t *testing.T) {
	oauth := testToolServerModel()
	oauth.AuthType = types.StringValue("oauth_2.1")

	prior := oauth
	prior.OAuthClientInfo = types.StringValue("blob")

	changedURL := oauth
	changedURL.URL = types.StringValue("https://other.example.com/mcp")

	renamed := oauth
	renamed.Name = types.StringValue("Renamed")

	bearer := testToolServerModel()

	cases := []struct {
		name       string
		plan       toolServerModel
		configured types.String
		prior      *toolServerModel
		want       types.String
	}{
		{"non-oauth is null", bearer, types.StringNull(), &prior, types.StringNull()},
		{"configured wins", oauth, types.StringValue("mine"), nil, types.StringValue("mine")},
		{"create registers", oauth, types.StringNull(), nil, types.StringUnknown()},
		{"unrelated change keeps blob", renamed, types.StringNull(), &prior, types.StringValue("blob")},
		{"url change re-registers", changedURL, types.StringNull(), &prior, types.StringUnknown()},
	}
	for _, tc := range cases {
		if got := plannedOAuthClientInfo(tc.plan, tc.configured, tc.prior); !got.Equal(tc.want) {
			t.Errorf("%s: got %v want %v", tc.name, got, tc.want)
		}
	}
}

func TestValidateToolServerModel(t *testing.T) {
	m := testToolServerModel()
	m.Type = types.StringValue("openapi")
	m.AuthType = types.StringValue("oauth_2.1_static")

	var diags diag.Diagnostics
	validateToolServerModel(m, path.Root("connections").AtListIndex(0), &diags)
	// OAuth on OpenAPI, plus missing static client ID and secret.
	if diags.ErrorsCount() != 3 {
		t.Fatalf("expected 3 errors, got %d: %v", diags.ErrorsCount(), diags)
	}

	mcp := testToolServerModel()
	mcp.ID = types.StringNull()
	diags = nil
	validateToolServerModel(mcp, path.Empty(), &diags)
	if diags.ErrorsCount() != 1 {
		t.Fatalf("expected missing-id error for MCP, got %v", diags)
	}
}
