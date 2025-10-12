package routes

import (
    "net/http"
    "strings"

    "verktygsdata.se/services"
)

// CalculatorHandler creates a handler for a calculator page.
func CalculatorHandler(subsection string, fes *services.FrontendService) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        title := strings.Title(strings.ReplaceAll(subsection, "_", " "))
        fes.RenderPageWithTemplate(w, subsection, title)
    }
}
