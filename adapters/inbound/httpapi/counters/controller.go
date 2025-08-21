package counters

import (
	"encoding/json"
	"net/http"

	"lesson/adapters/inbound/httpapi/respond"
	"lesson/app"

	"github.com/go-chi/chi/v5"
)

type Controller struct{ UC app.UseCases }

func New(uc app.UseCases) *Controller { return &Controller{UC: uc} }

func (c *Controller) Routes(r chi.Router) {
	// We check whether you see this comment
	r.Post("/{id}/increment", c.increment)
	r.Get("/{id}", c.get)
}

type incDTO struct {
	By int `json:"by"`
}

func (c *Controller) increment(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var in incDTO
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	if err := c.UC.Increment.Handle(r.Context(), app.IncrementCounter{ID: id, By: in.By}); err != nil {
		respond.WriteAppError(w, r, err)
		return
	}
	respond.NoContent(w, r)
}

func (c *Controller) get(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	view, err := c.UC.Get.Handle(r.Context(), app.GetCounter{ID: id})
	if err != nil {
		respond.WriteAppError(w, r, err)
		return
	}
	respond.JSON(w, r, http.StatusOK, view)
}
