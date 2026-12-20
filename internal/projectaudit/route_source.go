package projectaudit

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
	"strings"
)

// ParseServerRoutes reads executable Go declarations, never comments or example
// strings. Unsupported dynamic paths/metadata fail instead of losing a route
// or silently weakening its generated authorization contract.
func ParseServerRoutes(path string) ([]RouteContract, error) {
	positions := token.NewFileSet()
	source, err := parser.ParseFile(positions, path, nil, 0)
	if err != nil {
		return nil, fmt.Errorf("parse route source: %w", err)
	}
	var routes []RouteContract
	var parseErr error
	ast.Inspect(source, func(node ast.Node) bool {
		if parseErr != nil {
			return false
		}
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		method, ok := unparen(call.Fun).(*ast.SelectorExpr)
		if !ok || !routeMethod(method.Sel.Name) {
			return true
		}
		line := positions.Position(call.Pos()).Line
		route, err := sourceRoute(call, method)
		if err != nil {
			parseErr = fmt.Errorf("route at line %d: %w", line, err)
			return false
		}
		route.SourceLine = line
		routes = append(routes, route)
		return true
	})
	if parseErr != nil {
		return nil, parseErr
	}
	if len(routes) == 0 {
		return nil, fmt.Errorf("no routes found in %s", path)
	}
	if err := ValidateRouteDescriptors(routes); err != nil {
		return nil, err
	}
	return routes, nil
}

func sourceRoute(call *ast.CallExpr, method *ast.SelectorExpr) (RouteContract, error) {
	var route RouteContract
	if len(call.Args) < 2 || call.Ellipsis.IsValid() {
		return route, fmt.Errorf("a static path and explicit handler are required")
	}
	path, err := routeString(call.Args[0])
	if err != nil {
		return route, err
	}
	group, modifiers, err := routeGroup(method.X)
	if err != nil {
		return route, err
	}
	handler, err := routeHandler(call.Args[len(call.Args)-1])
	if err != nil {
		return route, err
	}
	route = RouteContract{Method: method.Sel.Name, Path: APIPrefix + path, Handler: handler,
		ModuleOwner: moduleOwnerFor(handler, APIPrefix+path), Audience: group, Stability: "experimental"}
	applyAuthorization(&route, group, route.Method)
	var explicitAliases []string
	// The outermost fluent call wins, just as it does in ownedGroup.
	for i := len(modifiers) - 1; i >= 0; i-- {
		modifier := modifiers[i]
		name := unparen(modifier.Fun).(*ast.SelectorExpr).Sel.Name
		want := 1
		if name == "Permission" {
			want = 2
		}
		if len(modifier.Args) != want || modifier.Ellipsis.IsValid() {
			return route, fmt.Errorf("invalid %s declaration", name)
		}
		values := make([]string, want)
		for j, arg := range modifier.Args {
			values[j], err = routeString(arg)
			if err != nil {
				return route, err
			}
		}
		switch name {
		case "Permission":
			route.Permission = values[0] + ":" + values[1]
			route.PermissionCode = permissionCodeFor(route.Permission)
		case "PermissionCode":
			route.PermissionCode = values[0]
			if resource, action, ok := legacyPermissionForCode(values[0]); ok {
				route.Permission = resource + ":" + action
			}
		case "Operation":
			route.OperationCode = values[0]
		case "LegacyOperationAlias":
			explicitAliases = append(explicitAliases, values[0])
		case "Scoped":
			if group == "admin" {
				route.Auth = "jwt+admin-account-or-scope+permission"
				route.Ownership, route.Scope = values[0]+"-membership", "assigned-"+values[0]+"-or-global-admin"
			}
		}
	}
	for _, arg := range call.Args[1:] {
		middleware, ok := unparen(arg).(*ast.CallExpr)
		if !ok || expressionName(middleware.Fun) != "middleware.RequirePermission" {
			continue
		}
		if len(middleware.Args) != 3 || middleware.Ellipsis.IsValid() {
			return route, fmt.Errorf("invalid permission middleware")
		}
		resource, err := routeString(middleware.Args[1])
		if err != nil {
			return route, err
		}
		action, err := routeString(middleware.Args[2])
		if err != nil {
			return route, err
		}
		route.Permission = resource + ":" + action
		route.PermissionCode = permissionCodeFor(route.Permission)
	}
	if group == "admin" && (route.Permission == "" || route.PermissionCode == "") {
		return route, fmt.Errorf("admin route requires an explicit permission and permission code")
	}
	if route.OperationCode == "" {
		route.OperationCode = "http." + strings.ToLower(route.Method) + "." + routeID(route.Path)
	}
	applyResourceGovernanceContract(&route)
	route.LegacyAliases = []string{"http." + strings.ToLower(route.Method) + "." + routeID(route.Path),
		"httpapi." + strings.ToLower(route.Method) + "." + routeID(route.Path)}
	for _, alias := range explicitAliases {
		if !containsRouteAlias(route.LegacyAliases, alias) {
			route.LegacyAliases = append(route.LegacyAliases, alias)
		}
	}
	return route, nil
}

func routeMethod(name string) bool {
	switch name {
	case "GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS":
		return true
	}
	return false
}

func routeGroup(expr ast.Expr) (string, []*ast.CallExpr, error) {
	var modifiers []*ast.CallExpr
	for {
		switch value := unparen(expr).(type) {
		case *ast.Ident:
			audience, err := sourceAudience(value, 0)
			return audience, modifiers, err
		case *ast.CallExpr:
			if selector, ok := unparen(value.Fun).(*ast.SelectorExpr); ok {
				switch selector.Sel.Name {
				case "Permission", "PermissionCode", "Operation", "LegacyOperationAlias", "Scoped":
					modifiers = append(modifiers, value)
					expr = selector.X
					continue
				}
			}
		}
		return "", nil, fmt.Errorf("unsupported route group or modifier")
	}
}

// Resolve declared groups by their actual audience, including Admin self
// routes and local aliases. Identifier objects preserve lexical scope; a name
// prefix such as "authenticatedAdminSelf" does not establish authentication.
func sourceAudience(group *ast.Ident, depth int) (string, error) {
	if depth > 32 {
		return "", fmt.Errorf("cyclic route group declaration")
	}
	if group.Obj != nil {
		var initializer ast.Expr
		switch declaration := group.Obj.Decl.(type) {
		case *ast.AssignStmt:
			if len(declaration.Lhs) == 1 && len(declaration.Rhs) == 1 {
				initializer = declaration.Rhs[0]
			}
		case *ast.ValueSpec:
			if len(declaration.Names) == 1 && len(declaration.Values) == 1 {
				initializer = declaration.Values[0]
			}
		}
		if alias, ok := unparen(initializer).(*ast.Ident); ok {
			return sourceAudience(alias, depth+1)
		}
		if call, ok := unparen(initializer).(*ast.CallExpr); ok && expressionName(call.Fun) == "newOwnedGroup" && len(call.Args) >= 3 {
			switch expressionName(call.Args[2]) {
			case "platformroute.AudiencePublic":
				return "public", nil
			case "platformroute.AudienceAuthenticated":
				return "authenticated", nil
			case "platformroute.AudienceAdmin":
				return "admin", nil
			case "platformroute.AudienceIntegration":
				return "integration", nil
			}
		}
		return "", fmt.Errorf("route group must declare a static supported audience")
	}
	// Small source-only fixtures may use the established group names without
	// their Gin setup; unknown identifiers never inherit a name-prefix audience.
	switch group.Name {
	case "public", "authenticated", "admin", "integration":
		return group.Name, nil
	}
	return "", fmt.Errorf("unsupported route group or modifier")
}

func routeString(expr ast.Expr) (string, error) {
	if value, ok := unparen(expr).(*ast.BasicLit); ok && value.Kind == token.STRING {
		return strconv.Unquote(value.Value)
	}
	return "", fmt.Errorf("route path and metadata must be string literals")
}

func routeHandler(expr ast.Expr) (string, error) {
	expr = unparen(expr)
	if call, ok := expr.(*ast.CallExpr); ok {
		expr = call.Fun
	}
	name := expressionName(expr)
	if name == "" {
		return "", fmt.Errorf("unsupported route handler")
	}
	if !strings.Contains(name, ".") {
		return "httpapi." + name, nil
	}
	if strings.HasPrefix(name, "d.") {
		parts := strings.Split(name, ".")
		if len(parts) == 3 {
			return strings.ToLower(parts[1][:1]) + parts[1][1:] + "Handler." + parts[2], nil
		}
	}
	return name, nil
}

func expressionName(expr ast.Expr) string {
	switch value := unparen(expr).(type) {
	case *ast.Ident:
		return value.Name
	case *ast.SelectorExpr:
		if prefix := expressionName(value.X); prefix != "" {
			return prefix + "." + value.Sel.Name
		}
	}
	return ""
}

func unparen(expr ast.Expr) ast.Expr {
	for {
		value, ok := expr.(*ast.ParenExpr)
		if !ok {
			return expr
		}
		expr = value.X
	}
}
