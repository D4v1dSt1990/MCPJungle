package mcp

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mcpjungle/mcpjungle/internal/model"
)

// ProxyResourceFilter filters resource metadata for enterprise clients. A
// resource is visible only when both its server and canonical URI are allowed.
func ProxyResourceFilter(ctx context.Context, resources []mcp.Resource) []mcp.Resource {
	serverMode, ok := ctx.Value("mode").(model.ServerMode)
	if !ok {
		return nil
	}
	if !model.IsEnterpriseMode(serverMode) {
		return resources
	}
	c, ok := ctx.Value("client").(*model.McpClient)
	if !ok || c == nil {
		return nil
	}
	filtered := make([]mcp.Resource, 0, len(resources))
	for _, resource := range resources {
		serverName, _, err := parseResourceURI(resource.URI)
		if err != nil || !c.CheckHasResourceAccess(resource.URI, serverName) {
			continue
		}
		filtered = append(filtered, resource)
	}
	return filtered
}

func authorizeProxyResourceAccess(ctx context.Context, resourceURI, serverName string) error {
	serverMode, ok := ctx.Value("mode").(model.ServerMode)
	if !ok {
		return fmt.Errorf("missing or invalid MCP server mode")
	}
	if !model.IsEnterpriseMode(serverMode) {
		return nil
	}
	c, ok := ctx.Value("client").(*model.McpClient)
	if !ok || c == nil {
		return fmt.Errorf("missing authenticated MCP client")
	}
	if !c.CheckHasServerAccess(serverName) {
		return fmt.Errorf("client %s is not authorized to access MCP server %s", c.Name, serverName)
	}
	if !c.CheckHasResourceAccess(resourceURI, serverName) {
		return fmt.Errorf("client %s is not authorized to access MCP resource %s", c.Name, resourceURI)
	}
	return nil
}

// ProxyToolFilter filters tools exposed by MCP proxy for enterprise mode based on client allow-list.
func ProxyToolFilter(ctx context.Context, tools []mcp.Tool) []mcp.Tool {
	serverMode, ok := ctx.Value("mode").(model.ServerMode)
	if !ok {
		// Missing/invalid mode in context: fail closed.
		return nil
	}
	if !model.IsEnterpriseMode(serverMode) {
		// In non-enterprise mode, there are no access restrictions, so return all tools
		return tools
	}

	c, ok := ctx.Value("client").(*model.McpClient)
	if !ok || c == nil {
		// Enterprise mode requires authenticated client context; fail closed if absent.
		return nil
	}

	var filteredTools []mcp.Tool
	allowedServers := make(map[string]bool)

	for _, tool := range tools {
		serverName, _, _ := splitServerToolName(tool.Name)

		allowed, cached := allowedServers[serverName]
		if !cached {
			// check whether the client has access to this server and cache the result for faster future checks
			allowed = c.CheckHasServerAccess(serverName)
			allowedServers[serverName] = allowed
		}
		if allowed {
			// client has access to this tool's server, so include it in the filtered list
			filteredTools = append(filteredTools, tool)
		}
	}

	return filteredTools
}

// ProxyPromptFilter filters prompts exposed by MCP proxy for enterprise
// clients. Discovery and invocation use the same server ACL.
func ProxyPromptFilter(ctx context.Context, prompts []mcp.Prompt) []mcp.Prompt {
	serverMode, ok := ctx.Value("mode").(model.ServerMode)
	if !ok {
		return nil
	}
	if !model.IsEnterpriseMode(serverMode) {
		return prompts
	}

	c, ok := ctx.Value("client").(*model.McpClient)
	if !ok || c == nil {
		return nil
	}

	filteredPrompts := make([]mcp.Prompt, 0, len(prompts))
	for _, prompt := range prompts {
		serverName, _, valid := splitServerPromptName(prompt.Name)
		if valid && c.CheckHasServerAccess(serverName) {
			filteredPrompts = append(filteredPrompts, prompt)
		}
	}
	return filteredPrompts
}
