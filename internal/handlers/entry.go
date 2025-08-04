package handlers

import (
	"github.com/gorilla/mux"
	"shoreter/internal/handlers/restapi"
	"shoreter/internal/service"
)

const (
	IndexPagePath  = "/"
	RedirectToPath = "/{key}"
)

func Register(router *mux.Router, service service.ShorterService) error {
	h := restapi.NewHandlers(service)
	router.HandleFunc(IndexPagePath, h.IndexPage)
	router.HandleFunc(RedirectToPath, h.RedirectTo)
	return nil
}
