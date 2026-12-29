package registry_route

import "time"

type moduleRequest struct {
	Code        string  `json:"code"`
	Name        string  `json:"name"`
	AdminUserID *int32  `json:"admin_user_id"`
	AppURL      *string `json:"app_url"`
}

type domainRequest struct {
	Module      string `json:"module"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type moduleResponse struct {
	Code            string    `json:"code"`
	Name            string    `json:"name"`
	AdminUserID     *int32    `json:"admin_user_id"`
	AdminName       *string   `json:"admin_name"`
	AppURL 			*string   `json:"app_url"`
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
	PermissionCount int32   `json:"permission_count"`
}

type indexResponse struct {
	Slug   string `json:"slug"`
	Domain string `json:"domain"`
	Module string `json:"module"`
	Status string `json:"status"`
}