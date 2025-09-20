package view

import (
    "fmt"
    "html/template"
    "io/fs"
    "net/http"
    "log"
    "os"
    "path/filepath"
    "strings"
)

type PageData struct {
    Title           string
    Yield           template.HTML
    DevelopmentMode bool
}

type ViewRenderer struct {
    templates        *template.Template
    concatenatedCSS  string
    cssSourceMap     string
    validSubsections []string
    developmentMode  bool
}

func NewViewRenderer(developmentMode bool) *ViewRenderer {
    renderer := &ViewRenderer{developmentMode: developmentMode}
    renderer.discoverSubsections()
    renderer.loadTemplates()
    renderer.generateConcatenatedCSS()
    return renderer
}

func (viewRenderer *ViewRenderer) discoverSubsections() {
    entries, err := os.ReadDir("frontend")
    if err != nil {
        panic(fmt.Sprintf("Error reading frontend directory: %v", err))
    }

    for _, entry := range entries {
        if entry.IsDir() && entry.Name() != "base" {
            viewRenderer.validSubsections = append(viewRenderer.validSubsections, entry.Name())
        }
    }
}

func (viewRenderer *ViewRenderer) loadTemplates() {
    viewRenderer.templates = template.New("")

    err := filepath.WalkDir("frontend", func(path string, directoryEntry fs.DirEntry, err error) error {
        if err != nil {
            return err
        }
        if strings.HasSuffix(path, ".html.go") {
            content, readErr := os.ReadFile(path)
            if readErr != nil {
                return readErr
            }

            var templateName string
            if strings.Contains(path, "base/") {
                templateName = strings.TrimSuffix(filepath.Base(path), ".html.go")
            } else {
                templateName = filepath.Base(filepath.Dir(path))
            }

            _, parseErr := viewRenderer.templates.New(templateName).Parse(string(content))
            if parseErr != nil {
                return parseErr
            }
        }
        return nil
    })

    if err != nil {
        panic(fmt.Sprintf("Error loading templates: %v", err))
    }
}

func (viewRenderer *ViewRenderer) generateConcatenatedCSS() {
    var cssContentBuilder strings.Builder
    var sourceFiles []string
    var lineMappings []LineMapping
    
    baseCSSPath := "frontend/base/main.css"
    if baseContentBytes, err := os.ReadFile(baseCSSPath); err == nil {
        cssContentBuilder.Write(baseContentBytes)
        cssContentBuilder.WriteString("\n")
        
        if viewRenderer.developmentMode {
            sourceFiles = append(sourceFiles, baseCSSPath)
            baseLines := strings.Split(string(baseContentBytes), "\n")
            for originalLineNumber := range baseLines {
                lineMappings = append(lineMappings, LineMapping{
                    GeneratedLine: len(lineMappings),
                    SourceIndex:   0,
                    OriginalLine:  originalLineNumber,
                })
            }
        }
    }

    for _, subsection := range viewRenderer.validSubsections {
        subsectionDirectory := fmt.Sprintf("frontend/%s", subsection)
        
        directoryEntries, err := os.ReadDir(subsectionDirectory)
        if err != nil {
            continue
        }
        
        for _, entry := range directoryEntries {
            if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".css") {
                cssFilePath := filepath.Join(subsectionDirectory, entry.Name())
                
                if cssFileContentBytes, readError := os.ReadFile(cssFilePath); readError == nil {
                    cssContentBuilder.Write(cssFileContentBytes)
                    cssContentBuilder.WriteString("\n")

                    if viewRenderer.developmentMode {
                        sourceIndex := len(sourceFiles)
                        sourceFiles = append(sourceFiles, cssFilePath)
                        
                        cssFileLines := strings.Split(string(cssFileContentBytes), "\n")
                        for originalLineNumber := range cssFileLines {
                            lineMappings = append(lineMappings, LineMapping{
                                GeneratedLine: len(lineMappings),
                                SourceIndex:   sourceIndex,
                                OriginalLine:  originalLineNumber,
                            })
                        }
                    }
                }
            }
        }
    }

    viewRenderer.concatenatedCSS = cssContentBuilder.String()
    
    if viewRenderer.developmentMode {
        viewRenderer.generateSourceMapFromMappings(sourceFiles, lineMappings)
    }
}

type LineMapping struct {
    GeneratedLine int
    SourceIndex   int
    OriginalLine  int
}

func (viewRenderer *ViewRenderer) generateSourceMapFromMappings(sourceFiles []string, lineMappings []LineMapping) {
    var sourceMapBuilder strings.Builder
    var mappingsBuilder strings.Builder

    sourceMapBuilder.WriteString("{\n")
    sourceMapBuilder.WriteString("  \"version\": 3,\n")
    sourceMapBuilder.WriteString("  \"file\": \"style.css\",\n")
    sourceMapBuilder.WriteString("  \"sources\": [")

    for fileIndex, sourceFile := range sourceFiles {
        if fileIndex > 0 {
            sourceMapBuilder.WriteString(", ")
        }
        sourceMapBuilder.WriteString(fmt.Sprintf("\"%s\"", sourceFile))
    }

    sourceMapBuilder.WriteString("],\n")
    sourceMapBuilder.WriteString("  \"names\": [],\n")

    previousSourceIndex := 0
    previousOriginalLine := 0
    
    for lineIndex, mapping := range lineMappings {
        if lineIndex > 0 {
            mappingsBuilder.WriteString(";")
        }
        
        sourceIndexDelta := mapping.SourceIndex - previousSourceIndex
        originalLineDelta := mapping.OriginalLine - previousOriginalLine
        
        mappingsBuilder.WriteString("A")
        mappingsBuilder.WriteString(encodeVariableLengthQuantity(sourceIndexDelta))
        mappingsBuilder.WriteString(encodeVariableLengthQuantity(originalLineDelta))
        mappingsBuilder.WriteString("A")
        
        previousSourceIndex = mapping.SourceIndex
        previousOriginalLine = mapping.OriginalLine
    }

    sourceMapBuilder.WriteString(fmt.Sprintf("  \"mappings\": \"%s\",\n", mappingsBuilder.String()))
    sourceMapBuilder.WriteString("  \"sourcesContent\": [")
    
    for fileIndex, sourceFile := range sourceFiles {
        if fileIndex > 0 {
            sourceMapBuilder.WriteString(", ")
        }
        if sourceContentBytes, err := os.ReadFile(sourceFile); err == nil {
            escapedContent := strings.ReplaceAll(string(sourceContentBytes), "\"", "\\\"")
            escapedContent = strings.ReplaceAll(escapedContent, "\n", "\\n")
            sourceMapBuilder.WriteString(fmt.Sprintf("\"%s\"", escapedContent))
        } else {
            sourceMapBuilder.WriteString("\"\"")
        }
    }
    
    sourceMapBuilder.WriteString("]\n")
    sourceMapBuilder.WriteString("}")
    
    viewRenderer.cssSourceMap = sourceMapBuilder.String()
    viewRenderer.concatenatedCSS += "\n/*# sourceMappingURL=style.css.map */"
}

func encodeVariableLengthQuantity(value int) string {
    const base64Characters = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"
    
    if value == 0 {
        return "A"
    }
    
    variableLengthQuantity := value << 1
    if value < 0 {
        variableLengthQuantity = (-value << 1) | 1
    }
    
    var resultBuilder strings.Builder
    for {
        digit := variableLengthQuantity & 31
        variableLengthQuantity >>= 5
        if variableLengthQuantity > 0 {
            digit |= 32
        }
        resultBuilder.WriteByte(base64Characters[digit])
        if variableLengthQuantity == 0 {
            break
        }
    }
    
    return resultBuilder.String()
}

func (viewRenderer *ViewRenderer) RenderPageWithTemplate(responseWriter http.ResponseWriter, templateName string, title string) {
    subTemplate := viewRenderer.templates.Lookup(templateName)
    if subTemplate == nil {
        http.Error(responseWriter, "Template not found", http.StatusNotFound)
        return
    }

    var contentBuffer strings.Builder
    if err := subTemplate.Execute(&contentBuffer, nil); err != nil {
        http.Error(responseWriter, "Error executing template", http.StatusInternalServerError)
        return
    }

    pageData := PageData{
        Title:           title,
        Yield:           template.HTML(contentBuffer.String()),
        DevelopmentMode: viewRenderer.developmentMode,
    }

    mainTemplate := viewRenderer.templates.Lookup("main")
    if mainTemplate == nil {
        http.Error(responseWriter, "Main template not found", http.StatusNotFound)
        return
    }

    responseWriter.Header().Set("Content-Type", "text/html; charset=utf-8")
    if err := mainTemplate.Execute(responseWriter, pageData); err != nil {
        log.Printf("Error rendering main template: %v", err)
        return
    }
}

func (viewRenderer *ViewRenderer) ServeCSS(responseWriter http.ResponseWriter, request *http.Request) {
    responseWriter.Header().Set("Content-Type", "text/css; charset=utf-8")
    responseWriter.Write([]byte(viewRenderer.concatenatedCSS))
}

func (viewRenderer *ViewRenderer) ServeSourceMap(responseWriter http.ResponseWriter, request *http.Request) {
    if !viewRenderer.developmentMode {
        http.NotFound(responseWriter, request)
        return
    }
    responseWriter.Header().Set("Content-Type", "application/json; charset=utf-8")
    responseWriter.Write([]byte(viewRenderer.cssSourceMap))
}

func (viewRenderer *ViewRenderer) GetValidSubsections() []string {
    return viewRenderer.validSubsections
}

func (viewRenderer *ViewRenderer) ReloadTemplates() {
    viewRenderer.loadTemplates()
}

func (viewRenderer *ViewRenderer) ReloadConcatenatedCSS() {
    viewRenderer.generateConcatenatedCSS()
}
