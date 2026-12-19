package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"lab/cars/repository"
	"strings"
	"time"
)

type Car struct {
	ID    string  `json:"id"`
	Brand string  `json:"brand"`
	Model string  `json:"model"`
	Year  int     `json:"year"`
	Price float64 `json:"price"`
	Sold  bool    `json:"sold"`
}
type Order struct {
	ID           string `json:"id"`
	CustomerID   string `json:"customer_id"`
	RestaurantID string `json:"restaurant_id"`
	Status       string `json:"status"`
	CreatedOn    int64  `json:"created_on"`
	Items        []Item `json:"order_items,omitempty"`
}
type Item struct {
	Code     string  `json:"product_code"`
	Name     string  `json:"name"`
	Price    float32 `json:"unit_price"`
	Quantity int32   `json:"quantity"`
}
type Service interface {
	Create(context.Context, Car) (string, error)
	GetByID(context.Context, string) (Car, error)
	MarkSold(context.Context, string) error
}
type store struct{ repo repository.Repository }

func uid() string {
	var b [16]byte
	if _, e := rand.Read(b[:]); e != nil {
		panic(e)
	}
	b[6] = b[6]&15 | 64
	b[8] = b[8]&63 | 128
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
}
func (s store) save(c context.Context, kind, id string, obj any, create bool) error {
	b, e := json.Marshal(obj)
	if e != nil {
		return repository.Invalid
	}
	if create {
		return s.repo.Insert(c, kind, id, b)
	}
	return s.repo.Replace(c, kind, id, b)
}
func (s store) load(c context.Context, kind, id string, v any) error {
	b, e := s.repo.Read(c, kind, id)
	if e != nil {
		return e
	}
	return json.Unmarshal(b, v)
}
func (s store) Create(c context.Context, a Car) (string, error) {
	if strings.TrimSpace(a.Brand) == "" || strings.TrimSpace(a.Model) == "" || a.Year < 1886 || a.Year > time.Now().Year()+1 || a.Price < 0 {
		return "", repository.Invalid
	}
	a.ID = uid()
	a.Sold = false
	return a.ID, s.save(c, "cars", a.ID, a, true)
}
func (s store) GetByID(c context.Context, id string) (Car, error) {
	var a Car
	e := s.load(c, "cars", id, &a)
	return a, e
}
func (s store) MarkSold(c context.Context, id string) error {
	a, e := s.GetByID(c, id)
	if e != nil {
		return e
	}
	a.Sold = true
	return s.save(c, "cars", id, a, false)
}
func (s store) createOrder(c context.Context, o Order) (string, error) {
	if o.CustomerID == "" || o.RestaurantID == "" {
		return "", repository.Invalid
	}
	o.ID = uid()
	o.CreatedOn = time.Now().Unix()
	o.Status = "Pending"
	return o.ID, s.save(c, "orders", o.ID, o, true)
}
func (s store) getOrder(c context.Context, id string) (Order, error) {
	var o Order
	e := s.load(c, "orders", id, &o)
	return o, e
}
func (s store) changeStatus(c context.Context, id, status string) error {
	if strings.TrimSpace(status) == "" {
		return repository.Invalid
	}
	o, e := s.getOrder(c, id)
	if e != nil {
		return e
	}
	o.Status = status
	return s.save(c, "orders", id, o, false)
}
