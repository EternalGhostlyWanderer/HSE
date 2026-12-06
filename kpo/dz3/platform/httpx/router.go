package httpx

import (
	"context"
	"fmt"
	"net/http"
	"strings"
)

// Router — маршрутизатор с шаблонами «GET /submissions/{id}»: ServeMux в Go 1.21 не различает
// методы и не умеет параметры пути, а тянуть внешний роутер ради этого не хочется.
type Router struct {
	service string
	routes  []route
}

type route struct {
	method   string
	segments []string
	handler  http.Handler
}

type paramsKey struct{}

// NewRouter создаёт маршрутизатор; имя сервиса попадает в ошибки 404 и 405.
func NewRouter(service string) *Router {
	return &Router{service: service}
}

// Handle регистрирует обработчик. Шаблон — метод, пробел, путь; параметры — в фигурных скобках.
func (r *Router) Handle(pattern string, handler http.HandlerFunc) {
	method, path, ok := strings.Cut(pattern, " ")
	if !ok {
		panic(fmt.Sprintf("шаблон маршрута %q должен иметь вид «МЕТОД /путь»", pattern))
	}
	r.routes = append(r.routes, route{method: method, segments: splitPath(path), handler: handler})
}

// ServeHTTP ищет первый подходящий маршрут; если путь есть, но с другим методом, — 405, иначе 404.
func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	segments := splitPath(req.URL.Path)
	var allowed []string
	for _, rt := range r.routes {
		params, ok := rt.match(segments)
		if !ok {
			continue
		}
		if rt.method != req.Method {
			allowed = append(allowed, rt.method)
			continue
		}
		ctx := context.WithValue(req.Context(), paramsKey{}, params)
		rt.handler.ServeHTTP(w, req.WithContext(ctx))
		return
	}
	if len(allowed) > 0 {
		w.Header().Set("Allow", strings.Join(allowed, ", "))
		WriteError(w, &APIError{
			Status:  http.StatusMethodNotAllowed,
			Code:    "method_not_allowed",
			Message: fmt.Sprintf("Метод %s не поддерживается для %s", req.Method, req.URL.Path),
			Hint:    "Допустимые методы: " + strings.Join(allowed, ", "),
			Service: r.service,
		})
		return
	}
	WriteError(w, &APIError{
		Status:  http.StatusNotFound,
		Code:    "route_not_found",
		Message: "Нет такого адреса: " + req.URL.Path,
		Hint:    "Проверьте путь запроса; список адресов — в Swagger",
		Service: r.service,
	})
}

// Param возвращает параметр пути, например id из «/submissions/{id}».
func Param(r *http.Request, name string) string {
	params, _ := r.Context().Value(paramsKey{}).(map[string]string)
	return params[name]
}

func (rt route) match(segments []string) (map[string]string, bool) {
	if len(segments) != len(rt.segments) {
		return nil, false
	}
	params := make(map[string]string)
	for i, pattern := range rt.segments {
		if strings.HasPrefix(pattern, "{") && strings.HasSuffix(pattern, "}") {
			if segments[i] == "" {
				return nil, false
			}
			params[pattern[1:len(pattern)-1]] = segments[i]
			continue
		}
		if pattern != segments[i] {
			return nil, false
		}
	}
	return params, true
}

func splitPath(path string) []string {
	trimmed := strings.Trim(path, "/")
	if trimmed == "" {
		return nil
	}
	return strings.Split(trimmed, "/")
}
