package handlers

import (
    "net/http"

    "verktygsdata.se/internal/view"
)

// HomeHandler creates a handler for the home page.
func HomeHandler(pageRenderer *view.ViewRenderer) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        if r.URL.Path != "/" {
            http.NotFound(w, r)
            return
        }
        pageRenderer.RenderPageWithTemplate(w, "home", "Home")
    }
}
