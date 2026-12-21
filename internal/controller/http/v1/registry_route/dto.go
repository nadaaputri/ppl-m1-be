package registry_route

import (
	"time"

	"ppl-m1-be/internal/usecase/registry_usecase"
	"ppl-m1-be/internal/usecase/utils"
)

type createModuleRequest struct {
	Code        string  `json:"code"`
	Name        string  `json:"name"`
	AdminUserID *int32  `json:"admin_user_id"`
	AppURL      *string `json:"app_url"`
}

type updateModuleRequest struct {
	Name        string  `json:"name"`
	AdminUserID *int32  `json:"admin_user_id"`
	AppURL      *string `json:"app_url"`
}

type createDomainRequest struct {
	Module      string `json:"module"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type proposeActionRequest struct {
	Module      string `json:"module"`
	Code        string `json:"code"`
	Description string `json:"description"`
}

type domainStatusRequest struct {
	Status string `json:"status"`
}

type moduleResponse struct {
	Code            string    `json:"code"`
	Name            string    `json:"name"`
	AdminUserID     *int32    `json:"admin_user_id"`
	AdminName       *string   `json:"admin_name"`
	AppURL          *string   `json:"app_url"`
	DomainCount     int32     `json:"domain_count"`
	PermissionCount int32     `json:"permission_count"`
	CreatedAt       time.Time `json:"created_at"`
}

type domainResponse struct {
	Code            string    `json:"code"`
	Name            string    `json:"name"`
	Description     *string   `json:"description"`
	Module          string    `json:"module"`
	Status          string    `json:"status"`
	PermissionCount int32     `json:"permission_count"`
	CreatedAt       time.Time `json:"created_at"`
}

type actionResponse struct {
	Code            string  `json:"code"`
	Description     string  `json:"description"`
	IsStandard      bool    `json:"is_standard"`
	Module          *string `json:"module"`
	Status          string  `json:"status"`
	PermissionCount int     `json:"permission_count"`
}

type permissionSummaryResponse struct {
	Slug   string `json:"slug"`
	Domain string `json:"domain"`
	Module string `json:"module"`
	Status string `json:"status"`
}

type referenceResponse struct {
	Modules     []moduleResponse            `json:"modules"`
	Domains     []domainResponse            `json:"domains"`
	Actions     []actionResponse            `json:"actions"`
	Permissions []permissionSummaryResponse `json:"permissions"`
}

func toModuleResponse(m registry_usecase.Module) moduleResponse {
	return moduleResponse{
		Code: m.Code, Name: m.Name, AdminUserID: m.AdminUserID, AdminName: m.AdminName,
		AppURL:      m.AppURL,
		DomainCount: m.DomainCount, PermissionCount: m.PermissionCount,
		CreatedAt: m.CreatedAt.In(utils.WIB),
	}
}

func toDomainResponse(d registry_usecase.Domain) domainResponse {
	return domainResponse{
		Code: d.Code, Name: d.Name, Description: d.Description, Module: d.Module,
		Status: d.Status, PermissionCount: d.PermissionCount,
		CreatedAt: d.CreatedAt.In(utils.WIB),
	}
}

func toReferenceResponse(r registry_usecase.Reference) referenceResponse {
	out := referenceResponse{
		Modules:     make([]moduleResponse, 0, len(r.Modules)),
		Domains:     make([]domainResponse, 0, len(r.Domains)),
		Actions:     make([]actionResponse, 0, len(r.Actions)),
		Permissions: make([]permissionSummaryResponse, 0, len(r.Permissions)),
	}
	for _, m := range r.Modules {
		out.Modules = append(out.Modules, toModuleResponse(m))
	}
	for _, d := range r.Domains {
		out.Domains = append(out.Domains, toDomainResponse(d))
	}
	for _, a := range r.Actions {
		out.Actions = append(out.Actions, actionResponse(a))
	}
	for _, p := range r.Permissions {
		out.Permissions = append(out.Permissions, permissionSummaryResponse(p))
	}
	return out
}
