package main

import (
	"log"

	"Task3/database"
	"Task3/handlers"

	"github.com/gofiber/fiber/v2"
)

func main() {
	app := fiber.New()

	if err := database.Connect(); err != nil {
		log.Fatal("Error connecting to the database:", err)
	}

	api := app.Group("/posts")
	api.Post("/", handlers.CreatePost)
	api.Get("/", handlers.GetPosts)
	api.Get("/:id", handlers.GetPost)
	api.Put("/:id", handlers.UpdatePost)
	api.Delete("/:id", handlers.DeletePost)

	log.Fatal(app.Listen(":3000"))
}
