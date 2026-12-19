package main

import (
	"database/sql"
	"github.com/go-kit/log"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	"lab/cars/pb"
	"lab/cars/repository"
	"net"
	"net/http"
	"os"
	"time"
)

func main() {
	l := log.With(log.NewLogfmtLogger(log.NewSyncWriter(os.Stdout)), "service", "cars", "ts", log.DefaultTimestampUTC)
	var repo repository.Repository = repository.New()
	if url := os.Getenv("DATABASE_URL"); url != "" {
		db, e := sql.Open("postgres", url)
		if e != nil || db.Ping() != nil {
			_ = l.Log("error", "cannot connect to db")
			os.Exit(1)
		}
		defer db.Close()
		repo = repository.Postgres{DB: db}
	}
	ep := makeEndpoints(store{repo})
	host := os.Getenv("BIND_HOST")
	if host == "" {
		host = "127.0.0.1"
	}
	lis, e := net.Listen("tcp", host+":9090")
	if e != nil {
		panic(e)
	}
	g := grpc.NewServer()
	pb.RegisterCarsServer(g, makeRPC(ep))
	reflection.Register(g)
	srv := &http.Server{Addr: host + ":8080", Handler: handler(ep, l), ReadHeaderTimeout: 5 * time.Second}
	errs := make(chan error, 2)
	go func() { errs <- g.Serve(lis) }()
	go func() { errs <- srv.ListenAndServe() }()
	_ = l.Log("http", srv.Addr, "grpc", lis.Addr())
	_ = l.Log("error", <-errs)
	os.Exit(1)
}
