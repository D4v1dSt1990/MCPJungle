package model

import (
	"encoding/json"

	"github.com/mcpjungle/mcpjungle/pkg/types"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// McpClient represents MCP clients and their access to the MCP Servers provided MCPJungle MCP server
type McpClient struct {
	gorm.Model

	Name        string `json:"name" gorm:"uniqueIndex;not null"`
	Description string `json:"description"`

	AccessToken string `json:"access_token" gorm:"unique; not null"`

	// AllowList contains a list of MCP Server names that this client is allowed to view and call
	// storing the list of server names as a JSON array is a convenient way for now.
	// In the future, this will be removed in favor of a separate table for ACLs.
	AllowList datatypes.JSON `json:"allow_list" gorm:"type:jsonb; not null"`

	// ResourceAllowList contains canonical MCPJungle resource URIs this client
	// may list and read. Resource access also requires server access.
	ResourceAllowList datatypes.JSON `json:"resource_allow_list" gorm:"type:jsonb; not null;default:'[]'"`
}

func decodeAllowList(raw datatypes.JSON) ([]string, bool) {
	if len(raw) == 0 {
		return nil, false
	}
	var values []string
	if err := json.Unmarshal(raw, &values); err != nil || values == nil {
		return nil, false
	}
	return values, true
}

// ValidateAllowListJSON validates an ACL as a JSON array of strings.
func ValidateAllowListJSON(raw datatypes.JSON) bool {
	_, ok := decodeAllowList(raw)
	return ok
}

// CheckHasServerAccess returns true if this client has access to the specified MCP server.
// If not, it returns false.
func (c *McpClient) CheckHasServerAccess(serverName string) bool {
	if c == nil {
		return false
	}
	allowedServers, ok := decodeAllowList(c.AllowList)
	if !ok {
		return false
	}
	for _, allowed := range allowedServers {
		// If the client's allow list contains wildcard, then it is allowed to access all mcp servers
		if allowed == types.AllowAllMcpServers || allowed == serverName {
			return true
		}
	}
	return false
}

// CheckHasResourceAccess returns true only when the client has both access to
// the resource's server and an explicit resource URI grant.
func (c *McpClient) CheckHasResourceAccess(resourceURI, serverName string) bool {
	if c == nil {
		return false
	}
	if !c.CheckHasServerAccess(serverName) {
		return false
	}
	allowedResources, ok := decodeAllowList(c.ResourceAllowList)
	if !ok {
		return false
	}
	for _, allowed := range allowedResources {
		if allowed == types.AllowAllMcpResources || allowed == resourceURI {
			return true
		}
	}
	return false
}

// BeforeCreate keeps direct repository/import paths compatible with the
// non-null ACL columns while preserving fail-closed empty access.
func (c *McpClient) BeforeCreate(_ *gorm.DB) error {
	if c.AllowList == nil {
		c.AllowList = datatypes.JSON("[]")
	}
	if c.ResourceAllowList == nil {
		c.ResourceAllowList = datatypes.JSON("[]")
	}
	return nil
}
