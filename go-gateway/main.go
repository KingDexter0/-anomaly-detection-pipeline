package main

import (
    "bytes"
    "encoding/json"
    "io"
    "log"
    "net/http"
    "os"
    "time"
)

const defaultPythonURL = "http://python-engine:5000/analyze"

var pythonEngineURL string

func init() {
    pythonEngineURL = os.Getenv("PYTHON_ENGINE_URL")
    if pythonEngineURL == "" {
        pythonEngineURL = defaultPythonURL
    }
}

type telemetryPayload struct {
    MetricName string   `json:"metric_name"`
    Value      *float64 `json:"value"`
    Timestamp  string   `json:"timestamp"`
}

type responsePayload struct {
    Status string `json:"status"`
}

type errorPayload struct {
    Error string `json:"error"`
}

func main() {
    http.HandleFunc("/ingest", ingestHandler)
    http.HandleFunc("/health", healthHandler)

    log.Printf("{\"level\":\"info\",\"msg\":\"starting go ingestion gateway\",\"port\":8080,\"python_engine_url\":\"%s\"}", pythonEngineURL)
    if err := http.ListenAndServe(":8080", nil); err != nil {
        log.Fatalf("{\"level\":\"fatal\",\"msg\":\"server failed\",\"error\":\"%v\"}", err)
    }
}

func ingestHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        respondJSON(w, http.StatusMethodNotAllowed, errorPayload{Error: "method_not_allowed"})
        return
    }

    body, err := io.ReadAll(r.Body)
    if err != nil {
        log.Printf("{\"level\":\"error\",\"msg\":\"read body failed\",\"error\":\"%v\"}", err)
        respondJSON(w, http.StatusBadRequest, errorPayload{Error: "invalid_request_body"})
        return
    }

    var payload telemetryPayload
    if err := json.Unmarshal(body, &payload); err != nil {
        log.Printf("{\"level\":\"error\",\"msg\":\"json unmarshal failed\",\"error\":\"%v\"}", err)
        respondJSON(w, http.StatusBadRequest, errorPayload{Error: "invalid_json"})
        return
    }

    if payload.MetricName == "" || payload.Timestamp == "" {
        respondJSON(w, http.StatusBadRequest, errorPayload{Error: "missing_required_fields"})
        return
    }

    if _, err := time.Parse(time.RFC3339, payload.Timestamp); err != nil {
        respondJSON(w, http.StatusBadRequest, errorPayload{Error: "invalid_timestamp"})
        return
    }

    go forwardPayload(body)

    respondJSON(w, http.StatusAccepted, responsePayload{Status: "telemetry_accepted_and_queued"})
}

func forwardPayload(body []byte) {
    req, err := http.NewRequest(http.MethodPost, pythonEngineURL, bytes.NewReader(body))
    if err != nil {
        log.Printf("{\"level\":\"error\",\"msg\":\"build forward request failed\",\"error\":\"%v\"}", err)
        return
    }
    req.Header.Set("Content-Type", "application/json")

    client := &http.Client{Timeout: 10 * time.Second}
    resp, err := client.Do(req)
    if err != nil {
        log.Printf("{\"level\":\"error\",\"msg\":\"forward to python engine failed\",\"error\":\"%v\"}", err)
        return
    }
    defer resp.Body.Close()
    if resp.StatusCode != http.StatusOK {
        data, _ := io.ReadAll(resp.Body)
        log.Printf("{\"level\":\"warn\",\"msg\":\"python engine returned non-200\",\"status\":%d,\"body\":%q}", resp.StatusCode, string(data))
        return
    }
    log.Printf("{\"level\":\"info\",\"msg\":\"payload forwarded to python engine\"}")
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodGet {
        respondJSON(w, http.StatusMethodNotAllowed, errorPayload{Error: "method_not_allowed"})
        return
    }
    respondJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func respondJSON(w http.ResponseWriter, status int, payload interface{}) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    _ = json.NewEncoder(w).Encode(payload)
}
