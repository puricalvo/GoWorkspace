package db

import (
	"database/sql"

	_ "github.com/lib/pq"
)

const (
	host     = "localhost"
	port     = "5432"
	user     = "postgres"
	password = "admin"
	dbname   = "bdsupermercado"
)

var cn *sql.DB

func Open() error {
	conection := "host=" + host + " port=" + port + " user=" + user + " " +
		"password=" + password + " dbname=" + dbname + " sslmode=disable"
	db, err := sql.Open("postgres", conection)
	if err != nil {
		return err
	}
	cn = db
	return nil
}

func Query(consulta string, args ...interface{}) (*sql.Rows, error) {
	rows, err := cn.Query(consulta, args...)
	if err != nil {
		return nil, err
	}
	return rows, nil
}

// insert update delete
func Exec(consulta string, args ...interface{}) (sql.Result, error) {
	result, err := cn.Exec(consulta, args...)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func QueryRow(consulta string, args ...interface{}) (error, int) {

	var cantidad int
	err := cn.QueryRow(consulta, args...).Scan(&cantidad)
	if err != nil {
		return err, -1
	}
	return nil, cantidad
}

func Begin() (*sql.Tx, error) {
	tx, err := cn.Begin()
	if err != nil {
		return nil, err
	}
	return tx, nil
}

func Close() {
	if cn != nil {
		cn.Close()
	}
}
