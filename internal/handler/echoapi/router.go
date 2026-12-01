package echoapi

import (
	"net/http"
	"shizonotes-be/internal/config"

	"github.com/labstack/echo/v5"
)

// DI here
type Handler struct {
	conf *config.Config
	e    *echo.Echo
	// svc *service.MainService

}

// CONSTRUCTOR
func NewHandler(conf *config.Config, e *echo.Echo) *Handler {
	return &Handler{
		conf: conf,
		e:    e,
	}
}

// REGISTER //
func (h *Handler) RegisterRoutes(e *echo.Echo) {
	h.e.GET("/hello", h.HelloWorld)
	// h.e.GET("/users", h.UserGetAll, a.RequireRoles("administrators"))
	// h.e.POST("/useradd", h.UserCreateOne)
	// h.e.POST("/login", h.Login)
}

func (h *Handler) HelloWorld(c *echo.Context) error {
	return c.String(http.StatusOK, "Hello World")
}
