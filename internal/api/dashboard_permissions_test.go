package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/mcpjungle/mcpjungle/internal/model"
	"github.com/mcpjungle/mcpjungle/internal/service/mcpclient"
	"github.com/mcpjungle/mcpjungle/pkg/testhelpers"
	"gorm.io/datatypes"
)

func TestDashboardClientPermissionsNormalizesNullACLsWithoutExposingTokens(t *testing.T) {
	gin.SetMode(gin.TestMode)
	setup := testhelpers.SetupTestDB(t)
	defer setup.Cleanup()

	err := setup.DB.Create(&model.McpClient{
		Name:               "legacy-client",
		Description:        "legacy",
		AccessToken:        "secret-token",
		AllowList:          datatypes.JSON("null"),
		ResourceAllowList:  datatypes.JSON("null"),
	}).Error
	testhelpers.AssertNoError(t, err)

	server := &Server{mcpClientService: mcpclient.NewMCPClientService(setup.DB)}
	router := gin.New()
	router.GET("/client-permissions", server.dashboardClientPermissionsHandler())

	req := httptest.NewRequest(http.MethodGet, "/client-permissions", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, req)

	testhelpers.AssertEqual(t, http.StatusOK, response.Code)
	testhelpers.AssertStringContains(t, response.Body.String(), `"allowed_servers":[]`)
	testhelpers.AssertStringContains(t, response.Body.String(), `"allowed_resources":[]`)
	if strings.Contains(response.Body.String(), "secret-token") {
		t.Fatal("dashboard permissions response exposed an access token")
	}
}

func TestDecodeDashboardStringListRejectsMalformedNonNullACL(t *testing.T) {
	if values, ok := decodeDashboardStringList([]byte(`{"unexpected":true}`)); ok || values != nil {
		t.Fatalf("expected malformed ACL to be rejected, got values=%v ok=%v", values, ok)
	}
}
