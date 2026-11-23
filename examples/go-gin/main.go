package main

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"
)

const demo = "go-gin"

var (
	instanceID       = newInstanceID()
	sharedInstanceID = newInstanceID()
	requestCount     atomic.Uint64
	buildID          = readBuildID()
)

type requestInfo struct {
	Method  string              `json:"method"`
	Path    string              `json:"path"`
	RawPath string              `json:"raw_path"`
	Query   string              `json:"query"`
	URI     string              `json:"uri"`
	Headers map[string][]string `json:"headers"`
}

type response struct {
	Demo             string      `json:"demo"`
	BuildID          string      `json:"build_id"`
	Entry            string      `json:"entry"`
	InstanceID       string      `json:"instance_id"`
	SharedInstanceID string      `json:"shared_instance_id"`
	Count            uint64      `json:"count"`
	Received         any         `json:"received"`
	Request          requestInfo `json:"request"`
	MVPRevision      string      `json:"mvp_revision"`
	Status           string      `json:"status,omitempty"`
	Error            string      `json:"error,omitempty"`
	Event            int         `json:"event,omitempty"`
}

func newInstanceID() string {
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		panic("cannot generate instance identity")
	}
	return hex.EncodeToString(id[:])
}

func readBuildID() string {
	if exe, err := os.Executable(); err == nil {
		data, err := os.ReadFile(filepath.Join(filepath.Dir(exe), "build_id.txt"))
		if err == nil {
			if id := strings.TrimSpace(string(data)); id != "" {
				return id
			}
		}
	}
	return "local-dev"
}

func newResponse(r *http.Request) response {
	headers := make(map[string][]string)
	for _, name := range []string{"X-MVP-Test", "Content-Type", "Accept"} {
		if values := r.Header.Values(name); len(values) > 0 {
			headers[name] = append([]string(nil), values...)
		}
	}
	return response{
		Demo: demo, BuildID: buildID, Entry: "framework",
		InstanceID: instanceID, SharedInstanceID: sharedInstanceID,
		Count: requestCount.Add(1), MVPRevision: os.Getenv("MVP_REVISION"),
		Request: requestInfo{
			Method: r.Method, Path: r.URL.Path, RawPath: r.URL.EscapedPath(),
			Query: r.URL.RawQuery, URI: r.RequestURI, Headers: headers,
		},
	}
}

func writeJSON(w http.ResponseWriter, r *http.Request, status int, result response) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if r.Method != http.MethodHead {
		_ = json.NewEncoder(w).Encode(result)
	}
}

func readJSON(w http.ResponseWriter, r *http.Request) (any, int, string) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()
	body, err := io.ReadAll(r.Body)
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return nil, http.StatusRequestEntityTooLarge, "body exceeds 1 MiB"
		}
		return nil, http.StatusBadRequest, "cannot read JSON body"
	}
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || (mediaType != "application/json" && !(strings.HasPrefix(mediaType, "application/") && strings.HasSuffix(mediaType, "+json"))) {
		return nil, http.StatusBadRequest, "Content-Type must be JSON"
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	var received any
	if err := decoder.Decode(&received); err != nil {
		return nil, http.StatusBadRequest, "invalid JSON body"
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return nil, http.StatusBadRequest, "body must contain exactly one JSON value"
	}
	return received, http.StatusOK, ""
}

func stream(w http.ResponseWriter, r *http.Request, result response) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		result.Error = "streaming is unavailable"
		writeJSON(w, r, http.StatusNotImplemented, result)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("X-Accel-Buffering", "no")
	for event := 1; event <= 3; event++ {
		if r.Context().Err() != nil {
			return
		}
		result.Event = event
		data, err := json.Marshal(result)
		if err != nil {
			return
		}
		if _, err := fmt.Fprintf(w, "id: %d\nevent: message\ndata: %s\n\n", event, data); err != nil {
			return
		}
		flusher.Flush()
		if event < 3 {
			timer := time.NewTimer(200 * time.Millisecond)
			select {
			case <-r.Context().Done():
				timer.Stop()
				return
			case <-timer.C:
			}
		}
	}
}

func serveHTTP(w http.ResponseWriter, r *http.Request) {
	result := newResponse(r)
	var method string
	switch r.URL.Path {
	case "/healthz", "/hello", "/stream":
		method = http.MethodGet
	case "/echo":
		method = http.MethodPost
	default:
		result.Error = "not found"
		writeJSON(w, r, http.StatusNotFound, result)
		return
	}
	if r.Method != method {
		w.Header().Set("Allow", method)
		result.Error = "method not allowed"
		writeJSON(w, r, http.StatusMethodNotAllowed, result)
		return
	}
	switch r.URL.Path {
	case "/healthz":
		result.Status = "ok"
	case "/echo":
		received, status, message := readJSON(w, r)
		result.Received, result.Error = received, message
		writeJSON(w, r, status, result)
		return
	case "/stream":
		stream(w, r, result)
		return
	}
	writeJSON(w, r, http.StatusOK, result)
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.RedirectTrailingSlash = false
	router.RedirectFixedPath = false
	router.Use(gin.RecoveryWithWriter(io.Discard))
	for _, path := range []string{"/healthz", "/hello", "/echo", "/stream"} {
		router.Any(path, gin.WrapF(serveHTTP))
	}
	router.NoRoute(gin.WrapF(serveHTTP))
	server := &http.Server{
		Addr: net.JoinHostPort("0.0.0.0", port), Handler: router,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("starting %s listening on %s instance_id=%s", demo, server.Addr, instanceID)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server exited: %v", err)
	}
}
