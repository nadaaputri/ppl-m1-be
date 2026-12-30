package sso_route

import (
	"ppl-m1-be/internal/usecase/auth_usecase"
	"ppl-m1-be/internal/usecase/repository/sqlc"
	"ppl-m1-be/internal/usecase/sso_usecase"
)

type moduleResponse struct {
	Code   string `json:"code"`
	Name   string `json:"name"`
	AppURL string `json:"app_url"`
}

type handoffRequest struct {
	Module string `json:"module" binding:"required,max=30"`
}

type handoffResponse struct {
	Code        string `json:"code"`
	ExpiresIn   int    `json:"expires_in"`
	RedirectURL string `json:"redirect_url"`
}

type exchangeRequest struct {
	Code   string `json:"code" binding:"required,max=128"`
	Module string `json:"module" binding:"required,max=30"`
}

type exchangeResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
}

func toExchange(r auth_usecase.LoginResult) exchangeResponse {
	return exchangeResponse{AccessToken: r.AccessToken, TokenType: "Bearer", ExpiresIn: r.ExpiresIn}
}

func toModules(rows []sqlc.ListAccessibleModulesRow) []moduleResponse {
	out := make([]moduleResponse, 0, len(rows))
	for _, r := range rows {
		out = append(out, moduleResponse{Code: r.Code, Name: r.Name, AppURL: r.AppUrl})
	}
	return out
}

func toHandoff(r sso_usecase.HandoffResult) handoffResponse {
	return handoffResponse{Code: r.Code, ExpiresIn: r.ExpiresIn, RedirectURL: r.RedirectURL}
}