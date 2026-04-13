package main

import (
	"project-management/config"
	"project-management/controllers"
	"project-management/middleware"

	"github.com/gofiber/fiber/v2"
)

func main() {
	config.ConnectDB()

	app := fiber.New()

	// Route public
	app.Post("/register", controllers.Register)
	app.Post("/login", controllers.Login)

	// Route butuh token
	api := app.Group("/api", middleware.Auth)

	api.Get("/profile", func(c *fiber.Ctx) error {
		userID := c.Locals("user_id")
		return c.JSON(fiber.Map{
			"message": "Berhasil mendapatkan data profile",
			"user_id": userID,
		})
	})
	api.Post("/projects", controllers.CreateProject)
	api.Get("/projects", controllers.GetMyProject)
	api.Get("/lists", controllers.GetMyList)
	api.Post("/lists", controllers.CreateList)
	api.Get("/cards", controllers.GetMyCard)
	api.Post("/cards", controllers.CreateCard)

	app.Listen(":3000")
}
