package main

import (
	"fmt"
	config "go-mifos-demo/configs"
	db "go-mifos-demo/internal/databases"
	migrate "go-mifos-demo/internal/databases/migration"
	savings "go-mifos-demo/internal/portfolio/savings/route"
	"log"
	"net/http"
	"os"
)

func main() {

	config.LoadEnv()

	conn := db.Connect() // ✅ initialize connection

	// pass it to wherever you need it
	migrate.AutoMigrate(conn)

	log.Println("App started successfully")

	savings.RegisterRoutes()

	log.Println("Server started on :8080")

	log.Fatal(
		http.ListenAndServe(":8080", nil),
	)

	fmt.Println("DB_USER =", os.Getenv("DB_USER"))
	fmt.Println("DB_HOST =", os.Getenv("DB_HOST"))
	fmt.Println("DB_PORT =", os.Getenv("DB_PORT"))

	log.Println("Database connected")
}
