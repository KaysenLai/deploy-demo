package shared

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"
)

const Demo = "go-functions"

var (
	sharedInstanceID = NewInstanceID()
	requestCount     atomic.Uint64
	buildID          = readBuildID()
)

type Request struct {
	Method  string              `json:"method"`
	Path    string              `json:"path"`
	RawPath string              `json:"raw_path"`
	Query   string              `json:"query"`
	URI     string              `json:"uri"`
	Headers map[string][]string `json:"headers"`
}

type Response struct {
	Demo             string  `json:"demo"`
	BuildID          string  `json:"build_id"`
	Entry            string  `json:"entry"`
	InstanceID       string  `json:"instance_id"`
	SharedInstanceID string  `json:"shared_instance_id"`
	Count            uint64  `json:"count"`
	Received         any     `json:"received"`
	Request          Request `json:"request"`
	MVPRevision      string  `json:"mvp_revision"`
	Status           string  `json:"status,omitempty"`
	Error            string  `json:"error,omitempty"`
	Event            int     `json:"event,omitempty"`
}

func NewInstanceID() string {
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

func NewResponse(r *http.Request, entry, instanceID string) Response {
	headers := make(map[string][]string)
	for _, name := range []string{"X-MVP-Test", "Content-Type", "Accept"} {
		if values := r.Header.Values(name); len(values) > 0 {
			headers[name] = append([]string(nil), values...)
		}
	}
	return Response{
		Demo: Demo, BuildID: buildID, Entry: entry,
		InstanceID: instanceID, SharedInstanceID: sharedInstanceID,
		Count: requestCount.Add(1), MVPRevision: os.Getenv("MVP_REVISION"),
		Request: Request{
			Method: r.Method, Path: r.URL.Path, RawPath: r.URL.EscapedPath(),
			Query: r.URL.RawQuery, URI: r.RequestURI, Headers: headers,
		},
	}
}

func WriteJSON(w http.ResponseWriter, r *http.Request, status int, response Response) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if r.Method != http.MethodHead {
		_ = json.NewEncoder(w).Encode(response)
	}
}

func ReadJSON(w http.ResponseWriter, r *http.Request) (any, int, string) {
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

func Stream(w http.ResponseWriter, r *http.Request, response Response) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		response.Error = "streaming is unavailable"
		WriteJSON(w, r, http.StatusNotImplemented, response)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("X-Accel-Buffering", "no")
	for event := 1; event <= 3; event++ {
		if r.Context().Err() != nil {
			return
		}
		response.Event = event
		data, err := json.Marshal(response)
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

func Serve(w http.ResponseWriter, r *http.Request, entry, instanceID, path string, allowStream bool) {
	response := NewResponse(r, entry, instanceID)
	if r.URL.Path != path {
		response.Error = "not found"
		WriteJSON(w, r, http.StatusNotFound, response)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		w.Header().Set("Allow", "GET, POST")
		response.Error = "method not allowed"
		WriteJSON(w, r, http.StatusMethodNotAllowed, response)
		return
	}
	if r.Method == http.MethodPost {
		received, status, message := ReadJSON(w, r)
		response.Received, response.Error = received, message
		WriteJSON(w, r, status, response)
		return
	}
	if allowStream && r.URL.Query().Get("stream") == "1" {
		Stream(w, r, response)
		return
	}
	WriteJSON(w, r, http.StatusOK, response)
}
