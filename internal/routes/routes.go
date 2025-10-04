package routes

import (
    "log"
    "net/http"
    "strings"
    "time"

    "verktygsdata.se/internal/handlers"
    "verktygsdata.se/internal/reloader"
    "verktygsdata.se/internal/view"
)

// NewRouter creates and configures a new router.
func NewRouter(
    developmentMode bool,
    loggingEnabled bool,
    pageRenderer *view.ViewRenderer,
    fileChangeNotifier *reloader.FileChangeNotifier,
) http.Handler {
    mux := http.NewServeMux()

    setupRoutes(mux, developmentMode, pageRenderer, fileChangeNotifier)

    var handler http.Handler = mux
    if loggingEnabled {
        handler = requestLoggingMiddleware(handler)
    }

    return handler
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

func setupRoutes(
    mux *http.ServeMux,
    developmentMode bool,
    pageRenderer *view.ViewRenderer,
    fileChangeNotifier *reloader.FileChangeNotifier,
) {
    mux.HandleFunc("/", handlers.HomeHandler(pageRenderer))
    mux.HandleFunc("/static/style.css", pageRenderer.ServeCSS)

    if developmentMode {
        mux.HandleFunc("/static/style.css.map", pageRenderer.ServeSourceMap)
        mux.HandleFunc("/live-reload", fileChangeNotifier.ServeServerSentEvents)
    }

    calculatorPages := []string{"millspeed", "rodcalc", "turningtime"}
    for _, page := range calculatorPages {
        path := "/" + page
        mux.HandleFunc(path, handlers.CalculatorHandler(page, pageRenderer))
        mux.HandleFunc(path+"/", redirectToWithoutSlash)
    }
}

func redirectToWithoutSlash(responseWriter http.ResponseWriter, request *http.Request) {
    targetPath := strings.TrimSuffix(request.URL.Path, "/")
    http.Redirect(responseWriter, request, targetPath, http.StatusMovedPermanently)
}
