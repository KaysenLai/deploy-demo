// Package docs provides the minimal Swagger metadata used by the local sample.
//
// Upstream keeps this package out of git (.gitignore contains "docs") and
// expects it to be produced by `swag init`. Generating it requires the swag CLI
// and rewrites a large generated file, so this sample ships a hand-written
// minimal spec instead: /swagger/index.html renders and /swagger/doc.json
// returns valid (but path-less) Swagger 2.0 metadata.
package docs

import "github.com/swaggo/swag"

const docTemplate = `{
    "swagger": "2.0",
    "info": {
        "title": "{{.Title}}",
        "description": "{{.Description}}",
        "version": "{{.Version}}"
    },
    "host": "{{.Host}}",
    "basePath": "{{.BasePath}}",
    "paths": {}
}`

// SwaggerInfo holds the exported information used by cmd/service/main.go.
var SwaggerInfo = &swag.Spec{
	Version:          "1.0",
	Host:             "",
	BasePath:         "/",
	Title:            "Echo Demo App",
	Description:      "This is a demo version of Echo app (local SQLite sample).",
	InfoInstanceName: "swagger",
	SwaggerTemplate:  docTemplate,
	LeftDelim:        "{{",
	RightDelim:       "}}",
}

func init() {
	swag.Register(SwaggerInfo.InstanceName(), SwaggerInfo)
}
