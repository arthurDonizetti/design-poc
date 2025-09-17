package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
)

func main() {
	// create http app
	app := fiber.New()
	
	// initiate dependencies

	// register routes
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("ping")
	})

	// run app

	log.Fatal(app.Listen(":3031"))
}
