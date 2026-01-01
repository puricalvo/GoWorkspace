package main

import (
	"curso_go/CapaDatos"
	"fmt"

	_ "github.com/lib/pq"
)

/* const (
	host="localhost"
	port="5432"
	user="postgres"
	password="admin"
	dbname="bdsupermercado"
) */

func main() {

	oLista := CapaDatos.ListarCategorias()
	for _, v := range oLista {
		fmt.Println(v.Nombre)
	}
	/*conection := "host="+host+" port="+port+" user="+user+" "+
	"password="+password+" dbname="+dbname+" sslmode=disable"

	db, err := sql.Open("postgres",conection)
	if err != nil {
		panic("Ocurrio un error de conexion")
	}
	 rows,err:=db.Query(`SELECT idcategoria, nombre, descripcion
			FROM public.categoria where idcategoria=$1`, 3)   // con parametros

	rows,err:=db.Query(`SELECT idcategoria, nombre, descripcion
			FROM public.categoria`)
	if err != nil{
		panic(err)
	}
	oLista := ListaCategoria{}
	for rows.Next(){
		ocategoria := Categoria{}
		rows.Scan(&ocategoria.idcategoria, &ocategoria.nombre, &ocategoria.descripcion)
		oLista = append(oLista, ocategoria)
	}


	defer db.Close()
	for _, v := range oLista{
		fmt.Println(v.nombre)
	}
	fmt.Println("Conexion satisfactoria")
	*/

}
