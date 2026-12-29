package sso_route

import "ppl-m1-be/internal/usecase/repository/sqlc"

type moduleResponse struct {
	Code   string `json:"code"`
	Name   string `json:"name"`
	AppURL string `json:"app_url"`
}

func toModules(rows []sqlc.ListAccessibleModulesRow) []moduleResponse {
	out := make([]moduleResponse, 0, len(rows))
	for _, r := range rows {
		out = append(out, moduleResponse{Code: r.Code, Name: r.Name, AppURL: r.AppUrl})
	}
	return out
}