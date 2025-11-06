package test

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"go-restfullapi/app"
	"go-restfullapi/controller"
	"go-restfullapi/halper"
	"go-restfullapi/middleware"
	"go-restfullapi/model/domain"
	"go-restfullapi/repository"
	"go-restfullapi/service"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/go-playground/validator"
	_ "github.com/go-sql-driver/mysql"
	"gopkg.in/go-playground/assert.v1"
)
func NewDBTest() *sql.DB{
	db, err := sql.Open("mysql","root:@tcp(localhost:3306)/goapi_test")
	halper.Panic(err)
	db.SetConnMaxLifetime(time.Minute * 60)	
	db.SetConnMaxIdleTime(time.Minute * 10)		
	db.SetMaxOpenConns(5)
	db.SetMaxIdleConns(10)
	return db	
}



func SetUpRouter(db *sql.DB) http.Handler{
	validator := validator.New()
	categoryRepository := repository.NewCategoryRepository()
	categoryService := service.NewCategoryService(categoryRepository, db, validator)
	categoryController := controller.NewCategoryController(categoryService)
	router :=app.NewReouter(categoryController)


	return middleware.NewAuthMiddleware(router)
}

func trancateCategory(db *sql.DB){
	db.Exec("TRUNCATE category")
}
func TestCreateSUccess(t *testing.T){
	db := NewDBTest()
	trancateCategory(db)
	router := SetUpRouter(db)
	requestBody := strings.NewReader(`{"name": "bjon"}`)
	request := httptest.NewRequest(http.MethodPost, "http://localhost:3000/api/categories", requestBody)
	request.Header.Add("Content-Type","application/json")
	request.Header.Add("X-API-key", "RAHASIA")

	recorde := httptest.NewRecorder()

	router.ServeHTTP(recorde, request)

	response := recorde.Result()

	assert.Equal(t, 200, response.StatusCode)

	body, _ := io.ReadAll(recorde.Body) 

	var responseBody map[string]interface{}
	json.Unmarshal(body, &responseBody) 
	fmt.Println(responseBody)
}

func TestCreateFailed(t *testing.T){
	db := NewDBTest()
	trancateCategory(db)
	router := SetUpRouter(db)
	requestBody := strings.NewReader(`{"name": ""}`)
	request := httptest.NewRequest(http.MethodPost, "http://localhost:3000/api/categories", requestBody)
	request.Header.Add("Content-Type","application/json")
	request.Header.Add("X-API-key", "RAHASIA")

	recorde := httptest.NewRecorder()

	router.ServeHTTP(recorde, request)

	response := recorde.Result()

	assert.Equal(t, 400, response.StatusCode)

	body, _ := io.ReadAll(recorde.Body) 

	var responseBody map[string]interface{}
	json.Unmarshal(body, &responseBody) 
	fmt.Println(responseBody)
}

func TestUpdateSuccess(t *testing.T){
	db := NewDBTest()
	trancateCategory(db)
	tx, _ := db.Begin()
	repository := repository.NewCategoryRepository()
	category := repository.Save(context.Background(), tx, domain.Category{
		Name: "bjon",
	})
	tx.Commit()

	router := SetUpRouter(db)
	requestBody := strings.NewReader(`{"name": "bjir"}`)
	request := httptest.NewRequest(http.MethodPut, "http://localhost:3000/api/categories/"+ strconv.Itoa(category.Id), requestBody)
	request.Header.Add("Content-Type","application/json")
	request.Header.Add("X-API-key", "RAHASIA")

	recorde := httptest.NewRecorder()

	router.ServeHTTP(recorde, request)

	response := recorde.Result()

	assert.Equal(t, 200, response.StatusCode)

	body, _ := io.ReadAll(recorde.Body) 

	var responseBody map[string]interface{}
	json.Unmarshal(body, &responseBody) 
	fmt.Println(responseBody)
}

func TestUpdateFailed(t *testing.T){
	db := NewDBTest()
	trancateCategory(db)
	tx, _ := db.Begin()
	repository := repository.NewCategoryRepository()
	category := repository.Save(context.Background(), tx, domain.Category{
		Name: "bjon",
	})
	tx.Commit()

	router := SetUpRouter(db)
	requestBody := strings.NewReader(`{"name": ""}`)
	request := httptest.NewRequest(http.MethodPut, "http://localhost:3000/api/categories/"+ strconv.Itoa(category.Id), requestBody)
	request.Header.Add("Content-Type","application/json")
	request.Header.Add("X-API-key", "RAHASIA")

	recorde := httptest.NewRecorder()

	router.ServeHTTP(recorde, request)

	response := recorde.Result()

	assert.Equal(t, 400, response.StatusCode)

	body, _ := io.ReadAll(recorde.Body) 

	var responseBody map[string]interface{}
	json.Unmarshal(body, &responseBody) 
	fmt.Println(responseBody)
}

func TestGetSuccess(t *testing.T){
	db := NewDBTest()
	trancateCategory(db)
	tx, _ := db.Begin()
	repository := repository.NewCategoryRepository()
	category := repository.Save(context.Background(), tx, domain.Category{
		Name: "farras",
	})
	tx.Commit()
	router := SetUpRouter(db)
	request := httptest.NewRequest(http.MethodGet, "http://localhost:3000/api/categories/"+ strconv.Itoa(category.Id), nil)
	request.Header.Add("X-API-key", "RAHASIA")

	recorde := httptest.NewRecorder()

	router.ServeHTTP(recorde, request)

	response := recorde.Result()

	assert.Equal(t, 200, response.StatusCode)

	body, _ := io.ReadAll(recorde.Body) 

	var responseBody map[string]interface{}
	json.Unmarshal(body, &responseBody) 
	fmt.Println(responseBody)
}

func TestGetFailed(t *testing.T){
	db := NewDBTest()
	trancateCategory(db)
	router := SetUpRouter(db)
	request := httptest.NewRequest(http.MethodGet, "http://localhost:3000/api/categories/3", nil)
	request.Header.Add("X-API-key", "RAHASIA")

	recorde := httptest.NewRecorder()

	router.ServeHTTP(recorde, request)

	response := recorde.Result()

	assert.Equal(t, 404, response.StatusCode)

	body, _ := io.ReadAll(recorde.Body) 

	var responseBody map[string]interface{}
	json.Unmarshal(body, &responseBody) 
	fmt.Println(responseBody)
}

func TestDeleteSuccess(t *testing.T){
	db := NewDBTest()
	trancateCategory(db)

	router := SetUpRouter(db)
	request := httptest.NewRequest(http.MethodDelete, "http://localhost:3000/api/categories/2", nil)
	request.Header.Add("X-API-key", "RAHASIA")

	recorde := httptest.NewRecorder()

	router.ServeHTTP(recorde, request)

	response := recorde.Result()

	assert.Equal(t, 200, response.StatusCode)
}
func TestDeleteFailed(t *testing.T){
	db := NewDBTest()
	trancateCategory(db)

	router := SetUpRouter(db)
	request := httptest.NewRequest(http.MethodDelete, "http://localhost:3000/api/categories/3", nil)
	request.Header.Add("X-API-key", "RAHASIA")

	recorde := httptest.NewRecorder()

	router.ServeHTTP(recorde, request)

	response := recorde.Result()

	assert.Equal(t, 404, response.StatusCode)
}

func TestListCategorySuccess(t *testing.T){
	db := NewDBTest()
	trancateCategory(db)

	tx, _ := db.Begin()
	repository := repository.NewCategoryRepository()
	category := repository.Save(context.Background(), tx, domain.Category{
		Name: "farras",
	})
	tx.Commit()

	router := SetUpRouter(db)

	request := httptest.NewRequest(http.MethodGet, "http://localhost:3000/api/categories", nil)
	request.Header.Add("Content-Type","application/json")
	request.Header.Add("X-API-key", "RAHASIA")

	recorde := httptest.NewRecorder()

	router.ServeHTTP(recorde, request)

	response := recorde.Result()

	assert.Equal(t, 200, response.StatusCode)

	body, _ := io.ReadAll(recorde.Body) 

	var responseBody map[string]interface{}
	json.Unmarshal(body, &responseBody) 

	var categories = responseBody["data"].([]interface{})
	categoryResponse1 := categories[0].(map[string]interface{})
	assert.Equal(t, category.Id, int(categoryResponse1["id"].(float64)))
	assert.Equal(t, category.Name, categoryResponse1["name"])

	fmt.Println(responseBody)
}