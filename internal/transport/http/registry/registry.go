// Package registry binds each handler, audience and wire type in a single
// declaration. Only successfully mounted routes can be exported.
package registry

import (
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"regexp"
	"slices"
	"strings"

	"github.com/campusos/CampusOS/internal/platform/descriptor"
	"github.com/campusos/CampusOS/internal/platform/observability/trace"
	"github.com/campusos/CampusOS/internal/transport/http/middleware"
)

type Audience string

const (
	Guest   Audience = "guest"
	User    Audience = "user"
	Admin   Audience = "admin"
	Machine Audience = "machine"
)

type Operation struct {
	ID         string   `json:"operationId"`
	Owner      string   `json:"owner"`
	Summary    string   `json:"summary"`
	Method     string   `json:"method"`
	Path       string   `json:"path"`
	Audience   Audience `json:"audience"`
	Permission string   `json:"permission"`
	Retry      string   `json:"retry"`
	Status     int      `json:"status"`
	MaxBytes   int64    `json:"maxBytes"`
	Errors     []int    `json:"errors"`
	Params     []string `json:"params,omitempty"`
	Input      *Schema  `json:"input,omitempty"`
	Query      *Schema  `json:"query,omitempty"`
	Output     *Schema  `json:"output,omitempty"`
}

type Registry struct {
	secureCookies bool
	modules       descriptor.Catalog
	sessions      middleware.Sessions
	machines      middleware.Machines
	personal      PersonalDirectory
	mux           *http.ServeMux
	operations    []Operation
	meters        []*trace.Meter
	err           error
}

func New(modules descriptor.Catalog, sessions middleware.Sessions) *Registry {
	return &Registry{modules: modules, sessions: sessions, mux: http.NewServeMux()}
}

func (r *Registry) UseMachines(m middleware.Machines) {
	if len(r.operations) != 0 || r.machines != nil || m == nil {
		r.err = errors.New("machine directory must be configured once before routing")
		return
	}
	r.machines = m
}

// RequireSecureCookies is configured by the operator, never a forwarded header.
func (r *Registry) RequireSecureCookies() {
	if len(r.operations) != 0 {
		r.err = errors.New("cookie policy must be set before routing")
		return
	}
	r.secureCookies = true
}

type Handler[I, O any] func(*Call, I) (O, error)

func Handle[I, O any](r *Registry, op Operation, h Handler[I, O]) {
	if r.err != nil {
		return
	}
	if h == nil {
		r.err = fmt.Errorf("missing handler for %s", op.ID)
		return
	}
	if op.Input != nil || op.Output != nil || op.Params != nil || op.Query != nil {
		r.err = errors.New("wire declarations must be derived from the handler")
		return
	}
	if reflect.TypeFor[I]() == reflect.TypeFor[Upload]() {
		op.Input = &Schema{Type: "string", Format: "binary"}
	} else {
		op.Input, r.err = schema(reflect.TypeFor[I](), make(map[reflect.Type]bool))
	}
	if r.err != nil {
		return
	}
	if reflect.TypeFor[O]() == reflect.TypeFor[Attachment]() {
		op.Output = &Schema{Type: "string", Format: "binary"}
	} else {
		op.Output, r.err = schema(reflect.TypeFor[O](), make(map[reflect.Type]bool))
	}
	if r.err != nil {
		return
	}
	if op.Method == http.MethodGet && op.Input != nil {
		if op.Input.Type != "object" {
			r.err = errors.New("expected typed query object")
			return
		}
		for _, field := range op.Input.Properties {
			if field.Type != "string" {
				r.err = errors.New("query fields must be strings")
				return
			}
		}
		op.Query, op.Input = op.Input, nil
	}
	if err := r.validate(&op); err != nil {
		r.err = fmt.Errorf("%s: %w", op.ID, err)
		return
	}
	meter := trace.Route(op.ID)
	if err := mount(r.mux, op.Method+" "+op.Path, bind(op, r.sessions, r.machines, r.personal, h, r.secureCookies, meter)); err != nil {
		r.err = err
		return
	}
	r.operations = append(r.operations, op)
	r.meters = append(r.meters, meter)
}

var idPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*[.][a-z][a-zA-Z0-9]*$`)
var pathPattern = regexp.MustCompile(`^/api(/[a-z][a-z0-9-]*|/[{][a-z][a-zA-Z0-9]*[}])+$`)

func (r *Registry) validate(op *Operation) error {
	if _, ok := r.modules[op.Owner]; !ok || !strings.HasPrefix(op.ID, op.Owner+".") || !idPattern.MatchString(op.ID) {
		return errors.New("invalid operation ID or unregistered owner")
	}
	if !pathPattern.MatchString(op.Path) || !slices.Contains([]string{"GET", "POST", "PUT", "PATCH", "DELETE"}, op.Method) {
		return errors.New("invalid method or path")
	}
	for _, seg := range strings.Split(op.Path, "/") {
		if strings.HasPrefix(seg, "{") {
			op.Params = append(op.Params, seg[1:len(seg)-1])
		}
	}
	if (op.Audience != User && op.Audience != Admin && op.Audience != Guest && op.Audience != Machine && op.Audience != Personal) || op.Permission == "" || op.Summary == "" ||
		!slices.Contains([]string{"safe", "never", "idempotent", "key"}, op.Retry) {
		return errors.New("missing audience, permission, summary or retry policy")
	}
	if op.Retry == "key" && (op.Input == nil || op.Input.Properties["commandId"] == nil ||
		op.Input.Properties["commandId"].Format != "uuid" || !slices.Contains(op.Input.Required, "commandId")) {
		return errors.New("key retry requires a UUID commandId")
	}
	if (op.Audience == Machine) != strings.HasPrefix(op.Path, "/api/machines/") || op.Audience == Machine && (r.machines == nil || op.Input.Binary() || op.Output.Binary()) {
		return errors.New("machine operations require an isolated audience, directory and JSON contract")
	}
	if (op.Audience == Personal) != strings.HasPrefix(op.Path, "/api/personal/") || op.Audience == Personal && (r.personal == nil || !personalRoute(*op)) {
		return errors.New("personal routes require the versioned prefix, closed permission and separate resolver")
	}
	if op.Audience != Guest && op.Audience != Machine && op.Audience != Personal && r.sessions == nil {
		return errors.New("protected route has no session resolver")
	}
	if (op.Audience == Admin && !strings.HasPrefix(op.Path, "/api/admin/")) ||
		(op.Audience == User && strings.HasPrefix(op.Path, "/api/admin/")) {
		return errors.New("audience and prefix disagree")
	}
	if (op.Input.Binary() || op.Output.Binary()) && op.Audience == Guest {
		return errors.New("binary operations require a session")
	}
	if op.Input.Binary() && op.Method != "PUT" || op.Output.Binary() && (op.Method != "GET" || op.Status != http.StatusOK) {
		return errors.New("expected PUT upload or GET attachment")
	}
	if op.Input == nil && op.MaxBytes != 0 || op.Input != nil && (op.Input.Type != "object" && !op.Input.Binary() || op.Method == "GET" || op.MaxBytes <= 0 || op.MaxBytes > 8<<20) {
		return errors.New("invalid request shape or size limit")
	}
	if op.Status != 200 && op.Status != 201 && op.Status != 204 || (op.Output == nil) != (op.Status == 204) {
		return errors.New("response shape does not match status")
	}
	for _, other := range r.operations {
		if op.ID == other.ID {
			return fmt.Errorf("duplicate operation ID %s", op.ID)
		}
	}
	codes := append(slices.Clone(op.Errors), 400, 403, 500, 503)
	if op.Audience == Personal {
		codes = append(codes, 404, 409, 429)
	}
	if op.Audience != Guest {
		codes = append(codes, 401)
	}
	if op.Input != nil {
		codes = append(codes, 413, 415)
	}
	slices.Sort(codes)
	op.Errors = slices.Compact(codes)
	for _, code := range op.Errors {
		if code < 400 || http.StatusText(code) == "" {
			return errors.New("invalid error status")
		}
	}
	return nil
}

// ServeMux also detects ambiguous patterns with different wildcard names.
func mount(mux *http.ServeMux, pattern string, h http.Handler) (err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("conflicting route %s: %v", pattern, p)
		}
	}()
	mux.Handle(pattern, h)
	return nil
}

type Router struct {
	Modules descriptor.Catalog
	http.Handler
	Operations []Operation
}

func (r *Registry) Finish() (*Router, error) {
	if r.err != nil {
		return nil, r.err
	}
	if len(r.operations) == 0 {
		return nil, errors.New("empty route registry")
	}
	ops := slices.Clone(r.operations)
	slices.SortFunc(ops, func(a, b Operation) int { return strings.Compare(a.ID, b.ID) })
	r.err = errors.New("registry closed")
	return &Router{Handler: r.mux, Operations: ops, Modules: r.modules}, nil
}

// Metrics only returns operations that have handled at least one request.
func (r *Registry) Metrics() []trace.Summary {
	out := make([]trace.Summary, 0, len(r.meters))
	for _, meter := range r.meters {
		if sample := meter.Read(); sample.Samples > 0 {
			out = append(out, sample)
		}
	}
	return out
}
