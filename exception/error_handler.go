package exception

import (
	"go-restfullapi/halper"
	"go-restfullapi/model/web"
	"net/http"

	"github.com/go-playground/validator"
)

func ErrorHandler(writer http.ResponseWriter, request *http.Request, err interface{}){

	if notFoundError(writer, request, err){
		return 
	}

	if validationErrors(writer, request, err){
		return
	}

	InternalServerError(writer, request, err)
}

func validationErrors(writer http.ResponseWriter, request *http.Request, err interface{}) bool {
	exception, ok := err.(validator.ValidationErrors)
	if ok {
		writer.Header().Set("Content-Type", "application/json")
		writer.WriteHeader(http.StatusBadRequest)
		webResponse := web.WebResponse{
		Code:   http.StatusBadRequest,
		Status: "BAD REQUEST",
		Data:   exception.Error(),
	}
	halper.WriteFromResponseBody(writer, webResponse)
		return true
	} else{
		return false
	}
}

func notFoundError(writer http.ResponseWriter, request *http.Request, err interface{}) bool{
	exception, ok := err.(NotFoundError)
	if ok{
		writer.Header().Set("Content-Type", "application/json")
		writer.WriteHeader(http.StatusNotFound)
		webResponse := web.WebResponse{
		Code:   http.StatusNotFound,
		Status: "NOT FOUND",
		Data:   exception.Error,
	}
	halper.WriteFromResponseBody(writer, webResponse)
		return true
	} else{
		return false
	}
}

func InternalServerError(writer http.ResponseWriter, request *http.Request, err interface{}){
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(http.StatusInternalServerError)
	webResponse := web.WebResponse{
		Code:   http.StatusInternalServerError,
		Status: "Internal Server Error",
		Data:   err,
	}
	halper.WriteFromResponseBody(writer, webResponse)
}