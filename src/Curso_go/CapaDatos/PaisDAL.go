package CapaDatos

import (
	"curso_go/Models"
	"curso_go/db"
	"database/sql"
)

type ListaPais []Models.Pais

func ListarPais() ListaPais {
	oLista := ListaPais{}
	sqlQuery := `select * from listarPais()`
	db.Open()
	rows, _ := db.Query(sqlQuery)
	for rows.Next() {
		opais := Models.Pais{}
		rows.Scan(&opais.Idpais, &opais.Nombre, &opais.Capital)
		oLista = append(oLista, opais)
	}
	db.Close()
	return oLista

}

func FiltrarPais(nombre string) ListaPais {
	oLista := ListaPais{}
	sqlQuery := `select * from filtrarPais($1)`
	db.Open()
	rows, _ := db.Query(sqlQuery, nombre)
	for rows.Next() {
		opais := Models.Pais{}
		rows.Scan(&opais.Idpais, &opais.Nombre, &opais.Capital)
		oLista = append(oLista, opais)
	}
	db.Close()
	return oLista

}

func BuscarPaisPorId(id int) Models.Pais {
	sqlQuery := `select * from uspobtenerpais($1)`
	db.Open()
	rows, _ := db.Query(sqlQuery, id)
	opais := Models.Pais{}
	for rows.Next() {
		rows.Scan(&opais.Idpais, &opais.Nombre, &opais.Capital)
	}
	db.Close()
	return opais
}

func InsertarPais(opais Models.Pais) (sql.Result, error) {
	db.Open()
	sql := "select insertarpais($1,$2)"

	result, err := db.Exec(sql, opais.Nombre, opais.Capital)
	db.Close()
	return result, err
}

func ActualizarPais(opais Models.Pais) (sql.Result, error) {
	db.Open()
	sql := "select actualizarpais($1,$2,$3)"
	result, err := db.Exec(sql, opais.Idpais, opais.Nombre, opais.Capital)
	db.Close()
	return result, err
}

func EliminarPais(id int) (sql.Result, error) {
	db.Open()
	sql := "select eliminarpais($1)"
	result, err := db.Exec(sql, id)
	db.Close()
	return result, err
}
