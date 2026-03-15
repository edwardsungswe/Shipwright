package daemon

import (
	"net/http"

	"github.com/edwardsung/shipwright/daemon/handlers"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func (d *Daemon) setupRouter() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Use(middleware.Logger)

	h := handlers.New(d.Containers, d.Images)

	r.Route("/v1", func(r chi.Router) {
		// Container endpoints.
		r.Post("/containers/create", h.ContainerCreate)
		r.Post("/containers/{id}/start", h.ContainerStart)
		r.Post("/containers/{id}/stop", h.ContainerStop)
		r.Delete("/containers/{id}", h.ContainerRemove)
		r.Get("/containers", h.ContainerList)
		r.Get("/containers/{id}", h.ContainerInspect)

		// Image endpoints.
		r.Post("/images/pull", h.ImagePull)
		r.Get("/images", h.ImageList)
		r.Delete("/images/{name}", h.ImageRemove)

		// System endpoints.
		r.Get("/version", h.Version)
		r.Get("/info", h.Info)
	})

	return r
}
