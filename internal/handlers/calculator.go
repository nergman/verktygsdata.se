package handlers

import (
    "net/http"
    "strings"

    "verktygsdata.se/internal/view"
)

// CalculatorHandler creates a handler for a calculator page.
func CalculatorHandler(subsection string, pageRenderer *view.ViewRenderer) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        title := strings.Title(strings.ReplaceAll(subsection, "_", " "))
        pageRenderer.RenderPageWithTemplate(w, subsection, title)
    }
}
