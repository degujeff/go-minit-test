package routes

import (
	"os"
	ctrl "training/controllers"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/basicauth"
)

func IndexRoute(app *fiber.App) {
	api := app.Group("/api")
	v1 := api.Group("/v1")

	authUser := os.Getenv("BASIC_AUTH_USER")
	authPassword := os.Getenv("BASIC_AUTH_PASS")
	authMiddleware := basicAuth(map[string]string{
		authUser: authPassword,
	})

	users := v1.Group("/users")
	{
		// Read (GET) ไม่ติด Basic Auth
		users.Get("/", ctrl.GetUsers)
		users.Get("/generation", ctrl.GetUserGenerationSummary)
		users.Get("/search", ctrl.SearchUsers)
		users.Get("/:id", ctrl.GetUser)

		// Write (POST, PUT, DELETE) ติด Basic Auth
		users.Post("/", authMiddleware, ctrl.CreateUser)
		users.Put("/:id", authMiddleware, ctrl.UpdateUser)
		users.Delete("/:id", authMiddleware, ctrl.DeleteUser)
	}
}

func basicAuth(users map[string]string) fiber.Handler {
	return basicauth.New(basicauth.Config{
		Users: users,
		Unauthorized: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"status":  "error",
				"message": "Unauthorized",
			})
		},
	})
}
