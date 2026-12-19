package main

import (
	"context"
	"encoding/json"
	"github.com/go-kit/kit/endpoint"
	kit "github.com/go-kit/kit/transport/http"
	"github.com/go-kit/log"
	"io"
	"lab/cars/repository"
	"net/http"
	"strings"
)

func decode(_ context.Context, r *http.Request) (any, error) {
	path := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if r.Method == "POST" && len(path) == 1 {
		if path[0] == "cars" {
			return body[Car](r)
		}
		if path[0] == "orders" {
			return body[Order](r)
		}
	}
	if len(path) == 2 && r.Method == "GET" {
		return ID{path[1]}, nil
	}
	if len(path) == 3 && r.Method == "PATCH" {
		if path[0] == "orders" && path[2] == "status" {
			x, e := body[change](r)
			x.ID = path[1]
			return x, e
		}
		if path[0] == "cars" && path[2] == "sold" {
			return ID{path[1]}, nil
		}
	}
	return nil, repository.Invalid
}
func body[T any](r *http.Request) (T, error) {
	var x T
	d := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	d.DisallowUnknownFields()
	if d.Decode(&x) != nil || d.Decode(new(any)) != io.EOF {
		return x, repository.Invalid
	}
	return x, nil
}
func fail(_ context.Context, e error, w http.ResponseWriter) {
	switch e {
	case repository.Missing:
		http.Error(w, "not found", 404)
	case repository.Invalid:
		http.Error(w, "invalid data", 400)
	default:
		http.Error(w, "internal error", 500)
	}
}
func handler(ep endpoints, l log.Logger) http.Handler {
	routes := map[string]endpoint.Endpoint{"POST cars": ep.create, "GET cars": ep.get, "PATCH cars": ep.sell, "POST orders": ep.order, "GET orders": ep.read, "PATCH orders": ep.patch}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = l.Log("method", r.Method, "path", r.URL.Path)
		if r.URL.Path == "/health" {
			w.WriteHeader(200)
			return
		}
		k := strings.Split(strings.Trim(r.URL.Path, "/"), "/")[0]
		fn, ok := routes[r.Method+" "+k]
		if !ok {
			http.NotFound(w, r)
			return
		}
		kit.NewServer(fn, decode, kit.EncodeJSONResponse, kit.ServerErrorEncoder(fail)).ServeHTTP(w, r)
	})
}
