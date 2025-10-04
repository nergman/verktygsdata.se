package main

import (
    "flag"
    "fmt"
    "log"
    "os"
    "os/signal"
    "syscall"
    "net/http"
    "verktygsdata.se/internal/reloader"
    "verktygsdata.se/internal/routes"
    "verktygsdata.se/internal/view"
)

func main() {
    developmentMode := flag.Bool("dev", false, "Enable development mode with CSS source maps")
    enableLogging := flag.Bool("log", false, "Enable request logging")
    port := flag.Int("port", 8080, "Port for the server to listen on")
    flag.Parse()

    loggingEnabled := *developmentMode || *enableLogging

    pageRenderer := view.NewViewRenderer(*developmentMode)

    var fileChangeNotifier *reloader.FileChangeNotifier
    if *developmentMode {
        fileChangeNotifier = reloader.NewFileChangeNotifier("frontend")
        fileChangeNotifier.StartWatching(pageRenderer)
        defer fileChangeNotifier.Stop()
    }

    router := routes.NewRouter(*developmentMode, loggingEnabled, pageRenderer, fileChangeNotifier)

    server := http.Server{
		Addr:    fmt.Sprintf(":%d", *port),
		Handler: router,
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	http.DefaultClient.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		// Copy cookies from the redirect to the new request
		if len(via) >= 1 {
			for _, cookie := range via[0].Cookies() {
				req.AddCookie(cookie)
			}
		}
		return nil
	}

	go func() {
        
		fmt.Printf("Server started at: %s\n", server.Addr)
        if *developmentMode {
        fmt.Println("Development mode enabled - live reloading active")
        }
        if loggingEnabled {
            fmt.Println("Request logging enabled")
        }

        log.Fatal(server.ListenAndServe())

	}()

	<-stop
	fmt.Println("\nShutting down gracefully...")
}
