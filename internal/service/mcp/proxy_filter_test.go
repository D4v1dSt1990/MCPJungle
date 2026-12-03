package mcp

import (
	"context"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/mcpjungle/mcpjungle/internal/model"
	"github.com/stretchr/testify/assert"
	"gorm.io/datatypes"
)

func TestMcpProxyToolFilter(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		mode      model.ServerMode
		client    *model.McpClient
		tools     []mcp.Tool
		wantNames []string
	}{
		{
			name: "development mode returns all tools",
			mode: model.ModeDev,
			tools: []mcp.Tool{
				{Name: "time__get_current_time"},
				{Name: "deepwiki__search_wiki"},
			},
			wantNames: []string{"time__get_current_time", "deepwiki__search_wiki"},
		},
		{
			name: "enterprise mode filters unauthorized tools",
			mode: model.ModeEnterprise,
			client: &model.McpClient{
				Name:      "claude",
				AllowList: datatypes.JSON(`["time"]`),
			},
			tools: []mcp.Tool{
				{Name: "time__get_current_time"},
				{Name: "deepwiki__search_wiki"},
			},
			wantNames: []string{"time__get_current_time"},
		},
		{
			name: "enterprise mode wildcard allows all tools",
			mode: model.ModeEnterprise,
			client: &model.McpClient{
				Name:      "cursor",
				AllowList: datatypes.JSON(`["*"]`),
			},
			tools: []mcp.Tool{
				{Name: "time__get_current_time"},
				{Name: "deepwiki__search_wiki"},
			},
			wantNames: []string{"time__get_current_time", "deepwiki__search_wiki"},
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.WithValue(context.Background(), "mode", tt.mode)
			if tt.client != nil {
				ctx = context.WithValue(ctx, "client", tt.client)
			}

			got := ProxyToolFilter(ctx, tt.tools)
			assert.Equal(t, tt.wantNames, toolNames(got))
		})
	}
}

func TestMcpProxyToolFilter_MissingModeInContext(t *testing.T) {
	t.Parallel()

	got := ProxyToolFilter(context.Background(), []mcp.Tool{
		{Name: "time__get_current_time"},
	})

	assert.Empty(t, got)
}

func TestMcpProxyToolFilter_InvalidModeTypeInContext(t *testing.T) {
	t.Parallel()

	ctx := context.WithValue(context.Background(), "mode", "enterprise")
	got := ProxyToolFilter(ctx, []mcp.Tool{
		{Name: "time__get_current_time"},
	})

	assert.Empty(t, got)
}

func TestMcpProxyToolFilter_EnterpriseMissingClientInContext(t *testing.T) {
	t.Parallel()

	ctx := context.WithValue(context.Background(), "mode", model.ModeEnterprise)
	got := ProxyToolFilter(ctx, []mcp.Tool{
		{Name: "time__get_current_time"},
	})

	assert.Empty(t, got)
}

func TestMcpProxyToolFilter_EnterpriseInvalidClientTypeInContext(t *testing.T) {
	t.Parallel()

	ctx := context.WithValue(context.Background(), "mode", model.ModeEnterprise)
	ctx = context.WithValue(ctx, "client", "not-a-client")
	got := ProxyToolFilter(ctx, []mcp.Tool{
		{Name: "time__get_current_time"},
	})

	assert.Empty(t, got)
}

func TestMcpProxyToolFilter_EnterpriseNilClientInContext(t *testing.T) {
	t.Parallel()

	ctx := context.WithValue(context.Background(), "mode", model.ModeEnterprise)
	var client *model.McpClient
	ctx = context.WithValue(ctx, "client", client)
	got := ProxyToolFilter(ctx, []mcp.Tool{
		{Name: "time__get_current_time"},
	})

	assert.Empty(t, got)
}

func TestAuthorizeProxyServerAccessFailsClosedForMissingContext(t *testing.T) {
	t.Parallel()

	assert.Error(t, authorizeProxyServerAccess(context.Background(), "time"))

	ctx := context.WithValue(context.Background(), "mode", model.ModeEnterprise)
	assert.Error(t, authorizeProxyServerAccess(ctx, "time"))

	invalidMode := context.WithValue(context.Background(), "mode", "enterprise")
	assert.Error(t, authorizeProxyServerAccess(invalidMode, "time"))
}

func TestMCPProxyToolCallHandlerFailsClosedForMissingContext(t *testing.T) {
	t.Parallel()

	service := &MCPService{}
	request := mcp.CallToolRequest{}
	request.Params.Name = "time__get_current_time"

	_, err := service.MCPProxyToolCallHandler(context.Background(), request)
	assert.ErrorContains(t, err, "missing or invalid MCP server mode")
}

func TestMCPProxyPromptHandlerFailsClosedForMissingContext(t *testing.T) {
	t.Parallel()

	service := &MCPService{}
	request := mcp.GetPromptRequest{}
	request.Params.Name = "time__review"

	_, err := service.mcpProxyPromptHandler(context.Background(), request)
	assert.ErrorContains(t, err, "missing or invalid MCP server mode")
}

func TestAuthorizeProxyResourceAccessFailsClosedForMissingMode(t *testing.T) {
	t.Parallel()

	err := authorizeProxyResourceAccess(context.Background(), "mcpj://res/time/abc", "time")
	assert.ErrorContains(t, err, "missing or invalid MCP server mode")
}

func TestMcpProxyToolFilter_EnterpriseMalformedToolNamesAreDenied(t *testing.T) {
	t.Parallel()

	ctx := context.WithValue(context.Background(), "mode", model.ModeEnterprise)
	ctx = context.WithValue(ctx, "client", &model.McpClient{
		Name:      "claude",
		AllowList: datatypes.JSON(`["time"]`),
	})

	got := ProxyToolFilter(ctx, []mcp.Tool{
		{Name: "missing_separator"},
		{Name: "time__get_current_time"},
	})

	assert.Equal(t, []string{"time__get_current_time"}, toolNames(got))
}

func TestMcpProxyResourceFilterRequiresExplicitResourceGrant(t *testing.T) {
	t.Parallel()

	allowedURI := buildResourceURI("time", "resource://status")
	ctx := context.WithValue(context.Background(), "mode", model.ModeEnterprise)
	ctx = context.WithValue(ctx, "client", &model.McpClient{
		Name:              "scoped-client",
		AllowList:         datatypes.JSON(`["time"]`),
		ResourceAllowList: datatypes.JSON(`["` + allowedURI + `"]`),
	})

	got := ProxyResourceFilter(ctx, []mcp.Resource{
		{URI: allowedURI, Name: "allowed"},
		{URI: buildResourceURI("time", "resource://secret"), Name: "secret"},
		{URI: buildResourceURI("other", "resource://status"), Name: "other"},
	})

	assert.Equal(t, []string{"allowed"}, resourceNames(got))
}

func TestMcpProxyPromptFilterUsesServerACL(t *testing.T) {
	t.Parallel()

	ctx := context.WithValue(context.Background(), "mode", model.ModeEnterprise)
	ctx = context.WithValue(ctx, "client", &model.McpClient{
		Name:      "scoped-client",
		AllowList: datatypes.JSON(`["time"]`),
	})

	got := ProxyPromptFilter(ctx, []mcp.Prompt{
		{Name: "time__allowed"},
		{Name: "other__denied"},
		{Name: "malformed"},
	})
	assert.Equal(t, []string{"time__allowed"}, promptNames(got))

	assert.Empty(t, ProxyPromptFilter(context.Background(), []mcp.Prompt{{Name: "time__allowed"}}))
}

func TestPromptAuthorizationHookFiltersDiscoveryResult(t *testing.T) {
	proxy := server.NewMCPServer("proxy", "test", server.WithHooks(&server.Hooks{}))
	addResourceAuthorizationHook(proxy)
	hooks := proxy.GetHooks()
	if len(hooks.OnAfterListPrompts) != 1 {
		t.Fatalf("expected one prompt authorization hook, got %d", len(hooks.OnAfterListPrompts))
	}

	ctx := context.WithValue(context.Background(), "mode", model.ModeEnterprise)
	ctx = context.WithValue(ctx, "client", &model.McpClient{
		AllowList: datatypes.JSON(`["time"]`),
	})
	result := &mcp.ListPromptsResult{Prompts: []mcp.Prompt{
		{Name: "time__allowed"},
		{Name: "other__denied"},
	}}
	hooks.OnAfterListPrompts[0](ctx, nil, nil, result)
	assert.Equal(t, []string{"time__allowed"}, promptNames(result.Prompts))
}

func resourceNames(resources []mcp.Resource) []string {
	names := make([]string, len(resources))
	for i, resource := range resources {
		names[i] = resource.Name
	}
	return names
}

func toolNames(tools []mcp.Tool) []string {
	names := make([]string, len(tools))
	for i, tool := range tools {
		names[i] = tool.Name
	}
	return names
}

func promptNames(prompts []mcp.Prompt) []string {
	names := make([]string, len(prompts))
	for i, prompt := range prompts {
		names[i] = prompt.Name
	}
	return names
}
