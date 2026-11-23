package users

import (
	"log"
	"net/http"

	"github.com/KaysenLai/deploy-demo/examples/go-functions/internal/shared"
)

var echoInstanceID string

func init() {
	echoInstanceID = shared.NewInstanceID()
	log.Printf("demo=%s entry=api/users/echo.go instance_id=%s", shared.Demo, echoInstanceID)
}

func Echo(w http.ResponseWriter, r *http.Request) {
	shared.Serve(w, r, "api/users/echo.go", echoInstanceID, "/api/users/echo", false)
}
