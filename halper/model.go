package halper

import (
	"go-restfullapi/model/domain"
	"go-restfullapi/model/web"
	_ "github.com/go-sql-driver/mysql"
)

func ToCategoryResponse(category domain.Category) web.CategoryResponse{
	return web.CategoryResponse{
		Id: category.Id,
		Name: category.Name,
	}
}

func ToCategoryResponses(categories []domain.Category) []web.CategoryResponse{
		var categoryResponses []web.CategoryResponse
	for _, category := range categories{
		categoryResponses = append(categoryResponses, ToCategoryResponse(category))
	}
	return categoryResponses
}