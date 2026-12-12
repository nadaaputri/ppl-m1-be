package user_route

import "ppl-m1-be/internal/usecase/user_usecase"

type Handler struct {
	uc *user_usecase.Usecase
}