package main

import (
	"context"
	kit "github.com/go-kit/kit/transport/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"lab/cars/pb"
	"lab/cars/repository"
)

type rpc struct {
	pb.UnimplementedCarsServer
	create, get, sell kit.Handler
}

func idIn(_ context.Context, v any) (any, error) { return ID{v.(*pb.ID).Id}, nil }
func makeRPC(e endpoints) *rpc {
	return &rpc{
		create: kit.NewServer(e.create, func(_ context.Context, v any) (any, error) {
			x := v.(*pb.Car)
			return Car{Brand: x.Brand, Model: x.Model, Year: int(x.Year), Price: x.Price}, nil
		}, func(_ context.Context, v any) (any, error) { return &pb.ID{Id: v.(ID).ID}, nil }),
		get: kit.NewServer(e.get, idIn, func(_ context.Context, v any) (any, error) {
			a := v.(Car)
			return &pb.Car{Id: a.ID, Brand: a.Brand, Model: a.Model, Year: int32(a.Year), Price: a.Price, Sold: a.Sold}, nil
		}),
		sell: kit.NewServer(e.sell, idIn, func(context.Context, any) (any, error) { return &pb.Empty{}, nil }),
	}
}
func call[T any](c context.Context, h kit.Handler, v any) (*T, error) {
	_, out, e := h.ServeGRPC(c, v)
	switch e {
	case nil:
		return out.(*T), nil
	case repository.Missing:
		return nil, status.Error(codes.NotFound, "not found")
	case repository.Invalid:
		return nil, status.Error(codes.InvalidArgument, "invalid data")
	default:
		return nil, status.Error(codes.Internal, "internal error")
	}
}
func (r *rpc) Create(c context.Context, a *pb.Car) (*pb.ID, error) {
	return call[pb.ID](c, r.create, a)
}
func (r *rpc) GetByID(c context.Context, i *pb.ID) (*pb.Car, error) { return call[pb.Car](c, r.get, i) }
func (r *rpc) MarkSold(c context.Context, i *pb.ID) (*pb.Empty, error) {
	return call[pb.Empty](c, r.sell, i)
}
