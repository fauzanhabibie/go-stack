package main

import (
	"go-stack/internal/config"
	"go-stack/internal/domain/user"
	"go-stack/internal/repository/mysql"
	"go-stack/internal/routes"

	"github.com/labstack/echo/v4"
)

func main() {
	e := echo.New()
	db := config.InitDB()

	// Auto migrate model
	db.AutoMigrate(&user.User{})

	// Setup repository, service, handler
	userRepo := mysql.NewUserRepository(db)
	userService := user.NewService(userRepo)
	userHandler := user.NewHandler(userService)

	routes.Init(e, userHandler)

	e.Logger.Fatal(e.Start(":8080"))
}
