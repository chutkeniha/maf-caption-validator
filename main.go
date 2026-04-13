package main

import (
    "encoding/json"
    "flag"
    "fmt"
    "io"
    "net/http"
    "os"
    "path/filepath"
    "strconv"
    "strings"
)

type Caption struct {
    Start float64
    End   float64
    Text  string
}

type ValidationError struct {
    Type        string `json:"type"`
    Description string `json:"description"`
}

func parseTimestamp(ts string) (float64, error) {
    ts = strings.Replace(ts, ",", ".", 1)
    parts := strings.Split(ts, ":")
    if len(parts) != 3 {
        return 0, fmt.Errorf("invalid timestamp: %s", ts)
    }

    hours, err1 := strconv.ParseFloat(parts[0], 64)
    minutes, err2 := strconv.ParseFloat(parts[1], 64)
    seconds, err3 := strconv.ParseFloat(parts[2], 64)
    if err1 != nil || err2 != nil || err3 != nil {
        return 0, fmt.Errorf("invalid timestamp: %s", ts)
    }

    return hours*3600 + minutes*60 + seconds, nil
}

func parseSRT(text string) ([]Caption, error) {
    blocks := strings.Split(text, "\n\n")
    var captions []Caption

    for _, block := range blocks {
        block = strings.TrimSpace(block)
        if block == "" {
            continue
        }

        lines := strings.Split(block, "\n")
        if len(lines) < 2 {
            continue
        }

        timeLine := strings.TrimSpace(lines[1])
        parts := strings.Split(timeLine, " --> ")
        if len(parts) != 2 {
            continue
        }

        start, err1 := parseTimestamp(strings.TrimSpace(parts[0]))
        end, err2 := parseTimestamp(strings.TrimSpace(parts[1]))
        if err1 != nil || err2 != nil {
            continue
        }

        captionText := strings.Join(lines[2:], " ")
        captions = append(captions, Caption{
            Start: start,
            End:   end,
            Text:  captionText,
        })
    }

    return captions, nil
}

func parseVTT(text string) ([]Caption, error) {
    lines := strings.Split(text, "\n")
    if len(lines) > 0 && strings.HasPrefix(strings.TrimSpace(lines[0]), "WEBVTT") {
        lines = lines[1:]
    }

    text = strings.Join(lines, "\n")
    blocks := strings.Split(text, "\n\n")

    var captions []Caption

    for _, block := range blocks {
        block = strings.TrimSpace(block)
        if block == "" {
            continue
        }

        lines := strings.Split(block, "\n")
        if len(lines) < 2 {
            continue
        }

    
        timeLine := strings.TrimSpace(lines[0])
        parts := strings.Split(timeLine, " --> ")
        if len(parts) != 2 {
            continue
        }

        start, err1 := parseTimestamp(strings.TrimSpace(parts[0]))
        end, err2 := parseTimestamp(strings.TrimSpace(parts[1]))
        if err1 != nil || err2 != nil {
            continue
        }

        captionText := strings.Join(lines[1:], " ")
        captions = append(captions, Caption{
            Start: start,
            End:   end,
            Text:  captionText,
        })
    }

    return captions, nil
}

func computeCoverage(captions []Caption, tStart, tEnd float64) float64 {
    if tEnd <= tStart {
        return 0
    }

    windowStart := tStart
    windowEnd := tEnd

    var covered float64

    for _, c := range captions {
        start := maxFloat(c.Start, windowStart)
        end := minFloat(c.End, windowEnd)
        if end > start {
            covered += end - start
        }
    }

    total := windowEnd - windowStart
    return (covered / total) * 100.0
}

func maxFloat(a, b float64) float64 {
    if a > b {
        return a
    }
    return b
}

func minFloat(a, b float64) float64 {
    if a < b {
        return a
    }
    return b
}

func callLanguageEndpoint(endpoint string, captions []Caption) (string, error) {
    var sb strings.Builder
    for _, c := range captions {
        sb.WriteString(c.Text)
        sb.WriteString("\n")
    }

    resp, err := http.Post(endpoint, "text/plain", strings.NewReader(sb.String()))
    if err != nil {
        return "", err
    }
    defer resp.Body.Close()

    body, err := io.ReadAll(resp.Body)
    if err != nil {
        return "", err
    }

    var result struct {
        Lang string `json:"lang"`
    }
    if err := json.Unmarshal(body, &result); err != nil {
        return "", err
    }

    return result.Lang, nil
}

func main() {
    tStart := flag.Float64("t_start", 0, "Start time in seconds")
    tEnd := flag.Float64("t_end", 0, "End time in seconds")
    minCoverage := flag.Float64("coverage", 0.0, "Required coverage percentage (0-100)")
    endpoint := flag.String("endpoint", "", "Language detection endpoint URL")

    flag.Parse()

    args := flag.Args()
    if len(args) < 1 {
        fmt.Fprintln(os.Stderr, "No caption file provided")
        os.Exit(1)
    }
    filePath := args[0]

    ext := strings.ToLower(filepath.Ext(filePath))
    if ext != ".srt" && ext != ".vtt" {
        fmt.Fprintln(os.Stderr, "Invalid file type (only .srt or .vtt allowed)")
        os.Exit(1)
    }

    data, err := os.ReadFile(filePath)
    if err != nil {
        fmt.Fprintln(os.Stderr, "Could not read file:", err)
        os.Exit(1)
    }

    text := string(data)

    var captions []Caption
    if ext == ".srt" {
        captions, err = parseSRT(text)
    } else {
        captions, err = parseVTT(text)
    }
    if err != nil {
        fmt.Fprintln(os.Stderr, "Error parsing captions:", err)
        os.Exit(1)
    }

    var failures []ValidationError

    if *tStart > 0 || *tEnd > 0 {
        cov := computeCoverage(captions, *tStart, *tEnd)
        if cov < *minCoverage {
            failures = append(failures, ValidationError{
                Type:        "caption_coverage",
                Description: fmt.Sprintf("Coverage %.2f%% is below required %.2f%%", cov, *minCoverage),
            })
        }
    }

    if *endpoint != "" {
        lang, err := callLanguageEndpoint(*endpoint, captions)
        if err != nil {
            failures = append(failures, ValidationError{
                Type:        "language_endpoint_error",
                Description: fmt.Sprintf("Error calling endpoint: %v", err),
            })
        } else if lang != "en-US" {
            failures = append(failures, ValidationError{
                Type:        "incorrect_language",
                Description: fmt.Sprintf("Detected language %q, expected \"en-US\"", lang),
            })
        }
    }
    if len(failures) > 0 {
        for _, f := range failures {
            b, _ := json.Marshal(f)
            fmt.Println(string(b))
        }
        os.Exit(0)
    }

    os.Exit(0)
}