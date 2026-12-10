package registry_route

import (
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"ppl-m1-be/internal/usecase/registry_usecase"
	"ppl-m1-be/internal/usecase/utils"
	"ppl-m1-be/pkg/httpserver"
)

type registerRequest struct {
	Version     string         `json:"version"`
	Module      string         `json:"module"`
	Permissions []entryRequest `json:"permissions"`
}

type entryRequest struct {
	Slug              string `json:"slug"`
	Name              string `json:"name"`
	Description       string `json:"description"`
	Domain            string `json:"domain"`
	ActionDescription string `json:"action_description"`
}

type updatePermissionRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type permissionResponse struct {
	Slug        string    `json:"slug"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Domain      string    `json:"domain"`
	Module      string    `json:"module"`
	Status      string    `json:"status"`
	RoleCount   int32     `json:"role_count"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (h *Handler) ListPermissions(c *gin.Context) {
	filter, ok := permissionFilter(c)
	if !ok {
		return
	}
	result, err := h.uc.ListPermissions(c.Request.Context(), filter)
	if err != nil {
		h.writeError(c, err)
		return
	}
	httpserver.SuccessList(c, toPermissionResponses(result.Items), filter.Page, filter.PerPage, result.Total)
}

func permissionFilter(c *gin.Context) (registry_usecase.PermissionFilter, bool) {
	page, perPage, ok := httpserver.ParsePage(c)
	if !ok {
		return registry_usecase.PermissionFilter{}, false
	}
	status := c.Query("status")
	if status != "" && !slices.Contains([]string{"approved", "pending", "rejected"}, status) {
		httpserver.Fail(c, http.StatusBadRequest, httpserver.CodeInvalidParameter, "Parameter tidak valid")
		return registry_usecase.PermissionFilter{}, false
	}
	return registry_usecase.PermissionFilter{
		Query: strings.TrimSpace(c.Query("q")), Domain: c.Query("domain"),
		Module: c.Query("module"), Status: status, Page: page, PerPage: perPage,
	}, true
}

func (h *Handler) RegisterPermissions(c *gin.Context) {
	var req registerRequest
	if !bind(c, &req) {
		return
	}
	in := registry_usecase.RegisterInput{Version: req.Version, Module: req.Module}
	for _, e := range req.Permissions {
		in.Permissions = append(in.Permissions, registry_usecase.PermissionEntry(e))
	}
	items, err := h.uc.Register(c.Request.Context(), actor(c), in)
	if err != nil {
		h.writeError(c, err)
		return
	}
	httpserver.Success(c, http.StatusCreated, gin.H{"registered": toPermissionResponses(items)})
}

func (h *Handler) UpdatePermission(c *gin.Context) {
	var req updatePermissionRequest
	if !bind(c, &req) {
		return
	}
	item, err := h.uc.UpdatePermission(c.Request.Context(), actor(c), c.Param("slug"), req.Name, req.Description)
	if err != nil {
		h.writeError(c, err)
		return
	}
	httpserver.Success(c, http.StatusOK, toPermissionResponse(item))
}

func (h *Handler) DeletePermission(c *gin.Context) {
	if err := h.uc.DeletePermission(c.Request.Context(), actor(c), c.Param("slug")); err != nil {
		h.writeError(c, err)
		return
	}
	httpserver.Success(c, http.StatusOK, nil)
}

func writePayloadError(c *gin.Context, err *registry_usecase.PayloadError) {
	if err.Conflict {
		httpserver.FailFieldsStatus(c, http.StatusConflict, httpserver.CodePermissionConflict,
			"Sebagian slug sudah terdaftar", err.Fields)
		return
	}
	httpserver.FailFields(c, "Payload tidak sesuai kontrak hak akses", err.Fields)
}

func toPermissionResponse(p registry_usecase.Permission) permissionResponse {
	out := permissionResponse(p)
	out.CreatedAt = p.CreatedAt.In(utils.WIB)
	out.UpdatedAt = p.UpdatedAt.In(utils.WIB)
	return out
}

func toPermissionResponses(items []registry_usecase.Permission) []permissionResponse {
	out := make([]permissionResponse, 0, len(items))
	for _, item := range items {
		out = append(out, toPermissionResponse(item))
	}
	return out
}
