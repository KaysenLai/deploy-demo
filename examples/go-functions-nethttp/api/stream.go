// api/stream.go → /api/stream
package handler

import (
	"fmt"
	"net/http"
	"time"
)

// 入口函数名不限，只要是导出的 func(http.ResponseWriter, *http.Request)
func Stream(w http.ResponseWriter, r *http.Request) {
	flusher := w.(http.Flusher)
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	for seq := 0; seq < 3; seq++ {
		fmt.Fprintf(w, "data: {\"seq\":%d}\n\n", seq)
		flusher.Flush()
		time.Sleep(200 * time.Millisecond)
	}
}
