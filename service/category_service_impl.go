package service

import (
	"context"
	"database/sql"
	"go-restfullapi/exception"
	"go-restfullapi/halper"
	"go-restfullapi/model/domain"
	"go-restfullapi/model/web"
	"go-restfullapi/repository"

	"github.com/go-playground/validator"
	_ "github.com/go-sql-driver/mysql"
)

type CategoryServiceImpl struct {
	CategoryRepository repository.CategoryRepository
	DB *sql.DB
	validator *validator.Validate
}

func NewCategoryService(categoryRepository repository.CategoryRepository, DB *sql.DB, validator *validator.Validate) CategoryService{
	return &CategoryServiceImpl{
		CategoryRepository: categoryRepository,
		DB: DB,
		validator: validator,
	}
}

func (service *CategoryServiceImpl) Create(ctx context.Context, request web.CategoryRequestRepository) web.CategoryResponse{
	err := service.validator.Struct(request)
	halper.Panic(err)
	tx, err := service.DB.Begin()
	halper.Panic(err)
	defer halper.CommitOrRollback(tx)

	category := domain.Category{
		Name : request.Name,
	}
	category = service.CategoryRepository.Save(ctx, tx, category)
	return halper.ToCategoryResponse(category)
}

func (service *CategoryServiceImpl) Update(ctx context.Context, request web.CategoryUpdateRequest) web.CategoryResponse{
	err := service.validator.Struct(request)
	halper.Panic(err)
	tx, err := service.DB.Begin()
	halper.Panic(err)
	defer halper.CommitOrRollback(tx)

	category, err := service.CategoryRepository.FindById(ctx, tx, request.Id)
	if err != nil{
		panic(exception.NewNotFoundError(err.Error()))
	}
	category.Name = request.Name
	category = service.CategoryRepository.Update(ctx, tx, category)
	return halper.ToCategoryResponse(category)
}

func (service *CategoryServiceImpl) Delete(ctx context.Context, categoryId int) {
	tx, err := service.DB.Begin()
	halper.Panic(err)
	defer halper.CommitOrRollback(tx)
	category, err := service.CategoryRepository.FindById(ctx, tx, categoryId)
		if err != nil{
		panic(exception.NewNotFoundError(err.Error()))
	}
	service.CategoryRepository.Delete(ctx, tx, category)
}

func (service *CategoryServiceImpl) FindById(ctx context.Context, categoryId int) web.CategoryResponse{
	tx, err := service.DB.Begin()
	halper.Panic(err)
	defer halper.CommitOrRollback(tx)
	category, err := service.CategoryRepository.FindById(ctx, tx, categoryId)
	if err != nil{
		panic(exception.NewNotFoundError(err.Error()))
	}
	return halper.ToCategoryResponse(category)
}

func (service *CategoryServiceImpl) FindAll(ctx context.Context) []web.CategoryResponse{
	tx, err := service.DB.Begin()
	halper.Panic(err)
	defer halper.CommitOrRollback(tx)
	categories := service.CategoryRepository.FindAll(ctx, tx)
	
	return halper.ToCategoryResponses(categories)
}