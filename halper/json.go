package halper

import (
	"encoding/json"
	"net/http"

	_ "github.com/go-sql-driver/mysql"
)

func ReadFromRequestBody(request *http.Request, result interface{}) {
	decode := json.NewDecoder(request.Body)
	err := decode.Decode(result)
	Panic(err)
}

func WriteFromResponseBody(write http.ResponseWriter, response interface{}){
	write.Header().Add("Content-Type", "application/json")
	encoder := json.NewEncoder(write)
	err := encoder.Encode(response)
	Panic(err)
}