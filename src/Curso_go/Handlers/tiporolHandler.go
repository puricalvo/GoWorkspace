package Handlers

import (
	"curso_go/CapaDatos"
	"curso_go/Models"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
)

func ListarTipoRol(w http.ResponseWriter, r *http.Request) {
	listatiporol := CapaDatos.ListarTipoRol()
	bytetiporol, _ := json.Marshal(listatiporol)
	fmt.Fprintf(w, string(bytetiporol))
}

func ListarTipoRolData(w http.ResponseWriter, r *http.Request) {
	listatiporoldata := CapaDatos.ListarTipoRolData()
	bytetiporoldata, _ := json.Marshal(listatiporoldata)
	fmt.Fprintf(w, string(bytetiporoldata))
}

func GuardarTipoRol(w http.ResponseWriter, r *http.Request) {
	otiporol := Models.TipoRol{}
	listarol := []Models.PaginaTipoRol{}
	datatiporol := json.NewDecoder(r.Body)
	err := datatiporol.Decode(&otiporol)
	if err != nil {
		panic("Ocurrio un error en el objeto")
	}
	if otiporol.Idpaginascadena != "" {
		cadenaIds := strings.Split(otiporol.Idpaginascadena, "*")
		//["1","3"]
		for _, valor := range cadenaIds {

			entero, _ := strconv.Atoi(valor)
			listarol = append(listarol,
				Models.PaginaTipoRol{Idpagina: entero,
					Idtiporol: otiporol.Idtiporol})
		}
	}

	if otiporol.Idtiporol == 0 {
		err := CapaDatos.RegistrarTipoRolItems(otiporol, listarol)
		if err != nil {
			fmt.Fprintf(w, "0")
		}
	} else {
		fmt.Println("Entro a los errores")
		err := CapaDatos.ActualizarTipoRolItems(otiporol, listarol)
		if err != nil {
			fmt.Fprintf(w, "0")
		}
	}
	fmt.Fprintf(w, "1")

}

// BuscarTipoRolCabeceraPorId
func ObtenerTipoRolPorId(w http.ResponseWriter, r *http.Request) {
	// Obtener el valor del nombre
	mapa := mux.Vars(r)
	id := mapa["id"]
	numid, _ := strconv.Atoi(id)
	obj := CapaDatos.BuscarTipoRolCabeceraPorId(numid)
	bytedata, _ := json.Marshal(obj)
	fmt.Fprintf(w, string(bytedata))
}
