package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"masa/internal/handler"
	"masa/internal/repository"
	"masa/internal/routes"
	"masa/internal/service"

	_ "github.com/go-sql-driver/mysql"
	"github.com/gofiber/fiber/v2"
)

func main() {
	dbUser := "root"
	dbPass := "darshu"
	dbHost := "localhost"
	dbPort := "3306"
	dbName := "users"

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true", dbUser, dbPass, dbHost, dbPort, dbName)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	if err = db.Ping(); err != nil {
		log.Fatal("Could not reach the database:", err)
	}

	fmt.Println("Connected to MySQL successfully")

	app := fiber.New()

	userRepo := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userService)

	routes.UserRoutes(app, userHandler)

	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Go User Age API is running")
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("Server running at http://localhost:%s\n", port)
	log.Fatal(app.Listen(":" + port))
}
