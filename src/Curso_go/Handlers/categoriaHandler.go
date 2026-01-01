package Handlers

import (
	"curso_go/CapaDatos"
	"curso_go/Models"
	"curso_go/utilitarios"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type ListaCategoriaForm struct {
	ListaCategoria []Models.Categoria
	Nombre         string
}

func Categoria(w http.ResponseWriter, r *http.Request) {

	var nombreCategoria string
	var oCategoria []Models.Categoria
	if r.Method == "GET" {
		oCategoria = CapaDatos.ListarCategorias()
	} else {
		// Para filtrar
		nombreCategoria = r.FormValue("nombre")
		oCategoria = CapaDatos.FiltrarCategorias(nombreCategoria)
	}
	obj := ListaCategoriaForm{ListaCategoria: oCategoria, Nombre: nombreCategoria}
	utilitarios.Request(w, "categoria", obj)

}

func CrearCategoria(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		utilitarios.Request(w, "nuevacategoria", nil)
	} else {
		idcategoria := r.FormValue("idcategoria")
		nombre := r.FormValue("nombre")
		descripcion := r.FormValue("descripcion")
		categoria := Models.Categoria{Nombre: nombre, Descripcion: descripcion}
		//Agregar
		if idcategoria == "" {
			errorExist := utilitarios.ExisteInsertar("categoria", "nombre", nombre)
			if errorExist != nil {
				categoria.ExisteError = true
				categoria.MensajeError = errorExist.Error()
				utilitarios.Request(w, "nuevacategoria", categoria)
				return
			}

			_, err := CapaDatos.InsertarCategoria(nombre, descripcion)

			if err == nil {
				http.Redirect(w, r, "/categoria", 301)
			} else {
				categoria.ExisteError = true
				categoria.MensajeError = err.Error()
				utilitarios.Request(w, "nuevacategoria", categoria)
				return
			}
		} else {
			// Actualizar
			num, _ := strconv.Atoi(idcategoria)
			categoria.IdCategoria = num
			errorExist := utilitarios.ExisteActualizar("categoria", "nombre", nombre, "idcategoria", num)
			if errorExist != nil {
				categoria.ExisteError = true
				categoria.MensajeError = errorExist.Error()
				utilitarios.Request(w, "editarcategoria", categoria)
				return
			}

			_, err := CapaDatos.ActualizarCategoria(num, nombre, descripcion)
			if err == nil {
				http.Redirect(w, r, "/categoria", 301)
			} else {
				categoria.ExisteError = true
				categoria.MensajeError = err.Error()
				utilitarios.Request(w, "editarcategoria", categoria)
				return
			}
		}
	}

}

func EditarCategoria(w http.ResponseWriter, r *http.Request) {
	mapa := mux.Vars(r)
	id := mapa["id"]
	num, err := strconv.Atoi(id)
	if err != nil {
		panic(err)
	}
	ocategoria := CapaDatos.BuscarCategoriaPorId(num)
	utilitarios.Request(w, "editarcategoria", ocategoria)
}

func EliminarCategoria(w http.ResponseWriter, r *http.Request) {
	mapa := mux.Vars(r)
	id := mapa["id"]
	num, _ := strconv.Atoi(id)
	_, errorCategoria := CapaDatos.EliminarCategoria(num)
	if errorCategoria == nil {
		http.Redirect(w, r, "/categoria", 301)
	}

}
