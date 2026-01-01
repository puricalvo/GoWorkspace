package CapaDatos

import (
	"curso_go/Models"
	"curso_go/db"
	"curso_go/utilitarios"
	"database/sql"
	"strconv"
)

type ListaUsuario []Models.Usuario

func ActualizarPersonaTransaccion(idpersona int, tx *sql.Tx) error {

	sqlQuery := `update persona set btieneusuario=true
	where idpersona=$1`
	_, err := tx.Exec(sqlQuery, idpersona)
	if err != nil {
		return err
	}
	return nil
}

func InsertarUsuarioTransaccion(ousuario Models.Usuario, tx *sql.Tx) error {

	claveCifrada := utilitarios.Cifrar(ousuario.Contra)
	sqlQuery := `insert into usuario(nombreusuario,contra,idpersona,
		idtiporol,habilitado) values($1,$2,$3,$4,true)`
	_, err := tx.Exec(sqlQuery, ousuario.Nombreusuario, claveCifrada, ousuario.Idpersona,
		ousuario.Idtiporol)
	if err != nil {
		return err
	}
	return nil
}

func RegistrarUsuarioTransaccion(ousuario Models.Usuario) error {

	db.Open()
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	err = ActualizarPersonaTransaccion(ousuario.Idpersona, tx)
	if err != nil {
		tx.Rollback()
		return err
	}
	err = InsertarUsuarioTransaccion(ousuario, tx)
	if err != nil {
		tx.Rollback()
		return err
	}
	tx.Commit()
	db.Close()
	return nil
}

func ListarUsuario() ListaUsuario {
	oLista := ListaUsuario{}
	sqlQuery := `
	  select u.idusuario,u.nombreusuario ,
	  p.nombre||' '||p.appaterno||' '||p.apmaterno , t.nombre
      from usuario u inner join persona p
      on u.idpersona=p.idpersona
      inner join tiporol t
      on u.idtiporol=t.idtiporol
	  where u.habilitado=true
	`
	db.Open()
	rows, _ := db.Query(sqlQuery)
	for rows.Next() {
		ousuario := Models.Usuario{}
		rows.Scan(&ousuario.Idusuario, &ousuario.Nombreusuario, &ousuario.Nombrepersona,
			&ousuario.Nombretiporol)
		oLista = append(oLista, ousuario)
	}
	db.Close()
	return oLista
}

func BuscarUsuarioPorId(id int) Models.Usuario {

	sqlQuery := `select * from recuperarUsuario($1)`
	db.Open()
	rows, _ := db.Query(sqlQuery, id)
	ousuario := Models.Usuario{}
	for rows.Next() {

		rows.Scan(&ousuario.Idusuario, &ousuario.Nombreusuario,
			&ousuario.Idpersona, &ousuario.Idtiporol,
			&ousuario.Nombretiporol, &ousuario.Nombrepersona)

	}
	db.Close()
	return ousuario
}

func ActualizarUsuario(ousuario Models.Usuario) (sql.Result, error) {
	db.Open()
	sql := "select uspactualizarusuario($1,$2,$3)"
	result, err := db.Exec(sql, ousuario.Idusuario, ousuario.Nombreusuario, ousuario.Idtiporol)
	db.Close()
	return result, err
}

func EliminarUsuario(id int) (sql.Result, error) {
	db.Open()
	sql := "select uspEliminarusuario($1)"
	result, err := db.Exec(sql, id)
	db.Close()
	return result, err
}

// Existe o no una persona que coincida su nombre usuario y contraseña
func Validar(usuario string, contra string) string {

	var cantidad int
	sqlQuery := `
		select count(*)
		from usuario
		where nombreusuario=$1 and contra=$2
	`
	db.Open()
	err, cantidad := db.QueryRow(sqlQuery, usuario, contra)
	if err != nil {
		panic(err)
		return "0"
	}

	return strconv.Itoa(cantidad)
}

func ObtenerIdUsuario(usuario string, contra string) string {

	var idusuario int
	sqlQuery := `
		select idusuario
		from usuario
		where nombreusuario=$1 and contra=$2
	`
	db.Open()
	err, idusuario := db.QueryRow(sqlQuery, usuario, contra)
	if err != nil {
		panic(err)
		return "0"
	}
	return strconv.Itoa(idusuario)
}
