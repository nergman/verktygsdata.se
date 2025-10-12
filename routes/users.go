package routes

import (
	"net/http"

	// "verktygsdata.se/internal/context"
	// "verktygsdata.se/internal/rand"
	"verktygsdata.se/services"
)

// HomeHandler creates a handler for the home page.
func UsersHandler(fes *services.FrontendService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		fes.RenderPageWithTemplate(w, "users", "NIGRO")
	}
}
