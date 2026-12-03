package migrations

import (
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/mcpjungle/mcpjungle/internal/model"
	"gorm.io/gorm"
)

type legacyMcpClient struct {
	gorm.Model
	Name        string `gorm:"uniqueIndex;not null"`
	Description string
	AccessToken string `gorm:"unique;not null"`
	AllowList   []byte `gorm:"type:json;not null"`
}

func (legacyMcpClient) TableName() string { return "mcp_clients" }

func TestMigrateAddsResourceAllowListToExistingClients(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	if err := db.AutoMigrate(&legacyMcpClient{}); err != nil {
		t.Fatalf("create legacy schema: %v", err)
	}
	if err := db.Create(&legacyMcpClient{
		Name:        "legacy-client",
		Description: "legacy",
		AccessToken: "legacy-token",
		AllowList:   []byte("[]"),
	}).Error; err != nil {
		t.Fatalf("create legacy client: %v", err)
	}

	if err := Migrate(db); err != nil {
		t.Fatalf("migrate legacy schema: %v", err)
	}

	var client model.McpClient
	if err := db.Where("name = ?", "legacy-client").First(&client).Error; err != nil {
		t.Fatalf("read migrated client: %v", err)
	}
	if string(client.ResourceAllowList) != "[]" {
		t.Fatalf("expected empty resource ACL after migration, got %q", client.ResourceAllowList)
	}
}
