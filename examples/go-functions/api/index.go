package api

import (
	"log"
	"net/http"

	"github.com/KaysenLai/deploy-demo/examples/go-functions/internal/shared"
)

var indexInstanceID string

func init() {
	indexInstanceID = shared.NewInstanceID()
	log.Printf("demo=%s entry=api/index.go instance_id=%s", shared.Demo, indexInstanceID)
}

func Index(w http.ResponseWriter, r *http.Request) {
	shared.Serve(w, r, "api/index.go", indexInstanceID, "/api", true)
}
