package CapaDatos

import (
	"curso_go/Models"
	"curso_go/db"
	"database/sql"
)

type ListaCategoria []Models.Categoria

func ListarCategorias() ListaCategoria {

	oLista := ListaCategoria{}
	sqlQuery := `select * from uspListarCategorias()`
	db.Open()
	rows, _ := db.Query(sqlQuery)
	for rows.Next() {
		ocategoria := Models.Categoria{}
		rows.Scan(&ocategoria.IdCategoria, &ocategoria.Nombre, &ocategoria.Descripcion)
		oLista = append(oLista, ocategoria)
	}
	db.Close()
	return oLista

}

func FiltrarCategorias(nombrecategoria string) ListaCategoria {

	oLista := ListaCategoria{}
	sqlQuery := `select * from uspFiltrarCategorias($1)`
	db.Open()
	rows, _ := db.Query(sqlQuery, nombrecategoria)
	for rows.Next() {
		ocategoria := Models.Categoria{}
		rows.Scan(&ocategoria.IdCategoria, &ocategoria.Nombre, &ocategoria.Descripcion)
		oLista = append(oLista, ocategoria)
	}
	db.Close()
	return oLista

}

func InsertarCategoria(nombre, descripcion string) (sql.Result, error) {
	//Validar
	var errorCategoria error
	errorCategoria = Models.MaximoNombreCategoria(nombre)
	if errorCategoria != nil {
		return nil, errorCategoria
	}
	errorCategoria = Models.MaximoDescripcionCategoria(descripcion)
	if errorCategoria != nil {
		return nil, errorCategoria
	}
	db.Open()
	sql := "select insertarCategoria($1,$2)"

	result, err := db.Exec(sql, nombre, descripcion)
	db.Close()
	return result, err
}

func ActualizarCategoria(id int, nombre, descripcion string) (sql.Result, error) {
	var errorCategoria error
	errorCategoria = Models.MaximoNombreCategoria(nombre)
	if errorCategoria != nil {
		return nil, errorCategoria
	}
	errorCategoria = Models.MaximoDescripcionCategoria(descripcion)
	if errorCategoria != nil {
		return nil, errorCategoria
	}
	db.Open()
	sql := "select actualizarCategoria($1,$2,$3)"
	result, err := db.Exec(sql, id, nombre, descripcion)
	db.Close()
	return result, err
}

func BuscarCategoriaPorId(id int) Models.Categoria {

	sqlQuery := `select * from uspBuscarCategoriaPorId($1)`
	db.Open()
	rows, _ := db.Query(sqlQuery, id)
	ocategoria := Models.Categoria{}
	for rows.Next() {
		rows.Scan(&ocategoria.IdCategoria, &ocategoria.Nombre, &ocategoria.Descripcion)
	}
	db.Close()
	return ocategoria
}

func EliminarCategoria(id int) (sql.Result, error) {

	db.Open()
	sql := "select uspEliminarLogicaCategoria($1)"
	result, err := db.Exec(sql, id)
	db.Close()
	return result, err
}
