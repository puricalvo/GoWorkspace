package Handlers

import (
	"curso_go/CapaDatos"
	"curso_go/Models"
	"curso_go/utilitarios"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

func Usuario(w http.ResponseWriter, r *http.Request) {
	utilitarios.Request(w, "usuario", nil)
}

func GuardarUsuario(w http.ResponseWriter, r *http.Request) {
	oUsuario := Models.Usuario{}
	//"3"

	data := json.NewDecoder(r.Body)
	err := data.Decode(&oUsuario)

	if err != nil {
		panic("Ocurrio un error")
	}

	if oUsuario.Idusuario == 0 {
		err := CapaDatos.RegistrarUsuarioTransaccion(oUsuario)
		if err != nil {
			fmt.Fprintf(w, "0")
		}
	} else {

		_, err := CapaDatos.ActualizarUsuario(oUsuario)
		if err != nil {
			fmt.Fprintf(w, "0")
		}

	}
	fmt.Fprintf(w, "1")

}

func ListarUsuario(w http.ResponseWriter, r *http.Request) {
	listausuario := CapaDatos.ListarUsuario()
	byteusuario, _ := json.Marshal(listausuario)
	fmt.Fprintf(w, string(byteusuario))
}

func ObtenerUsuarioPorId(w http.ResponseWriter, r *http.Request) {
	//Obtener el valor del nombre
	mapa := mux.Vars(r)
	id := mapa["id"]
	numid, _ := strconv.Atoi(id)
	objusuario := CapaDatos.BuscarUsuarioPorId(numid)
	byteusuario, _ := json.Marshal(objusuario)
	fmt.Fprintf(w, string(byteusuario))
}

func EliminarUsuario(w http.ResponseWriter, r *http.Request) {
	mapa := mux.Vars(r)
	id := mapa["id"]
	num, err := strconv.Atoi(id)
	if err != nil {
		fmt.Fprintf(w, "0")
	}
	_, errores := CapaDatos.EliminarUsuario(num)
	if errores != nil {
		fmt.Fprintf(w, "0")
	}
	fmt.Fprintf(w, "1")
}

func IngresarUsuario(w http.ResponseWriter, r *http.Request) {
	mapa := mux.Vars(r)
	usu := mapa["usu"]
	contra := mapa["contra"]
	cadenaCifrada := utilitarios.Cifrar(contra)
	encontro := CapaDatos.Validar(usu, cadenaCifrada)
	if encontro == "1" {
		//fmt.Fprintf(w, "1")
		idusuario := CapaDatos.ObtenerIdUsuario(usu, cadenaCifrada)
		utilitarios.CrearCookie(w, "idusuario", idusuario)
	}
	fmt.Fprintf(w, encontro)
}
