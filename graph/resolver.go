package graph

import (
	"go-api/usecase"
)

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require here.

type Resolver struct {
	UserUsecase usecase.UserUsecase
	PostUsecase usecase.PostUsecase
}
