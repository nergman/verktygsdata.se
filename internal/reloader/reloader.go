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

type FileChangeNotifier struct {
    clients              map[chan string]bool
    clientsMutex        sync.RWMutex
    frontendDirectory   string
    isActive            bool
    fileModificationTimes map[string]time.Time
    modificationTimesMutex sync.RWMutex
}

type ViewRendererReloader interface {
    ReloadTemplates()
    ReloadConcatenatedCSS()
}

func NewFileChangeNotifier(frontendDirectory string) *FileChangeNotifier {
    return &FileChangeNotifier{
        clients:              make(map[chan string]bool),
        frontendDirectory:   frontendDirectory,
        isActive:            false,
        fileModificationTimes: make(map[string]time.Time),
    }
}

func (notifier *FileChangeNotifier) StartWatching(viewRenderer ViewRendererReloader) {
    if notifier.isActive {
        return
    }
    
    notifier.isActive = true
    notifier.scanInitialModificationTimes()
    
    go notifier.watchForFileChanges(viewRenderer)
}

func (notifier *FileChangeNotifier) scanInitialModificationTimes() {
    err := filepath.WalkDir(notifier.frontendDirectory, func(filePath string, directoryEntry os.DirEntry, err error) error {
        if err != nil {
            return err
        }
        
        if !directoryEntry.IsDir() && notifier.shouldWatchFile(filePath) {
            if fileInfo, statErr := directoryEntry.Info(); statErr == nil {
                notifier.modificationTimesMutex.Lock()
                notifier.fileModificationTimes[filePath] = fileInfo.ModTime()
                notifier.modificationTimesMutex.Unlock()
            }
        }
        return nil
    })
    
    if err != nil {
        log.Printf("Error scanning initial modification times: %v", err)
    }
}

func (notifier *FileChangeNotifier) shouldWatchFile(filePath string) bool {
    return strings.HasSuffix(filePath, ".html.go") || strings.HasSuffix(filePath, ".css")
}

func (notifier *FileChangeNotifier) watchForFileChanges(viewRenderer ViewRendererReloader) {
    ticker := time.NewTicker(500 * time.Millisecond)
    defer ticker.Stop()
    
    for range ticker.C {
        if !notifier.isActive {
            break
        }
        
        notifier.checkForModifiedFiles(viewRenderer)
    }
}

func (notifier *FileChangeNotifier) checkForModifiedFiles(viewRenderer ViewRendererReloader) {
    var changedFiles []string
    
    err := filepath.WalkDir(notifier.frontendDirectory, func(filePath string, directoryEntry os.DirEntry, err error) error {
        if err != nil {
            return err
        }
        
        if !directoryEntry.IsDir() && notifier.shouldWatchFile(filePath) {
            if fileInfo, statErr := directoryEntry.Info(); statErr == nil {
                currentModificationTime := fileInfo.ModTime()
                
                notifier.modificationTimesMutex.RLock()
                previousModificationTime, exists := notifier.fileModificationTimes[filePath]
                notifier.modificationTimesMutex.RUnlock()
                
                if !exists || currentModificationTime.After(previousModificationTime) {
                    changedFiles = append(changedFiles, filePath)
                    
                    notifier.modificationTimesMutex.Lock()
                    notifier.fileModificationTimes[filePath] = currentModificationTime
                    notifier.modificationTimesMutex.Unlock()
                }
            }
        }
        return nil
    })
    
    if err != nil {
        log.Printf("Error checking for file changes: %v", err)
        return
    }
    
    if len(changedFiles) > 0 {
        notifier.handleFileChanges(changedFiles, viewRenderer)
    }
}

func (notifier *FileChangeNotifier) handleFileChanges(changedFiles []string, viewRenderer ViewRendererReloader) {
    var hasTemplateChanges bool
    var hasCSSChanges bool
    
    for _, filePath := range changedFiles {
        log.Printf("Detected change in: %s", filePath)
        
        if strings.HasSuffix(filePath, ".html.go") {
            hasTemplateChanges = true
        } else if strings.HasSuffix(filePath, ".css") {
            hasCSSChanges = true
        }
    }
    
    if hasTemplateChanges {
        log.Printf("Reloading templates...")
        viewRenderer.ReloadTemplates()
    }
    
    if hasCSSChanges {
        log.Printf("Reloading concatenated CSS...")
        viewRenderer.ReloadConcatenatedCSS()
    }
    
    notifier.notifyBrowserClients("reload")
}

func (notifier *FileChangeNotifier) AddBrowserClient(clientChannel chan string) {
    notifier.clientsMutex.Lock()
    defer notifier.clientsMutex.Unlock()
    notifier.clients[clientChannel] = true
}

func (notifier *FileChangeNotifier) RemoveBrowserClient(clientChannel chan string) {
    notifier.clientsMutex.Lock()
    defer notifier.clientsMutex.Unlock()
    delete(notifier.clients, clientChannel)
    close(clientChannel)
}

func (notifier *FileChangeNotifier) notifyBrowserClients(message string) {
    notifier.clientsMutex.RLock()
    defer notifier.clientsMutex.RUnlock()
    
    for clientChannel := range notifier.clients {
        select {
        case clientChannel <- message:
        default:
        }
    }
}

func (notifier *FileChangeNotifier) ServeServerSentEvents(responseWriter http.ResponseWriter, request *http.Request) {
    responseWriter.Header().Set("Content-Type", "text/event-stream")
    responseWriter.Header().Set("Cache-Control", "no-cache")
    responseWriter.Header().Set("Connection", "keep-alive")
    responseWriter.Header().Set("Access-Control-Allow-Origin", "*")
    
    clientChannel := make(chan string, 10)
    notifier.AddBrowserClient(clientChannel)
    defer notifier.RemoveBrowserClient(clientChannel)
    
    flusher, canFlush := responseWriter.(http.Flusher)
    if !canFlush {
        http.Error(responseWriter, "Server-sent events not supported", http.StatusInternalServerError)
        return
    }
    
    fmt.Fprintf(responseWriter, "data: connected\n\n")
    flusher.Flush()
    
    for {
        select {
        case message := <-clientChannel:
            fmt.Fprintf(responseWriter, "data: %s\n\n", message)
            flusher.Flush()
        case <-request.Context().Done():
            return
        }
    }
}

func (notifier *FileChangeNotifier) Stop() {
    notifier.isActive = false
    
    notifier.clientsMutex.Lock()
    defer notifier.clientsMutex.Unlock()
    
    for clientChannel := range notifier.clients {
        close(clientChannel)
    }
    notifier.clients = make(map[chan string]bool)
}
