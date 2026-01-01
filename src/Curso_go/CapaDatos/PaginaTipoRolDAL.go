package CapaDatos

import (
	"curso_go/Models"
	"curso_go/db"
)

type ListaPaginaTipoRol []Models.PaginaTipoRol

func FiltrarPaginaTipoRolPorId(id int) ListaPaginaTipoRol {
	oListapaginatiporol := ListaPaginaTipoRol{}
	sqlQuery := `select idpagina
				 from paginatiporol
				 where idtiporol=$1 and habilitado=true
				`
	db.Open()
	rows, _ := db.Query(sqlQuery, id)
	for rows.Next() {
		opagimatiporol := Models.PaginaTipoRol{}
		rows.Scan(&opagimatiporol.Idpagina)
		oListapaginatiporol = append(oListapaginatiporol, opagimatiporol)
	}
	db.Close()
	return oListapaginatiporol

}
