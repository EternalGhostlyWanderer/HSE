// Package api — спецификация публичного API шлюза. Она встроена в бинарник gateway, поэтому
// Swagger UI на /docs работает без файлов рядом с сервисом.
package api

import _ "embed"

// OpenAPI — спецификация OpenAPI 3 в YAML.
//
//go:embed openapi.yaml
var OpenAPI []byte
