package registry_route

import (
	"time"

	"ppl-m1-be/internal/usecase/registry_usecase"
	"ppl-m1-be/internal/usecase/repository/sqlc"
	"ppl-m1-be/internal/usecase/utils"
)

type entryRequest struct {
	Slug              string `json:"slug"`
	Name              string `json:"name"`
	Description       string `json:"description"`
	Domain            string `json:"domain"`
	ActionDescription string `json:"action_description"`
}

type registerRequest struct {
	Module      string         `json:"module"`
	Permissions []entryRequest `json:"permissions"`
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

type updateRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type actionRequest struct {
	Module      string `json:"module"`
	Code        string `json:"code"`
	Description string `json:"description"`
}

type domainStatusRequest struct {
	Status string `json:"status"`
}

func toEntry(r entryRequest) registry_usecase.Entry { return registry_usecase.Entry(r) }

func toListed(r sqlc.ListRegistryPermissionsRow) permissionResponse {
	return permissionResponse{Slug: r.Code, Name: r.Name, Description: r.Description,
		Domain: r.DomainCode, Module: r.ModuleCode, Status: string(r.Status), RoleCount: r.RoleCount,
		CreatedAt: r.CreatedAt.In(utils.WIB), UpdatedAt: r.UpdatedAt.In(utils.WIB)}
}

func toRegistered(p sqlc.Permission) permissionResponse {
	return toListed(sqlc.ListRegistryPermissionsRow{Code: p.Code, Name: p.Name,
		Description: p.Description, DomainCode: p.DomainCode, ModuleCode: p.ModuleCode,
		Status: p.Status, CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt})
}