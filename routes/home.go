package routes

import (
    "net/http"

    "verktygsdata.se/services"
)

// HomeHandler creates a handler for the home page.
func HomeHandler(fes *services.FrontendService) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        if r.URL.Path != "/" {
            http.NotFound(w, r)
            return
        }
        fes.RenderPageWithTemplate(w, "home", "Home")
    }
}
