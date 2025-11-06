package main

import (
	"go-restfullapi/app"
	"go-restfullapi/controller"
	"go-restfullapi/halper"
	"go-restfullapi/middleware"
	"go-restfullapi/repository"
	"go-restfullapi/service"
	"net/http"

	"github.com/go-playground/validator"
	_ "github.com/go-sql-driver/mysql"
)

func main() {


	db := app.NewDB()
	validator := validator.New()
	categoryRepository := repository.NewCategoryRepository()
	categoryService := service.NewCategoryService(categoryRepository, db, validator)
	categoryController := controller.NewCategoryController(categoryService)

	router :=app.NewReouter(categoryController)
	
	server := http.Server{
		Addr: "localhost:3000",
		Handler:middleware.NewAuthMiddleware(router),
	}
	err := server.ListenAndServe()
	halper.Panic(err)
}