package persistance

import (
	"categorylist/src/internal/config"
	"categorylist/src/internal/core/errors"
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
)

type Database struct {
	db *sql.DB
}

func ConnectToDatabase(config *config.Config) (*Database, error) {

	dataBaseUrl := fmt.Sprintf("postgresql://%s:%s@%s:%s/%s?sslmode=%s", config.DB_USER, config.DB_PASSWORD, config.DB_HOST, config.DB_PORT, config.DB_NAME, config.DB_SSLMODE)

	db, err := sql.Open("postgres", dataBaseUrl)
	if err != nil {
		fmt.Printf("error is %v", err)
		return nil, errors.ErrInternalServer
	}

	fmt.Printf("Connected to Database \n")

	err = db.Ping()
	if err != nil {
		return nil, errors.ErrInternalServer
	}
	return &Database{db: db}, nil

}