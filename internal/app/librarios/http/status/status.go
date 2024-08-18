package status

import "goyave.dev/goyave/v5"

type ErrorHandler struct {
	goyave.PanicStatusHandler
}

func (h *ErrorHandler) Handle(resp *goyave.Response, req *goyave.Request) {
	h.PanicStatusHandler.Handle(resp, req)
}
