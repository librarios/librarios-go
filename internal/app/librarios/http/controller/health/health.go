package health

import (
	"net/http"

	"goyave.dev/goyave/v5"
)

type Controller struct {
	goyave.Component
}

func NewController() *Controller {
	return &Controller{}
}

func (c *Controller) RegisterRoutes(router *goyave.Router) {
	router.Get("/health", c.Health)
}

// Health
// @Summary Health check endpoint
// @Description Returns OK if the service is healthy
// @Tags health
// @Produce json
// @Success 200 {string} string "OK"
// @Router /health [get]
func (c *Controller) Health(resp *goyave.Response, req *goyave.Request) {
	resp.JSON(http.StatusOK, "OK")
}
