package main

import (
	"log"
	"os"

	"github.com/HanThamarat/TASKA-CLIENT/internal/domain"
	"github.com/HanThamarat/TASKA-CLIENT/pkg/database"
	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
)



func main() {

	if err := godotenv.Load(); err != nil {
		log.Fatalln("No .env file found, relying on system env");
	}

	db:= database.IntialDB();

	db.AutoMigrate(
		&domain.Administrator{},
		&domain.AdministratorRole{},
	);

	app := fiber.New();

	port := os.Getenv("PORT");
	app.Listen(port);
}