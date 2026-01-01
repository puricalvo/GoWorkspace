package Handlers

import (
	"curso_go/CapaDatos"
	"curso_go/Models"
	"curso_go/utilitarios"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type ListaProductoForm struct {
	ListaCategoria []Models.Categoria
	ListaProducto  []Models.Producto
	IdCategoria    string
}

func Producto(w http.ResponseWriter, r *http.Request) {
	var oProducto []Models.Producto
	oCategoria := CapaDatos.ListarCategorias()
	idcategoria := r.FormValue("idcategoria") // idcategoria como string
	if r.Method == "GET" {
		oProducto = CapaDatos.ListarProductos()
	} else {
		//POST (Click Button)
		if idcategoria == "" {
			oProducto = CapaDatos.ListarProductos()
		} else {
			// idcategoria como entero
			num, err := strconv.Atoi(idcategoria)
			if err != nil {
				panic(err)
			}
			oProducto = CapaDatos.FiltrarProductosPorCategoria(num)
		}

	}

	oListaProductoForm := ListaProductoForm{ListaCategoria: oCategoria,
		ListaProducto: oProducto, IdCategoria: idcategoria}
	utilitarios.Request(w, "producto", oListaProductoForm)

}

func CrearProducto(w http.ResponseWriter, r *http.Request) {
	listaCategoria := CapaDatos.ListarCategorias()
	oProducto := Models.Producto{ListaCategoria: listaCategoria}
	utilitarios.Request(w, "crearproducto", oProducto)

}
func EditarProducto(w http.ResponseWriter, r *http.Request) {
	listaCategoria := CapaDatos.ListarCategorias()
	mapa := mux.Vars(r)
	idproducto := mapa["id"]
	num, _ := strconv.Atoi(idproducto)
	oProductoObjeto := CapaDatos.FiltrarProductosPorId(num)
	oProductoObjeto.ListaCategoria = listaCategoria
	fmt.Println(oProductoObjeto)
	// oProducto := Models.Producto{ListaCategoria:listaCategoria}
	utilitarios.Request(w, "editarproducto", oProductoObjeto)

}

func EliminarProducto(w http.ResponseWriter, r *http.Request) {
	mapa := mux.Vars(r)
	id := mapa["id"]
	num, _ := strconv.Atoi(id)
	_, err := CapaDatos.EliminarProducto(num)
	if err == nil {
		http.Redirect(w, r, "/producto", 301)
	}
}

func GuardarProducto(w http.ResponseWriter, r *http.Request) {
	idproducto := r.FormValue("idproducto")
	nombre := r.FormValue("nombre")
	descripcion := r.FormValue("descripcion")
	precio := r.FormValue("precio")
	preciofloat, _ := strconv.ParseFloat(precio, 64)
	stock := r.FormValue("stock")
	numstock, _ := strconv.Atoi(stock)
	categoria := r.FormValue("categoria")
	numidcategoria, _ := strconv.Atoi(categoria)

	// Validaciones
	var errorMensajes []string

	errPrecio := utilitarios.ValidarDecimal(precio, "precio")
	if errPrecio != nil {
		errorMensajes = append(errorMensajes, errPrecio.Error())
	}

	errStock := utilitarios.ValidarEntero(stock, "stock")
	if errStock != nil {
		errorMensajes = append(errorMensajes, errStock.Error())
	}

	errorNombre := utilitarios.MaxLength(nombre, "nombre", 100)
	if errorNombre != nil {
		errorMensajes = append(errorMensajes, errorNombre.Error())
	}

	errorNombreMin := utilitarios.MinLength(nombre, "nombre", 3)
	if errorNombreMin != nil {
		errorMensajes = append(errorMensajes, errorNombreMin.Error())
	}

	errorDescripcion := utilitarios.MaxLength(descripcion, "descripcion", 200)
	if errorDescripcion != nil {
		errorMensajes = append(errorMensajes, errorDescripcion.Error())
	}

	errorDescripcionMin := utilitarios.MinLength(descripcion, "descripcion", 4)
	if errorDescripcionMin != nil {
		errorMensajes = append(errorMensajes, errorDescripcionMin.Error())
	}
	listaCategoria := CapaDatos.ListarCategorias()

	oproducto := Models.Producto{Nombreproducto: nombre, Descripcion: descripcion,
		Precio: preciofloat, Stock: numstock, IdCategoria: numidcategoria,
	}
	oproducto.ListaCategoria = listaCategoria

	if idproducto == "" {

		// Validaciones (Basicas) para Insertar
		if len(errorMensajes) > 0 {
			oproducto.Errores = errorMensajes

			utilitarios.Request(w, "crearproducto", oproducto)
			return
		}

		// Validaciones (de base de datos) para insertar
		errorExist := utilitarios.ExisteInsertar("producto", "nombre", nombre)
		if errorExist != nil {
			errorMensajes = append(errorMensajes, errorExist.Error())
			oproducto.Errores = errorMensajes
			utilitarios.Request(w, "crearproducto", oproducto)
			return
		}

		_, err := CapaDatos.InsertarProducto(nombre, descripcion, preciofloat, numstock, numidcategoria)
		if err == nil {
			http.Redirect(w, r, "/producto", 301)
		} else {
			utilitarios.Request(w, "/crearproducto", oproducto)
			return
		}

	} else {
		// Validaciones (Basicas) para Actualizar
		numidproducto, _ := strconv.Atoi(idproducto)
		oproducto.Idproducto = numidproducto
		if len(errorMensajes) > 0 {
			listaCategoria := CapaDatos.ListarCategorias()
			oproducto.Errores = errorMensajes
			oproducto.ListaCategoria = listaCategoria
			utilitarios.Request(w, "editarproducto", oproducto)
			return
		}

		// Validaciones (de base de datos) para Actualizar
		errorExist := utilitarios.ExisteActualizar("producto", "nombre", nombre, "idproducto", numidproducto)
		if errorExist != nil {
			errorMensajes = append(errorMensajes, errorExist.Error())
			oproducto.Errores = errorMensajes
			utilitarios.Request(w, "editarproducto", oproducto)
			return
		}

		_, err := CapaDatos.ActualizarProducto(numidproducto, nombre,
			descripcion, preciofloat, numstock, numidcategoria)
		if err == nil {
			http.Redirect(w, r, "/producto", 301)
		} else {
			utilitarios.Request(w, "/editarproducto", oproducto)
		}
	}
}
