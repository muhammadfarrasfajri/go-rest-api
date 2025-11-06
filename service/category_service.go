package service

import (
	"context"
	"go-restfullapi/model/web"
	_ "github.com/go-sql-driver/mysql"
)

type CategoryService interface {
	Create(ctx context.Context, request web.CategoryRequestRepository) web.CategoryResponse
	Update(ctx context.Context, request web.CategoryUpdateRequest) web.CategoryResponse
	Delete(ctx context.Context, categoryId int)
	FindById(ctx context.Context, categoryId int)web.CategoryResponse
	FindAll(ctx context.Context)[]web.CategoryResponse
}