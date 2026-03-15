package handlers

import (
	"encoding/json"
	"net/http"
	"runtime"
	"strconv"

	"github.com/edwardsung/shipwright/api/types"
	"github.com/edwardsung/shipwright/container"
	"github.com/edwardsung/shipwright/image"
	"github.com/go-chi/chi/v5"
)

// Version is set at build time.
var Version = "dev"

// Handler holds references to all managers and serves HTTP endpoints.
type Handler struct {
	containers *container.Manager
	images     *image.Manager
}

// New creates a new Handler.
func New(containers *container.Manager, images *image.Manager) *Handler {
	return &Handler{
		containers: containers,
		images:     images,
	}
}

// ContainerCreate handles POST /v1/containers/create.
func (h *Handler) ContainerCreate(w http.ResponseWriter, r *http.Request) {
	var req types.ContainerCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		types.WriteError(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		return
	}

	info, err := h.containers.Create(r.Context(), &req)
	if err != nil {
		types.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}

	types.WriteJSON(w, http.StatusCreated, &types.ContainerCreateResponse{
		ID:   info.ID,
		Name: info.Name,
	})
}

// ContainerStart handles POST /v1/containers/{id}/start.
func (h *Handler) ContainerStart(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.containers.Start(r.Context(), id); err != nil {
		types.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ContainerStop handles POST /v1/containers/{id}/stop.
func (h *Handler) ContainerStop(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	timeout := 10
	if t := r.URL.Query().Get("timeout"); t != "" {
		if parsed, err := strconv.Atoi(t); err == nil {
			timeout = parsed
		}
	}
	if err := h.containers.Stop(r.Context(), id, timeout); err != nil {
		types.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ContainerRemove handles DELETE /v1/containers/{id}.
func (h *Handler) ContainerRemove(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	force := r.URL.Query().Get("force") == "true"
	if err := h.containers.Remove(r.Context(), id, force); err != nil {
		types.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ContainerList handles GET /v1/containers.
func (h *Handler) ContainerList(w http.ResponseWriter, r *http.Request) {
	all := r.URL.Query().Get("all") == "true"
	containers, err := h.containers.List(r.Context(), all)
	if err != nil {
		types.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if containers == nil {
		containers = []types.ContainerInfo{}
	}
	types.WriteJSON(w, http.StatusOK, containers)
}

// ContainerInspect handles GET /v1/containers/{id}.
func (h *Handler) ContainerInspect(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	info, err := h.containers.Inspect(r.Context(), id)
	if err != nil {
		types.WriteError(w, http.StatusNotFound, err.Error())
		return
	}
	types.WriteJSON(w, http.StatusOK, info)
}

// ImagePull handles POST /v1/images/pull.
func (h *Handler) ImagePull(w http.ResponseWriter, r *http.Request) {
	var req types.ImagePullRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		types.WriteError(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		return
	}

	info, err := h.images.Pull(r.Context(), req.Reference)
	if err != nil {
		types.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}

	types.WriteJSON(w, http.StatusOK, info)
}

// ImageList handles GET /v1/images.
func (h *Handler) ImageList(w http.ResponseWriter, r *http.Request) {
	images, err := h.images.List(r.Context())
	if err != nil {
		types.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if images == nil {
		images = []types.ImageInfo{}
	}
	types.WriteJSON(w, http.StatusOK, images)
}

// ImageRemove handles DELETE /v1/images/{name}.
func (h *Handler) ImageRemove(w http.ResponseWriter, r *http.Request) {
	name := chi.URLParam(r, "name")
	if err := h.images.Remove(r.Context(), name); err != nil {
		types.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Version handles GET /v1/version.
func (h *Handler) Version(w http.ResponseWriter, r *http.Request) {
	types.WriteJSON(w, http.StatusOK, &types.VersionResponse{
		Version:   Version,
		GoVersion: runtime.Version(),
		OS:        runtime.GOOS,
		Arch:      runtime.GOARCH,
	})
}

// Info handles GET /v1/info.
func (h *Handler) Info(w http.ResponseWriter, r *http.Request) {
	containers, _ := h.containers.List(r.Context(), true)
	images, _ := h.images.List(r.Context())

	running := 0
	stopped := 0
	for _, c := range containers {
		if c.State == "running" {
			running++
		} else {
			stopped++
		}
	}

	types.WriteJSON(w, http.StatusOK, &types.InfoResponse{
		Containers:        len(containers),
		ContainersRunning: running,
		ContainersStopped: stopped,
		Images:            len(images),
		ServerVersion:     Version,
		DataRoot:          "/var/lib/shipwright",
	})
}
