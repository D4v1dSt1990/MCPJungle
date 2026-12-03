package api

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mcpjungle/mcpjungle/internal/model"
)

type dashboardClientPermissions struct {
	Name               string   `json:"name"`
	Description        string   `json:"description"`
	AllowedServers     []string `json:"allowed_servers"`
	AllowedResources   []string `json:"allowed_resources"`
}

type dashboardClientPermissionsResponse struct {
	Clients []dashboardClientPermissions `json:"clients"`
}

func (s *Server) dashboardOverviewHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		mode := c.MustGet("mode").(model.ServerMode)
		resp, err := s.dashboardService.Overview(mode, requestBaseURL(c))
		if err != nil {
			handleServiceError(c, err)
			return
		}
		c.JSON(http.StatusOK, resp)
	}
}

func (s *Server) dashboardServersHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		resp, err := s.dashboardService.Servers()
		if err != nil {
			handleServiceError(c, err)
			return
		}
		c.JSON(http.StatusOK, resp)
	}
}

func (s *Server) dashboardToolsHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		resp, err := s.dashboardService.Tools()
		if err != nil {
			handleServiceError(c, err)
			return
		}
		c.JSON(http.StatusOK, resp)
	}
}

func (s *Server) dashboardPromptsHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		resp, err := s.dashboardService.Prompts()
		if err != nil {
			handleServiceError(c, err)
			return
		}
		c.JSON(http.StatusOK, resp)
	}
}

func (s *Server) dashboardResourcesHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		resp, err := s.dashboardService.Resources()
		if err != nil {
			handleServiceError(c, err)
			return
		}
		c.JSON(http.StatusOK, resp)
	}
}

func (s *Server) dashboardDiagnosticsHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		mode := c.MustGet("mode").(model.ServerMode)
		resp, err := s.dashboardService.Diagnostics(mode, requestBaseURL(c))
		if err != nil {
			handleServiceError(c, err)
			return
		}
		c.JSON(http.StatusOK, resp)
	}
}

func (s *Server) dashboardClientPermissionsHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		clients, err := s.mcpClientService.ListClients()
		if err != nil {
			handleServiceError(c, err)
			return
		}

		permissions := make([]dashboardClientPermissions, 0, len(clients))
		for _, client := range clients {
			if client == nil {
				continue
			}
			allowedServers, ok := decodeDashboardStringList(client.AllowList)
			if !ok {
				handleServiceError(c, fmt.Errorf("invalid client allow_list"))
				return
			}
			allowedResources, ok := decodeDashboardStringList(client.ResourceAllowList)
			if !ok {
				handleServiceError(c, fmt.Errorf("invalid client resource_allow_list"))
				return
			}
			permissions = append(permissions, dashboardClientPermissions{
				Name:             client.Name,
				Description:      client.Description,
				AllowedServers:   allowedServers,
				AllowedResources: allowedResources,
			})
		}
		c.JSON(http.StatusOK, dashboardClientPermissionsResponse{Clients: permissions})
	}
}

func decodeDashboardStringList(raw []byte) ([]string, bool) {
	if len(raw) == 0 {
		return []string{}, true
	}
	var values *[]string
	if err := json.Unmarshal(raw, &values); err != nil {
		return nil, false
	}
	if values == nil {
		return []string{}, true
	}
	return *values, true
}

func requestBaseURL(c *gin.Context) string {
	scheme := "http"
	if c.Request.TLS != nil || c.GetHeader("X-Forwarded-Proto") == "https" {
		scheme = "https"
	}
	return scheme + "://" + c.Request.Host
}
