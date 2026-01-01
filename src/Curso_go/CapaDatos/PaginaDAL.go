package CapaDatos

import (
	"curso_go/Models"
	"curso_go/db"
	"database/sql"
)

type ListaPagina []Models.Pagina

func ListarPagina() ListaPagina {
	oLista := ListaPagina{}
	sqlQuery := `select * from usplistarpagina()`
	db.Open()
	rows, _ := db.Query(sqlQuery)
	for rows.Next() {
		opagina := Models.Pagina{}
		rows.Scan(&opagina.Idpagina, &opagina.Mensaje, &opagina.Ruta)
		oLista = append(oLista, opagina)
	}
	db.Close()
	return oLista

}

func BuscarPaginaPorId(id int) Models.Pagina {
	sqlQuery := `select * from usprecuperarpagina($1)`
	db.Open()
	rows, _ := db.Query(sqlQuery, id)
	opagina := Models.Pagina{}
	for rows.Next() {
		rows.Scan(&opagina.Idpagina, &opagina.Mensaje, &opagina.Ruta)
	}
	db.Close()
	return opagina
}

func InsertarPagina(opagina Models.Pagina) (sql.Result, error) {
	db.Open()
	sql := "select insertarpagina($1,$2)"

	result, err := db.Exec(sql, opagina.Mensaje, opagina.Ruta)
	db.Close()
	return result, err
}

func ActualizarPagina(opagina Models.Pagina) (sql.Result, error) {
	db.Open()
	sql := "select actualizarpagina($1,$2,$3)"
	result, err := db.Exec(sql, opagina.Idpagina, opagina.Mensaje, opagina.Ruta)
	db.Close()
	return result, err
}

func BuscarPaginasPorUsuario(id int) []Models.Pagina {
	oLista := ListaPagina{}
	sqlQuery := `
		select pa.idpagina,pa.mensaje,pa.ruta
		from usuario u inner join
		tiporol r
		on u.idtiporol=r.idtiporol
		inner join paginatiporol p
		on p.idtiporol=r.idtiporol
		inner join pagina pa
		on pa.idpagina=p.idpagina
		where u.idusuario=$1 and p.habilitado=true
	`
	db.Open()
	rows, _ := db.Query(sqlQuery, id)
	for rows.Next() {
		opagina := Models.Pagina{}
		rows.Scan(&opagina.Idpagina, &opagina.Mensaje, &opagina.Ruta)
		oLista = append(oLista, opagina)
	}
	db.Close()
	return oLista
}

func EliminarPagina(id int) (sql.Result, error) {
	db.Open()
	sql := "update pagina set habilitado=false where idpagina=$1"
	result, err := db.Exec(sql, id)
	db.Close()
	return result, err
}
