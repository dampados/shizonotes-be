package echoapi

import (
	"net/http"
	"shizonotes-be/internal/config"

	"github.com/labstack/echo/v5"
)

// INTERFACE OF THE SERVICE
// router is its user so IT decides which methods it needs.
type serviceInterface interface {
	ValidateInput4(input string) (bool, error)
}

// DI here
type Handler struct {
	conf *config.Config
	e    *echo.Echo
	svc  serviceInterface
}

// CONSTRUCTOR
func NewHandler(conf *config.Config, e *echo.Echo, svc serviceInterface) *Handler {
	return &Handler{
		conf: conf,
		e:    e,
		svc:  svc,
	}
}

// REGISTER //
func (h *Handler) SetupEcho(e *echo.Echo) {
	h.e.HTTPErrorHandler = customHTTPErrorHandler // <-- assign error handler callback!
	// reacts to the returned error from HANDLER's METHODS

	h.e.GET("/hello", h.HelloWorld)
	h.e.POST("/testword", h.TestWord4)
	// h.e.GET("/users", h.UserGetAll, a.RequireRoles("administrators"))
	// h.e.POST("/useradd", h.UserCreateOne)
	// h.e.POST("/login", h.Login)
}

func (h *Handler) HelloWorld(c *echo.Context) error {
	return c.String(http.StatusOK, "Hello World")
}

func (h *Handler) TestWord4(c *echo.Context) error {

	// act1: check if payload is fine
	var dto dtoTestWordRequest
	if err := c.Bind(&dto); err != nil {
		return err
	}

	//act 2: valdate test word againsta service
	wordValidated, err := h.svc.ValidateInput4(dto.Payload)
	if err != nil {
		return err
	}

	// message := fmt.Spring
	return c.JSON(http.StatusOK, dtoTestWordResponse{Valid: wordValidated})

}
