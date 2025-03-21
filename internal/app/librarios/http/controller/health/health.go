package health

import (
	"goyave.dev/goyave/v5"
	"net/http"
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

func (c *Controller) Health(resp *goyave.Response, req *goyave.Request) {
	resp.JSON(http.StatusOK, "OK")
}
