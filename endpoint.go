package main

import (
	"context"
	"github.com/go-kit/kit/endpoint"
)

type ID struct {
	ID string `json:"id"`
}
type change struct {
	ID     string `json:"-"`
	Status string `json:"status"`
}
type endpoints struct{ create, get, sell, order, read, patch endpoint.Endpoint }

func makeEndpoints(s store) endpoints {
	var a Service = s
	return endpoints{
		create: func(c context.Context, r any) (any, error) { id, e := a.Create(c, r.(Car)); return ID{id}, e },
		get:    func(c context.Context, r any) (any, error) { return a.GetByID(c, r.(ID).ID) },
		sell:   func(c context.Context, r any) (any, error) { return struct{}{}, a.MarkSold(c, r.(ID).ID) },
		order:  func(c context.Context, r any) (any, error) { id, e := s.createOrder(c, r.(Order)); return ID{id}, e },
		read:   func(c context.Context, r any) (any, error) { return s.getOrder(c, r.(ID).ID) },
		patch: func(c context.Context, r any) (any, error) {
			v := r.(change)
			return struct{}{}, s.changeStatus(c, v.ID, v.Status)
		},
	}
}
