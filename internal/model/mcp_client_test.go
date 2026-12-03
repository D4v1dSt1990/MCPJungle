package model

import (
	"fmt"
	"testing"

	"github.com/mcpjungle/mcpjungle/pkg/types"
	"gorm.io/datatypes"
)

func TestMcpClient_CheckHasServerAccess(t *testing.T) {
	cases := []struct {
		name   string
		allow  datatypes.JSON
		server string
		want   bool
	}{
		{
			name:   "nil allow list",
			allow:  datatypes.JSON(nil),
			server: "server-1",
			want:   false,
		},
		{
			name:   "empty array",
			allow:  datatypes.JSON("[]"),
			server: "server-1",
			want:   false,
		},
		{
			name:   "global wildcard grants access",
			allow:  datatypes.JSON(fmt.Sprintf(`["%s"]`, types.AllowAllMcpServers)),
			server: "any-server",
			want:   true,
		},
		{
			name:   "global wildcard mixed with other names",
			allow:  datatypes.JSON(fmt.Sprintf(`["%s","server-a","server-b"]`, types.AllowAllMcpServers)),
			server: "any-server",
			want:   true,
		},
		{
			name:   "exact match allowed",
			allow:  datatypes.JSON(`["server-a","server-b"]`),
			server: "server-b",
			want:   true,
		},
		{
			name:   "exact match not present",
			allow:  datatypes.JSON(`["server-a","server-b"]`),
			server: "server-c",
			want:   false,
		},
		{
			name:   "malformed json returns false",
			allow:  datatypes.JSON("not-json"),
			server: "server-a",
			want:   false,
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			client := &McpClient{AllowList: tc.allow}
			got := client.CheckHasServerAccess(tc.server)
			if got != tc.want {
				t.Fatalf("case %q: CheckHasServerAccess(%q) = %v, want %v", tc.name, tc.server, got, tc.want)
			}
		})
	}
}

func TestMcpClient_CheckHasResourceAccess(t *testing.T) {
	client := &McpClient{
		AllowList:         datatypes.JSON(`["server-a"]`),
		ResourceAllowList: datatypes.JSON(`["mcpj://res/server-a/abc"]`),
	}
	if !client.CheckHasResourceAccess("mcpj://res/server-a/abc", "server-a") {
		t.Fatal("explicit resource grant should be allowed")
	}
	if client.CheckHasResourceAccess("mcpj://res/server-a/other", "server-a") {
		t.Fatal("resource outside the explicit grant should be denied")
	}
	if client.CheckHasResourceAccess("mcpj://res/server-b/abc", "server-b") {
		t.Fatal("server access remains a required condition")
	}
}

func TestValidateResourceAllowListJSONRejectsNonCanonicalGrants(t *testing.T) {
	for _, raw := range []datatypes.JSON{
		datatypes.JSON(`[]`),
		datatypes.JSON(`["*"]`),
		datatypes.JSON(`["mcpj://res/server-a/abc"]`),
	} {
		if !ValidateResourceAllowListJSON(raw) {
			t.Fatalf("expected valid resource ACL: %s", raw)
		}
	}
	for _, raw := range []datatypes.JSON{
		datatypes.JSON(`null`),
		datatypes.JSON(`["server-a"]`),
		datatypes.JSON(`["mcpj://res/server-a/abc/extra"]`),
		datatypes.JSON(`["mcpj://res/server-a/a b"]`),
	} {
		if ValidateResourceAllowListJSON(raw) {
			t.Fatalf("expected invalid resource ACL: %s", raw)
		}
	}
}

func TestMcpClient_NilReceiverFailsClosed(t *testing.T) {
	var client *McpClient
	if client.CheckHasServerAccess("server-a") {
		t.Fatal("nil client must not have server access")
	}
	if client.CheckHasResourceAccess("mcpj://res/server-a/abc", "server-a") {
		t.Fatal("nil client must not have resource access")
	}
}
