package main

import (
    "flag"
    "fmt"
    "log"
    "net/http"
    "strings"

    "verktygsdata.se/internal/view"
)

var pageRenderer *view.ViewRenderer

func main() {
    developmentMode := flag.Bool("dev", false, "Enable development mode with CSS source maps")
    flag.Parse()

    pageRenderer = view.NewViewRenderer(*developmentMode)
    setupRoutes(*developmentMode)

    fmt.Println("Server starting on :8080")
    if *developmentMode {
        fmt.Println("Development mode enabled - CSS source maps available")
    }
    log.Fatal(http.ListenAndServe(":8080", nil))
}

func setupRoutes(developmentMode bool) {
    http.HandleFunc("/", homeHandler)
    http.HandleFunc("/static/style.css", pageRenderer.ServeCSS)
    
    if developmentMode {
        http.HandleFunc("/static/style.css.map", pageRenderer.ServeSourceMap)
    }

    for _, subsection := range pageRenderer.GetValidSubsections() {
        if subsection != "home" {
            path := "/" + subsection
            http.HandleFunc(path, createSubsectionHandler(subsection))
            http.HandleFunc(path+"/", redirectToWithoutSlash)
        }
    }
}

func createSubsectionHandler(subsection string) http.HandlerFunc {
    return func(responseWriter http.ResponseWriter, request *http.Request) {
        title := strings.Title(strings.ReplaceAll(subsection, "_", " "))
        pageRenderer.RenderPageWithTemplate(responseWriter, subsection, title)
    }
}

func redirectToWithoutSlash(responseWriter http.ResponseWriter, request *http.Request) {
    targetPath := strings.TrimSuffix(request.URL.Path, "/")
    http.Redirect(responseWriter, request, targetPath, http.StatusMovedPermanently)
}

func homeHandler(responseWriter http.ResponseWriter, request *http.Request) {
    if request.URL.Path != "/" {
        http.NotFound(responseWriter, request)
        return
    }
    pageRenderer.RenderPageWithTemplate(responseWriter, "home", "Home")
}
