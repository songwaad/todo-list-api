package main

import (
	"log"
	"os"
	"strconv"
	"todo-api/api/routes"
	"todo-api/database"
	"todo-api/entities"
	"todo-api/usecases/auth"
	"todo-api/usecases/category"
	"todo-api/usecases/todo"
	"todo-api/usecases/user"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Error loading .env file:", err)
	}

	dbHost := os.Getenv("DB_HOST")
	dbPort, err := strconv.Atoi(os.Getenv("DB_PORT"))
	if err != nil {
		log.Fatal("Invalid DB_PORT:", err)
	}

	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")

	dbconfig := &database.DBConfig{
		Host:     dbHost,
		Port:     dbPort,
		User:     dbUser,
		Password: dbPassword,
		Name:     dbName,
	}

	db, err := database.GetDB(*dbconfig)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	log.Println("Database connection successful")

	db.AutoMigrate(&entities.User{})
	db.AutoMigrate(&entities.Category{})
	db.AutoMigrate(&entities.Todo{})

	userRepo := user.NewRepo(db)
	categoryRepo := category.NewRepo(db)
	todoRepo := todo.NewRepo(db)

	userService := user.NewService(userRepo)
	authService := auth.NewService(userRepo)
	categoryService := category.NewService(categoryRepo)
	todoService := todo.NewService(todoRepo)

	app := fiber.New()
	app.Use(cors.New(
		cors.Config{
			AllowOrigins:     "http://localhost:5173",
			AllowMethods:     "GET,POST,PUT,PATCH,DELETE",
			AllowHeaders:     "Origin,Content-Type,Accept,Authorization",
			ExposeHeaders:    "Content-Length",
			MaxAge:           300,
			AllowCredentials: true,
		},
	))

	app.Get("/", func(c *fiber.Ctx) error {
		return c.Send([]byte("Todo API is Successfully Running"))
	})

	api := app.Group("/api")
	routes.UserRoutes(api, userService)
	routes.AuthRoutes(api, authService)
	routes.CategoryRoutes(api, categoryService)
	routes.TodoRoutes(api, todoService)

	log.Fatal(app.Listen(":8080"))

}
