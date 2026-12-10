package server

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"sync"
)

type route struct {
	Method  string
	Regex   *regexp.Regexp
	handler http.Handler
	Tags    []string
}

type HTTPRouter struct {
	routes   []route
	basePath string
	mutex    sync.RWMutex
}

type Middleware func(next http.Handler) http.HandlerFunc

func NewHTTPRouter() *HTTPRouter {
	return &HTTPRouter{}
}

func NewHTTPRouterWithBasePath(path string) *HTTPRouter {
	return &HTTPRouter{
		basePath: path,
	}
}

var urlParamRegexp = regexp.MustCompile(`\{([^}]+)\}`)

func (h *HTTPRouter) Handle(method, pattern string, handler http.Handler, tags ...string) {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	pattern = urlParamRegexp.ReplaceAllStringFunc(pattern, func(i string) string {
		part := urlParamRegexp.FindStringSubmatch(i)[1]

		// Greedy match ends with `...`. For example, {ID...}
		if strings.HasSuffix(part, "...") {
			return fmt.Sprintf("(?P<%s>.+)?", strings.TrimSuffix(part, "..."))
		}

		return fmt.Sprintf("(?P<%s>[^/]+)", part)
	})

	route := route{
		method,
		regexp.MustCompile("^" + h.basePath + pattern + "/?$"),
		handler,
		tags,
	}

	/*
		In the event that the last defined route is a catch-all, all subsequent
		routes would be ignored.

		For example, if the list of routes is

		- /a
		- /b
		- /

		Then all routes would work as expcted. If an additional route of any
		kind is added, then it will never be accessibble. In the following
		example, `/c` can never be accessed because lookup will stop at `/`:

		- /a
		- /b
		- /
		- /c

		To avoid that, we insert additional routes *before* the final
		catch-all.

		This does not mean that the catch-all can be defined out of
		order! It must be either first or last in the definition list.
	*/
	if len(h.routes) > 1 && h.routes[len(h.routes)-1].Regex.String() == "^/.*$" {
		h.routes = slices.Insert(h.routes, len(h.routes)-1, route)
		return
	}

	h.routes = append(h.routes, route)
}

func (h *HTTPRouter) Reset() {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	h.routes = []route{}
}

func (h *HTTPRouter) HandleFS(pattern string, fs fs.FS, middlewares ...Middleware) {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	handler := http.FileServer(http.FS(fs))
	if h.basePath != "" {
		handler = http.StripPrefix(h.basePath, handler)
	}

	slices.Reverse(middlewares)
	for _, middleware := range middlewares {
		handler = middleware(handler)
	}

	h.routes = append(
		h.routes,
		route{
			"GET",
			regexp.MustCompile("^" + h.basePath + pattern + ".*$"),
			handler,
			[]string{},
		},
	)
}

func (h *HTTPRouter) DeleteByTag(tag string) {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	h.routes = slices.DeleteFunc(
		h.routes,
		func(r route) bool {
			return slices.Contains(r.Tags, tag)
		},
	)
}

type argsContextKey struct{}

func addArgsToContext(ctx context.Context, args map[string]string) context.Context {
	return context.WithValue(ctx, argsContextKey{}, args)
}

func ArgsFromContext(ctx context.Context) (value map[string]string, exists bool) {
	value, exists = ctx.Value(argsContextKey{}).(map[string]string)
	return
}

type paramsContextKey struct{}

func addParamsToContext(ctx context.Context, args url.Values) context.Context {
	return context.WithValue(ctx, paramsContextKey{}, args)
}

func ParamsFromContext(ctx context.Context) (value url.Values, exists bool) {
	value, exists = ctx.Value(paramsContextKey{}).(url.Values)
	return
}

func ParamFromContext(ctx context.Context, name string) string {
	params, exists := ParamsFromContext(ctx)
	if !exists {
		return ""
	}
	return params.Get(name)
}

func (h *HTTPRouter) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.mutex.RLock()
	defer h.mutex.RUnlock()

	var allow []string
	for _, route := range h.routes {
		matches := findNamedMatches(route.Regex, r.URL.Path)
		if len(matches) > 0 {
			if !hasVerb(route.Method, r.Method) {
				allow = append(allow, route.Method)
				continue
			}

			route.handler.ServeHTTP(
				w,
				r.WithContext(
					addArgsToContext(
						addParamsToContext(
							r.Context(),
							r.URL.Query(),
						),
						matches,
					),
				),
			)
			return
		}
	}
	if len(allow) > 0 {
		w.Header().Set("Allow", strings.Join(allow, ", "))
		http.Error(w, "405 method not allowed", http.StatusMethodNotAllowed)
		return
	}
	http.NotFound(w, r)
}

func hasVerb(def, verb string) bool {
	parts := strings.Split(def, "|")
	for _, part := range parts {
		if verb == strings.TrimSpace(part) {
			return true
		}
	}
	return false
}

func findNamedMatches(regex *regexp.Regexp, str string) map[string]string {
	match := regex.FindStringSubmatch(str)

	results := map[string]string{}
	for i, name := range match {
		results[regex.SubexpNames()[i]] = name
	}
	return results
}

func (r *HTTPRouter) String() string {
	j, err := json.MarshalIndent(r.routes, "", "  ")
	if err != nil {
		return ""
	}
	return string(j)
}
