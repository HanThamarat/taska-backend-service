package main

import (
	"log"
	"os"
	// "time"

	"github.com/HanThamarat/TASKA-CLIENT/pkg/database"
	"github.com/HanThamarat/TASKA-CLIENT/pkg/rabbitmq"
	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
)



func main() {

	if err := godotenv.Load(); err != nil {
		log.Fatalln("No .env file found, relying on system env");
	}

	db:= database.IntialDB();

	db.AutoMigrate();

	rabbitmq.RabbitMqCon();

	for i := 0; i < 1000; i++ {
		rabbitmq.RabbitMqPub("test", "Hello, Message q");
	}	

	msg := rabbitmq.RabbitMqSub("test");

	for d := range msg {
		log.Printf("Received: %s", d.Body)
		// Acknowledge message after successful processing
		d.Ack(false)
	}
	

	app := fiber.New();

	port := os.Getenv("PORT");
	app.Listen(port);
}