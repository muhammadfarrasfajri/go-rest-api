package controller

import (
	"go-restfullapi/halper"
	"go-restfullapi/model/web"
	"go-restfullapi/service"
	"net/http"
	"strconv"

	_ "github.com/go-sql-driver/mysql"
	"github.com/julienschmidt/httprouter"
)

type CategoryControllerImpl struct {
	CategoryService service.CategoryService
}

func NewCategoryController( categoryservice service.CategoryService) *CategoryControllerImpl{
	return &CategoryControllerImpl{
		CategoryService: categoryservice,
	}
}

func (controller *CategoryControllerImpl) Create(write http.ResponseWriter, request *http.Request, params httprouter.Params){
	categoryRequest := web.CategoryRequestRepository{}
	halper.ReadFromRequestBody(request, &categoryRequest)

	categoryResponse := controller.CategoryService.Create(request.Context(), categoryRequest)
	webResponse := web.WebResponse{
		Code:   200,
		Status: "OK",
		Data:   categoryResponse,
	}
	halper.WriteFromResponseBody(write, webResponse)
}

func (controller *CategoryControllerImpl) Update(write http.ResponseWriter, request *http.Request, params httprouter.Params){
	categoryUpdateRequest := web.CategoryUpdateRequest{}
	halper.ReadFromRequestBody(request, &categoryUpdateRequest)
	
	categoryId := params.ByName("categoryId")
	id, err := strconv.Atoi(categoryId)
	halper.Panic(err)

	categoryUpdateRequest.Id = id

	categoryResponse := controller.CategoryService.Update(request.Context(), categoryUpdateRequest)

	webResponse := web.WebResponse{
		Code:   200,
		Status: "OK",
		Data:   categoryResponse,
	}
	halper.WriteFromResponseBody(write, webResponse)
}

func (controller *CategoryControllerImpl) Delete(write http.ResponseWriter, request *http.Request, params httprouter.Params){
	Id := params.ByName("categoryId")
	id, err := strconv.Atoi(Id)
	halper.Panic(err)

	controller.CategoryService.Delete(request.Context(), id)
	webResponse := web.WebResponse{
		Code:   200,
		Status: "OK",
	}
	halper.WriteFromResponseBody(write, webResponse)
}

func (controller *CategoryControllerImpl) FindById(write http.ResponseWriter, request *http.Request, params httprouter.Params){
	Id := params.ByName("categoryId")
	id, err := strconv.Atoi(Id)
	halper.Panic(err)

	categoryResponse := controller.CategoryService.FindById(request.Context(), id)
	webResponse := web.WebResponse{
		Code:   200,
		Status: "OK",
		Data:   categoryResponse,
	}
	halper.WriteFromResponseBody(write, webResponse)
}

func (controller *CategoryControllerImpl) FindAll(write http.ResponseWriter, request *http.Request, params httprouter.Params){
	categoryResponse := controller.CategoryService.FindAll(request.Context())
	webResponse := web.WebResponse{
		Code:   200,
		Status: "OK",
		Data:   categoryResponse,
	}
	halper.WriteFromResponseBody(write, webResponse)
}