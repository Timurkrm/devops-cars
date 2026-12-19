package repository

import (
	"context"
	"database/sql"
	_ "github.com/lib/pq"
)

type Postgres struct{ DB *sql.DB }

func (p Postgres) Insert(c context.Context, k, id string, b []byte) error {
	_, e := p.DB.ExecContext(c, "INSERT INTO records(kind,id,body) VALUES($1,$2,$3)", k, id, string(b))
	return e
}
func (p Postgres) Read(c context.Context, k, id string) ([]byte, error) {
	var b []byte
	e := p.DB.QueryRowContext(c, "SELECT body FROM records WHERE kind=$1 AND id=$2", k, id).Scan(&b)
	return b, e
}
func (p Postgres) Replace(c context.Context, k, id string, b []byte) error {
	r, e := p.DB.ExecContext(c, "UPDATE records SET body=$3, updated_at=now() WHERE kind=$1 AND id=$2", k, id, string(b))
	if e != nil {
		return e
	}
	n, e := r.RowsAffected()
	if e == nil && n == 0 {
		return Missing
	}
	return e
}
