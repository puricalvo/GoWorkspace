package CapaDatos

import (
	"curso_go/Models"
	"curso_go/db"
	"database/sql"
)

type ListaProducto []Models.Producto

func ListarProductos() ListaProducto {
	oLista := ListaProducto{}
	sql := "select * from usplistarProductos()"
	db.Open()
	rows, _ := db.Query(sql)
	for rows.Next() {
		oproducto := Models.Producto{}
		rows.Scan(&oproducto.Idproducto, &oproducto.Nombreproducto, &oproducto.Precio,
			&oproducto.Stock, &oproducto.Nombrecategoria)
		oLista = append(oLista, oproducto)
	}
	db.Close()
	return oLista
}

func FiltrarProductosPorCategoria(idcategoria int) ListaProducto {
	oLista := ListaProducto{}
	sql := "select * from uspFiltrarProductosPorCategoria($1)"
	db.Open()
	rows, _ := db.Query(sql, idcategoria)
	for rows.Next() {
		oproducto := Models.Producto{}
		rows.Scan(&oproducto.Idproducto, &oproducto.Nombreproducto, &oproducto.Precio,
			&oproducto.Stock, &oproducto.Nombrecategoria)
		oLista = append(oLista, oproducto)
	}
	db.Close()
	return oLista
}

func EliminarProducto(id int) (sql.Result, error) {
	db.Open()
	sql := "select uspEliminarProducto($1)"
	result, err := db.Exec(sql, id)
	db.Close()
	return result, err
}

func ActualizarProducto(id int, nombre, descripcion string, precio float64, stock int, idcategoria int) (sql.Result, error) {
	db.Open()
	sql := "select uspActualizarProducto($1,$2,$3,$4,$5,$6)"
	result, err := db.Exec(sql, id, nombre, descripcion, precio, stock, idcategoria)
	db.Close()
	return result, err
}

func InsertarProducto(nombre, descripcion string, precio float64, stock int, idcategoria int) (sql.Result, error) {

	db.Open()
	sql := "select uspInsertarProducto($1,$2,$3,$4,$5)"
	result, err := db.Exec(sql, nombre, descripcion, precio, stock, idcategoria)
	db.Close()
	return result, err
}

func FiltrarProductosPorId(idproducto int) Models.Producto {

	sql := "select * from uspObtenerProducto($1)"
	db.Open()
	rows, _ := db.Query(sql, idproducto)
	oproducto := Models.Producto{}
	for rows.Next() {

		rows.Scan(&oproducto.Idproducto, &oproducto.Nombreproducto,
			&oproducto.Descripcion, &oproducto.Precio,
			&oproducto.Stock, &oproducto.IdCategoria)

	}
	db.Close()
	return oproducto
}
