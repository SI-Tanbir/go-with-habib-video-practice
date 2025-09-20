package db

import (
	"fmt"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq" // PostgreSQL driver
)

func GetConnectionString() string {
	// user -> postgres
	// password -> 123456
	// host -> localhost
	// port -> 5432
	// dbname -> go-with-habib-video

	return "user=postgres password=12345 host=localhost port=5432 dbname=store "
}

func NewConnection() (*sqlx.DB, error) {
	db, err := sqlx.Connect("postgres", GetConnectionString())

	if err != nil {
		fmt.Println(err)
		return nil, err
	}

	return db, nil

}
