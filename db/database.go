package db

import (
	"fmt"
	"os"
	"todo-api/ent"

	_ "github.com/lib/pq"
)

var db *ent.Client

func InitDB() error {
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		os.Getenv("DB_HOST"), os.Getenv("DB_PORT"), os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"), os.Getenv("DB_NAME"))

	var err error
	db, err = ent.Open("postgres", dsn)

	return err
}

func GetDB() *ent.Client {
	return db
}
