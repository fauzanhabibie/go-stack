package routes

import (
	"go-stack/internal/domain/user"

	"github.com/labstack/echo/v4"
)

func Init(e *echo.Echo, userHandler *user.Handler) {
	api := e.Group("/api/v1")

	api.POST("/register", userHandler.Register)
}
