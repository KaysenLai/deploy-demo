package api

import (
	"log"
	"net/http"

	"github.com/KaysenLai/deploy-demo/examples/go-functions/internal/shared"
)

var helloInstanceID string

func init() {
	helloInstanceID = shared.NewInstanceID()
	log.Printf("demo=%s entry=api/hello.go instance_id=%s", shared.Demo, helloInstanceID)
}

func Handler(w http.ResponseWriter, r *http.Request) {
	shared.Serve(w, r, "api/hello.go", helloInstanceID, "/api/hello", false)
}
