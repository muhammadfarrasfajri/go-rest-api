package app

import (
	"database/sql"
	"go-restfullapi/halper"
	"time"
	_ "github.com/go-sql-driver/mysql"
)

func NewDB() *sql.DB{
db, err := sql.Open("mysql","root:@tcp(localhost:3306)/goapi")
halper.Panic(err)

db.SetConnMaxLifetime(time.Minute * 60)	
db.SetConnMaxIdleTime(time.Minute * 10)		
db.SetMaxOpenConns(5)
db.SetMaxIdleConns(10)
return db	
}