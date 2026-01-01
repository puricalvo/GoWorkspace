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

func Pais(w http.ResponseWriter, r *http.Request) {
	utilitarios.Request(w, "pais", nil)
}

func ListarPais(w http.ResponseWriter, r *http.Request) {
	listapais := CapaDatos.ListarPais()
	bytepais, _ := json.Marshal(listapais)
	fmt.Fprintf(w, string(bytepais))
}

func FiltrarPais(w http.ResponseWriter, r *http.Request) {
	// Obtener el valor del nombre
	mapa := mux.Vars(r)
	nombre := mapa["nombre"]
	listapais := CapaDatos.FiltrarPais(nombre)
	bytepais, _ := json.Marshal(listapais)
	fmt.Fprintf(w, string(bytepais))
}
func ObtenerPaisporId(w http.ResponseWriter, r *http.Request) {
	// Obtener el valor del nombre
	mapa := mux.Vars(r)
	id := mapa["id"]
	numid, _ := strconv.Atoi(id)
	objpais := CapaDatos.BuscarPaisPorId(numid)
	bytepais, _ := json.Marshal(objpais)
	fmt.Fprintf(w, string(bytepais))
}

func GuardarPais(w http.ResponseWriter, r *http.Request) {
	oPais := Models.Pais{}
	data := json.NewDecoder(r.Body)
	err := data.Decode(&oPais)
	if err != nil {
		panic(err)
	}
	if oPais.Idpais == 0 {
		_, err := CapaDatos.InsertarPais(oPais)
		if err != nil {
			fmt.Fprintf(w, "0")
		}
	} else {
		_, err := CapaDatos.ActualizarPais(oPais)
		if err != nil {
			fmt.Fprintf(w, "0")
		}
	}
	fmt.Fprintf(w, "1")

}

func EliminarPais(w http.ResponseWriter, r *http.Request) {
	mapa := mux.Vars(r)
	id := mapa["id"]
	num, err := strconv.Atoi(id)
	if err != nil {
		fmt.Fprintf(w, "0")
	}
	_, errores := CapaDatos.EliminarPais(num)
	if errores != nil {
		fmt.Fprintf(w, "0")
	}
	fmt.Fprintf(w, "1")
}
