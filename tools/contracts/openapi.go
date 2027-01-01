package main

import (
	"maps"
	"net/http"
	"slices"
	"strconv"
	"strings"

	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/version"
	"github.com/campusos/CampusOS/internal/transport/http/middleware"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

type object = map[string]any

func jsonContent(schema any) object { return object{"application/json": object{"schema": schema}} }

func content(s *registry.Schema) object {
	if s.Binary() {
		return object{"application/octet-stream": object{"schema": s}}
	}
	return jsonContent(s)
}

func openapi(ops []registry.Operation) object {
	schemes := object{"personal": object{"type": "http", "scheme": "bearer", "description": "Use only the credential kind declared by x-credential. Never attach cookies."}, "machine": object{"type": "http", "scheme": "bearer"}}
	for _, kind := range []identity.Kind{identity.User, identity.Admin} {
		schemes[string(kind)] = object{"type": "apiKey", "in": "cookie", "name": middleware.CookieName(kind)}
	}
	paths := map[string]object{}
	for _, op := range ops {
		success := object{"description": http.StatusText(op.Status), "headers": object{"X-Request-ID": object{"schema": object{"type": "string", "format": "uuid"}}}}
		if op.Output != nil {
			success["content"] = content(op.Output)
		}
		responses := object{strconv.Itoa(op.Status): success}
		for _, status := range op.Errors {
			responses[strconv.Itoa(status)] = object{
				"description": http.StatusText(status),
				"content":     jsonContent(object{"$ref": "#/components/schemas/Problem"}),
			}
		}
		if _, ok := responses["429"]; ok {
			responses["429"].(object)["headers"] = object{"Retry-After": object{"schema": object{"type": "integer", "minimum": 1}}}
		}
		operation := object{
			"operationId": op.ID, "summary": op.Summary, "tags": []string{op.Owner},
			"x-owner": op.Owner, "x-audience": op.Audience, "x-permission": op.Permission, "x-retry": op.Retry, "x-max-bytes": op.MaxBytes,
			"responses": responses, "security": []object{},
		}
		if op.Audience == registry.Personal {
			operation["x-credential"] = "access-token"
			if identity.IsDeviceAction(op.Permission) {
				operation["x-credential"] = "device-key"
			}
		}
		if op.Audience != registry.Guest {
			operation["security"] = []object{{string(op.Audience): []string{}}}
		}
		if op.Input != nil {
			operation["requestBody"] = object{"required": true, "content": content(op.Input)}
		}
		if len(op.Params) > 0 || op.Query != nil {
			parameters := []object{}
			for _, param := range op.Params {
				parameters = append(parameters, object{"name": param, "in": "path", "required": true, "schema": object{"type": "string", "format": "uuid"}})
			}
			if op.Query != nil {
				operation["x-query-max-bytes"] = registry.MaxQueryBytes
				for _, key := range slices.Sorted(maps.Keys(op.Query.Properties)) {
					parameters = append(parameters, object{"name": key, "in": "query", "required": slices.Contains(op.Query.Required, key), "schema": op.Query.Properties[key]})
				}
			}
			operation["parameters"] = parameters
		}
		if paths[op.Path] == nil {
			paths[op.Path] = object{}
		}
		paths[op.Path][strings.ToLower(op.Method)] = operation
	}
	return object{
		"openapi": "3.1.0", "info": object{"title": "CampusOS HTTP", "version": version.OpenAPI},
		"paths": paths,
		"components": object{
			"securitySchemes": schemes,
			"schemas": object{"Problem": object{
				"type": "object", "additionalProperties": false,
				"required":   []string{"code", "requestId"},
				"properties": object{"code": object{"type": "string"}, "requestId": object{"type": "string", "format": "uuid"}},
				"examples":   []registry.Problem{{Code: registry.NotFound.Code, RequestID: "c0e85da7-7b7c-48f8-9d35-48aea23ded40"}},
			}},
		},
	}
}
