// Package api is Bica's REST API as openapi.json describes it: the types of
// what it takes and answers, the routes of its server, and a client.
// openapi.json is the contract, and api.gen.go is generated from it: change
// the contract, then run `make generate`.
package api

import _ "embed"

//go:generate go tool oapi-codegen -config oapi-codegen.yaml openapi.json

// Spec is openapi.json, which GET /api/openapi.json serves.
//
//go:embed openapi.json
var Spec []byte
