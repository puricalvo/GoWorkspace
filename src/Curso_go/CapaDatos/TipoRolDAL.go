package CapaDatos

import (
	"curso_go/Models"
	"curso_go/db"
	"database/sql"
	"fmt"
)

type ListaTipoRol []Models.TipoRol

func ListarTipoRolData() ListaTipoRol {

	oLista := ListaTipoRol{}
	sqlQuery := `
	select idtiporol,nombre,descripcion
	from tiporol
	where habilitado=true
	`
	db.Open()
	rows, _ := db.Query(sqlQuery)
	for rows.Next() {
		otiporol := Models.TipoRol{}
		rows.Scan(&otiporol.Idtiporol, &otiporol.Nombre,
			&otiporol.Descripciontiporol)
		oLista = append(oLista, otiporol)

	}
	db.Close()
	return oLista
}

func ListarTipoRol() ListaTipoRol {
	oLista := ListaTipoRol{}
	sqlQuery := `
	SELECT idtiporol, nombre
	FROM public.tiporol
	WHERE habilitado=true
	`
	db.Open()
	rows, _ := db.Query(sqlQuery)
	for rows.Next() {
		otiporol := Models.TipoRol{}
		rows.Scan(&otiporol.Idtiporol, &otiporol.Nombre)
		oLista = append(oLista, otiporol)
	}
	db.Close()
	return oLista
}

// Insertar en Tiporol
func InsertarTipoRol(otiporol Models.TipoRol, tx *sql.Tx) (int, error) {
	var idtiporol int
	sql := `
	insert into tiporol(nombre,descripcion,habilitado)
	values($1,$2,true) returning idtiporol
	`
	err := tx.QueryRow(sql, otiporol.Nombre,
		otiporol.Descripciontiporol).Scan(&idtiporol)
	if err != nil {

		return 0, err
	}
	return idtiporol, nil
}

func BuscarPaginaTipoRolBD(opaginatiporol Models.PaginaTipoRol, tx *sql.Tx) (int, error) {

	var cantidad int
	sql := `
		select count(*)
		from paginatiporol
		where idtiporol=$1 and idpagina=$2
	`
	err := tx.QueryRow(sql, opaginatiporol.Idtiporol,
		opaginatiporol.Idpagina).Scan(&cantidad)
	if err != nil {

		return 0, err
	}
	return cantidad, nil
}

func ActualizarTipoRol(otiporol Models.TipoRol, tx *sql.Tx) error {

	sql := `
	update tiporol
	set nombre=$1,descripcion=$2
	where idtiporol=$3
	`
	_, err := tx.Exec(sql, otiporol.Nombre,
		otiporol.Descripciontiporol, otiporol.Idtiporol)
	if err != nil {
		return fmt.Errorf("error no se puede actualizar de la transacción: %v", err)
	}
	return nil
}

func InsertarPaginaTipoRol(opaginatiporol Models.PaginaTipoRol,
	tx *sql.Tx) error {

	sql := `
		insert into paginatiporol(idtiporol,idpagina,habilitado)
		values($1,$2,true)
		`
	_, err := tx.Exec(sql, opaginatiporol.Idtiporol,
		opaginatiporol.Idpagina)
	if err != nil {
		return fmt.Errorf("no se pudo iniciar la transacción: %v", err)

	}
	return nil
}

func ActualizarTodo(opaginatiporol Models.TipoRol,
	tx *sql.Tx) error {

	sql := `
		update paginatiporol
		set habilitado=false
		where idtiporol=$1
		`
	_, err := tx.Exec(sql, opaginatiporol.Idtiporol)
	if err != nil {
		return fmt.Errorf("no se pudo iniciar la transacción: %v", err)

	}
	return nil
}

func ActualizarPaginaTipoBD(opaginatiporol Models.PaginaTipoRol,
	tx *sql.Tx) error {

	sql := `
		update paginatiporol
		set habilitado=true
		where idtiporol=$1 and idpagina=$2
		`
	_, err := tx.Exec(sql, opaginatiporol.Idtiporol,
		opaginatiporol.Idpagina)
	if err != nil {
		return fmt.Errorf("no se pudo iniciar la transacción: %v", err)

	}
	return nil
}

func RegistrarTipoRolItems(otiporol Models.TipoRol, listarol []Models.PaginaTipoRol) error {
	var idtiporol int
	db.Open()

	// Iniciar la transacción
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("no se pudo iniciar la transacción: %v", err)
	}

	// Insertar el TipoRol
	idtiporol, err = InsertarTipoRol(otiporol, tx)
	if err != nil {
		tx.Rollback() // Rollback antes de retornar el error
		return fmt.Errorf("error al insertar el TipoRol: %v", err)
	}

	// Insertar las Páginas de TipoRol
	for _, valor := range listarol {
		valor.Idtiporol = idtiporol
		err = InsertarPaginaTipoRol(valor, tx)
		if err != nil {
			tx.Rollback() // Rollback en caso de error
			return fmt.Errorf("error al insertar la PaginaTipoRol: %v", err)
		}
	}

	// Si todo sale bien, hacemos commit de la transacción
	if err := tx.Commit(); err != nil {
		tx.Rollback() // Hacemos rollback si el commit falla
		return fmt.Errorf("error al hacer commit de la transacción: %v", err)
	}

	// Cerrar la conexión con la base de datos

	db.Close()

	return nil
}

func ActualizarTipoRolItems(otiporol Models.TipoRol, listarol []Models.PaginaTipoRol) error {
	//var idtiporol int
	db.Open()

	// Iniciar la transacción
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("no se pudo iniciar la transacción: %v", err)
	}

	// Insertar el TipoRol
	err = ActualizarTipoRol(otiporol, tx)
	if err != nil {
		tx.Rollback() // Rollback antes de retornar el error
		return fmt.Errorf("error al insertar el TipoRol: %v", err)
	}
	err = ActualizarTodo(otiporol, tx)
	if err != nil {
		tx.Rollback() // Rollback antes de retornar el error
		return fmt.Errorf("error al insertar el TipoRol: %v", err)
	}

	// Insertar las Páginas de TipoRol
	for _, valor := range listarol {

		cantidad, err := BuscarPaginaTipoRolBD(valor, tx)
		if err != nil {
			tx.Rollback() // Rollback en caso de error
			return fmt.Errorf("error al insertar la PaginaTipoRol: %v", err)
		}
		if cantidad == 0 {
			err = InsertarPaginaTipoRol(valor, tx)
		} else {
			err = ActualizarPaginaTipoBD(valor, tx)
		}
	}

	// Si todo sale bien, hacemos commit de la transacción
	if err := tx.Commit(); err != nil {
		tx.Rollback() // Hacemos rollback si el commit falla
		return fmt.Errorf("error al hacer commit de la transacción: %v", err)
	}

	// Cerrar la conexión con la base de datos

	db.Close()

	return nil
}

func BuscarTipoRolCabeceraPorId(id int) Models.TipoRol {

	sqlQuery := `
	select idtiporol,nombre,descripcion
    from tiporol
     where idtiporol=$1
	`
	db.Open()
	rows, _ := db.Query(sqlQuery, id)
	otiporol := Models.TipoRol{}
	for rows.Next() {

		rows.Scan(&otiporol.Idtiporol, &otiporol.Nombre,
			&otiporol.Descripciontiporol)

	}
	db.Close()
	return otiporol
}
