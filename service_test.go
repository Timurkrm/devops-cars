package main

import (
	"context"
	"github.com/go-kit/log"
	"lab/cars/repository"
	"net/http/httptest"
	"testing"
)

func TestCars(t *testing.T) {
	c := context.Background()
	s := store{repository.New()}
	if _, e := s.Create(c, Car{}); e == nil {
		t.Fatal("empty car")
	}
	id, e := s.Create(c, Car{Brand: "Lada", Model: "Vesta", Year: 2021, Price: 900000})
	if e != nil {
		t.Fatal(e)
	}
	a, e := s.GetByID(c, id)
	if e != nil || a.Sold {
		t.Fatal(a, e)
	}
	if e = s.MarkSold(c, id); e != nil {
		t.Fatal(e)
	}
	a, e = s.GetByID(c, id)
	if e != nil || !a.Sold {
		t.Fatal(a, e)
	}
	h := handler(makeEndpoints(s), log.NewNopLogger())
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/cars/missing", nil))
	if w.Code != 404 {
		t.Fatal(w.Code)
	}
}
func BenchmarkGetByID(b *testing.B) {
	c := context.Background()
	s := store{repository.New()}
	id, e := s.Create(c, Car{Brand: "Lada", Model: "Vesta", Year: 2021, Price: 900000})
	if e != nil {
		b.Fatal(e)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, e := s.GetByID(c, id); e != nil {
			b.Fatal(e)
		}
	}
}
