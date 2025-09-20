package main

import (
    "flag"
    "fmt"
    "log"
    "net/http"
    "strings"
    "time"

    "verktygsdata.se/internal/reloader"
    "verktygsdata.se/internal/view"
)

var pageRenderer *view.ViewRenderer
var fileChangeNotifier *reloader.FileChangeNotifier

func main() {
    developmentMode := flag.Bool("dev", false, "Enable development mode with CSS source maps")
    enableLogging := flag.Bool("log", false, "Enable request logging")
    flag.Parse()

    loggingEnabled := *developmentMode || *enableLogging

    pageRenderer = view.NewViewRenderer(*developmentMode)

    if *developmentMode {
        fileChangeNotifier = reloader.NewFileChangeNotifier("frontend")
        fileChangeNotifier.StartWatching(pageRenderer)
        defer fileChangeNotifier.Stop()
    }

    var handler http.Handler = http.DefaultServeMux
    if loggingEnabled {
        handler = requestLoggingMiddleware(handler)
    }

    setupRoutes(*developmentMode)

    fmt.Println("Server starting on :8080")
    if *developmentMode {
        fmt.Println("Development mode enabled - live reloading active")
    }
    if loggingEnabled {
        fmt.Println("Request logging enabled")
    }
    log.Fatal(http.ListenAndServe(":8080", handler))
}

func requestLoggingMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(responseWriter http.ResponseWriter, request *http.Request) {
        startTime := time.Now()

        wrappedWriter := &responseWriterWrapper{
            ResponseWriter: responseWriter,
            statusCode:     http.StatusOK,
        }

        next.ServeHTTP(wrappedWriter, request)

        duration := time.Since(startTime)
        log.Printf("%s %s %d %v %s",
            request.Method,
            request.URL.Path,
            wrappedWriter.statusCode,
            duration,
            request.RemoteAddr,
        )
    })
}

type responseWriterWrapper struct {
    http.ResponseWriter
    statusCode int
}

func (wrapper *responseWriterWrapper) WriteHeader(statusCode int) {
    wrapper.statusCode = statusCode
    wrapper.ResponseWriter.WriteHeader(statusCode)
}

// Flush implements the http.Flusher interface.
func (wrapper *responseWriterWrapper) Flush() {
    if flusher, ok := wrapper.ResponseWriter.(http.Flusher); ok {
        flusher.Flush()
    }
}

func setupRoutes(developmentMode bool) {
    http.HandleFunc("/", homeHandler)
    http.HandleFunc("/static/style.css", pageRenderer.ServeCSS)

    if developmentMode {
        http.HandleFunc("/static/style.css.map", pageRenderer.ServeSourceMap)
        http.HandleFunc("/live-reload", fileChangeNotifier.ServeServerSentEvents)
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
