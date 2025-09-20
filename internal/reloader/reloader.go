package reloader

import (
    "fmt"
    "log"
    "net/http"
    "os"
    "path/filepath"
    "strings"
    "sync"
    "time"
)

type ViewRendererReloader interface {
    ReloadTemplates()
    ReloadConcatenatedCSS()
}

type FileChangeNotifier struct {
    clients       map[chan string]bool
    mu            sync.Mutex
    frontendDir   string
    stopPolling   chan bool
    fileModTimes  map[string]time.Time
    reloadPending chan bool
}

func NewFileChangeNotifier(frontendDirectory string) *FileChangeNotifier {
    return &FileChangeNotifier{
        clients:       make(map[chan string]bool),
        frontendDir:   frontendDirectory,
        stopPolling:   make(chan bool),
        fileModTimes:  make(map[string]time.Time),
        reloadPending: make(chan bool, 1), // Buffered channel to prevent blocking
    }
}

func (notifier *FileChangeNotifier) StartWatching(viewRenderer ViewRendererReloader) {
    // Initial scan to populate modification times
    notifier.scanFiles()

    // Start polling goroutine
    go func() {
        ticker := time.NewTicker(500 * time.Millisecond)
        defer ticker.Stop()

        for {
            select {
            case <-ticker.C:
                if notifier.scanAndDetectChanges(viewRenderer) {
                    // Non-blocking send to trigger broadcast
                    select {
                    case notifier.reloadPending <- true:
                    default:
                    }
                }
            case <-notifier.stopPolling:
                return
            }
        }
    }()

    // Start broadcast goroutine
    go func() {
        for {
            select {
            case <-notifier.reloadPending:
                notifier.broadcastReload()
            case <-notifier.stopPolling:
                return
            }
        }
    }()
}

func (notifier *FileChangeNotifier) scanFiles() {
    notifier.mu.Lock()
    defer notifier.mu.Unlock()
    filepath.Walk(notifier.frontendDir, func(path string, info os.FileInfo, err error) error {
        if err == nil && !info.IsDir() {
            notifier.fileModTimes[path] = info.ModTime()
        }
        return nil
    })
}

func (notifier *FileChangeNotifier) scanAndDetectChanges(viewRenderer ViewRendererReloader) bool {
    notifier.mu.Lock()
    defer notifier.mu.Unlock()

    changed := false
    templatesChanged := false
    cssChanged := false

    filepath.Walk(notifier.frontendDir, func(path string, info os.FileInfo, err error) error {
        if err != nil {
            return nil
        }
        if info.IsDir() {
            return nil
        }

        lastModTime, exists := notifier.fileModTimes[path]
        currentModTime := info.ModTime()

        if !exists || currentModTime.After(lastModTime) {
            log.Printf("Detected change in: %s", path)
            notifier.fileModTimes[path] = currentModTime
            changed = true
            if strings.HasSuffix(path, ".html.go") {
                templatesChanged = true
            } else if strings.HasSuffix(path, ".css") {
                cssChanged = true
            }
        }
        return nil
    })

    if templatesChanged {
        viewRenderer.ReloadTemplates()
    }
    if cssChanged {
        viewRenderer.ReloadConcatenatedCSS()
    }

    return changed
}

func (notifier *FileChangeNotifier) broadcastReload() {
    notifier.mu.Lock()
    defer notifier.mu.Unlock()
    log.Println("Broadcasting reload to clients")
    for client := range notifier.clients {
        client <- "reload"
    }
}

func (notifier *FileChangeNotifier) ServeServerSentEvents(responseWriter http.ResponseWriter, request *http.Request) {
    responseWriter.Header().Set("Content-Type", "text/event-stream")
    responseWriter.Header().Set("Cache-Control", "no-cache")
    responseWriter.Header().Set("Connection", "keep-alive")

    flusher, ok := responseWriter.(http.Flusher)
    if !ok {
        http.Error(responseWriter, "Streaming unsupported", http.StatusInternalServerError)
        return
    }

    messageChan := make(chan string)

    notifier.mu.Lock()
    notifier.clients[messageChan] = true
    notifier.mu.Unlock()

    defer func() {
        notifier.mu.Lock()
        delete(notifier.clients, messageChan)
        notifier.mu.Unlock()
    }()

    ctx := request.Context()
    for {
        select {
        case message := <-messageChan:
            fmt.Fprintf(responseWriter, "data: %s\n\n", message)
            flusher.Flush()
        case <-ctx.Done():
            return
        }
    }
}

func (notifier *FileChangeNotifier) Stop() {
    close(notifier.stopPolling)
}
