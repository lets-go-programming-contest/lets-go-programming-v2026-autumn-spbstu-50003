package main

import (
	"database/sql"
	"log"

	dbPack "github.com/a-sik/task-6/internal/db"
)

func main() {
	connStr := "user=username dbname=mydb sslmode=disable"

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	dbService := dbPack.New(db)

	names, err := dbService.GetNames()
	if err != nil {
		log.Printf("Ошибка при получении имён: %v", err)

		return
	}

	for _, name := range names {
		log.Println(name)
	}
}
