package CapaDatos

import (
	"curso_go/Models"
	"curso_go/db"
	"database/sql"
)

type ListaPersona []Models.Persona
type ListaTipoPersona []Models.TipoPersona

func ListarTipoPersona() ListaTipoPersona {
	oLista := ListaTipoPersona{}
	sqlQuery := `select * from listartipopersona()`
	db.Open()
	rows, _ := db.Query(sqlQuery)
	//dd/mm/yyyy  15/01/2008
	for rows.Next() {
		otipopersona := Models.TipoPersona{}
		rows.Scan(&otipopersona.Idtipopersona, &otipopersona.Nombre)
		oLista = append(oLista, otipopersona)
	}
	db.Close()
	return oLista
}

func InsertarPersona(opersona Models.Persona) (sql.Result, error) {
	db.Open()
	sql := "select insertarPersona($1,$2,$3,$4,$5)"

	result, err := db.Exec(sql, opersona.Nombre, opersona.Appaterno,
		opersona.Apmaterno, opersona.Idtipopersona,
		opersona.Fechanacimiento)
	db.Close()
	return result, err
}

func ActualizarPersona(opersona Models.Persona) (sql.Result, error) {
	db.Open()
	sql := "select actualizarPersona($1,$2,$3,$4,$5,$6)"

	result, err := db.Exec(sql, opersona.Idpersona, opersona.Nombre,
		opersona.Appaterno,
		opersona.Apmaterno, opersona.Idtipopersona,
		opersona.Fechanacimiento)
	db.Close()
	return result, err
}

func ListarPersonaSinUsuario() ListaPersona {
	oLista := ListaPersona{}
	sqlQuery := `select * from listarpersonassinusuario()`
	db.Open()
	rows, _ := db.Query(sqlQuery)
	//dd/mm/yyyy  15/01/2008
	for rows.Next() {
		opersona := Models.Persona{}
		rows.Scan(&opersona.Idpersona, &opersona.Nombrecompleto)
		oLista = append(oLista, opersona)
	}
	db.Close()
	return oLista
}

func ListarPersona() ListaPersona {
	oLista := ListaPersona{}
	sqlQuery := `select * from listarpersona()`
	db.Open()
	rows, _ := db.Query(sqlQuery)
	//dd/mm/yyyy  15/01/2008
	for rows.Next() {
		opersona := Models.Persona{}
		rows.Scan(&opersona.Idpersona, &opersona.Nombrecompleto,
			&opersona.Nombretipopersona, &opersona.Fechanacimiento)

		opersona.Fechanacimientocadena =
			//02 (dd)  01(mm) 2006(yyyy)
			//02/01/2006
			//2006/01/02
			opersona.Fechanacimiento.Format("02/01/2006")
		oLista = append(oLista, opersona)
	}
	db.Close()
	return oLista
}

func FiltrarPersona(nombrecompleto string) ListaPersona {
	oLista := ListaPersona{}
	sqlQuery := `select * from filtrarpersona($1)`
	db.Open()
	rows, _ := db.Query(sqlQuery, nombrecompleto)
	for rows.Next() {
		opersona := Models.Persona{}
		rows.Scan(&opersona.Idpersona, &opersona.Nombrecompleto,
			&opersona.Nombretipopersona, &opersona.Fechanacimiento)
		opersona.Fechanacimientocadena =
			opersona.Fechanacimiento.Format("02/01/2006")
		oLista = append(oLista, opersona)
	}
	db.Close()
	return oLista
}

func BuscarPersonaPorId(id int) Models.Persona {

	sqlQuery := `select * from recuperarPersona($1)`
	db.Open()
	rows, _ := db.Query(sqlQuery, id)
	opersona := Models.Persona{}
	for rows.Next() {

		rows.Scan(&opersona.Idpersona, &opersona.Nombre,
			&opersona.Appaterno, &opersona.Apmaterno,
			&opersona.Idtipopersona, &opersona.Fechanacimiento,
		)
		opersona.Fechanacimientocadena =
			opersona.Fechanacimiento.Format("02/01/2006")

	}
	db.Close()
	return opersona
}

func EliminarPersona(id int) (sql.Result, error) {

	db.Open()
	sql := "select eliminarpersona($1)"
	result, err := db.Exec(sql, id)
	db.Close()
	return result, err
}
