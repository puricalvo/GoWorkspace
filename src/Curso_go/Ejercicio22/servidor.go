package main

import (
	"curso_go/Handlers"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
)

func main() {
	r := mux.NewRouter()

	//archivos := http.FileServer(http.Dir("../static"))
	//r.PathPrefix("/static/").Handler(http.StripPrefix("/static/", archivos))
	r.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir("../static"))))

	//r.HandleFunc("/", Handlers.Principal)

	// URL Productos
	r.HandleFunc("/producto", Handlers.Producto)
	r.HandleFunc("/producto/nuevo", Handlers.CrearProducto)
	r.HandleFunc("/producto/guardar", Handlers.GuardarProducto)
	r.HandleFunc("/producto/editar/{id}", Handlers.EditarProducto)
	r.HandleFunc("/producto/eliminar/{id}", Handlers.EliminarProducto)

	// URL Categoria
	r.HandleFunc("/categoria", Handlers.Categoria)
	r.HandleFunc("/categoria/nueva", Handlers.CrearCategoria)
	r.HandleFunc("/categoria/editar/{id}", Handlers.EditarCategoria)
	r.HandleFunc("/categoria/eliminar/{id}", Handlers.EliminarCategoria)

	r.HandleFunc("/carrito", Handlers.Carrito)

	// URL Persona
	r.HandleFunc("/persona", Handlers.Persona)
	r.HandleFunc("/listarpersona", Handlers.ListarPersona)
	r.HandleFunc("/listarpersonasinusuario", Handlers.ListarPersonaSinUsuario)
	r.HandleFunc("/listartipopersona", Handlers.ListarTipoPersona)
	r.HandleFunc("/filtrarpersona/{nombre}", Handlers.FiltrarPersona)
	r.HandleFunc("/obtenerpersona/{id}", Handlers.ObtenerPersonaPorId)
	r.HandleFunc("/guardarpersona", Handlers.GuardarPersona)
	r.HandleFunc("/persona/eliminar/{id}", Handlers.EliminarPersona)

	// URL Pais
	r.HandleFunc("/pais", Handlers.Pais)
	r.HandleFunc("/listarpais", Handlers.ListarPais)
	r.HandleFunc("/filtrarpais/{nombre}", Handlers.FiltrarPais)
	r.HandleFunc("/obtenerpais/{id}", Handlers.ObtenerPaisporId)
	r.HandleFunc("/guardarpais", Handlers.GuardarPais)
	r.HandleFunc("/pais/eliminar/{id}", Handlers.EliminarPais)

	// URL Proveedor
	r.HandleFunc("/proveedor", Handlers.Proveedor)
	r.HandleFunc("/listarproveedor", Handlers.ListarProveedor)
	r.HandleFunc("/filtrarproveedor/{idpais}", Handlers.FiltrarProveedor)
	r.HandleFunc("/obtenerproveedor/{id}", Handlers.ObtenerProveedorporId)
	r.HandleFunc("/guardarproveedor", Handlers.GuardarProveedor)
	r.HandleFunc("/proveedor/eliminar/{id}", Handlers.EliminarProveedor)

	// URL Usuario
	r.HandleFunc("/usuario", Handlers.Usuario)
	r.HandleFunc("/guardarusuario", Handlers.GuardarUsuario)
	r.HandleFunc("/listarusuario", Handlers.ListarUsuario)
	r.HandleFunc("/obtenerusuario/{id}", Handlers.ObtenerUsuarioPorId)
	r.HandleFunc("/usuario/eliminar/{id}", Handlers.EliminarUsuario)

	// URL Pagina
	r.HandleFunc("/pagina", Handlers.Pagina)
	r.HandleFunc("/listarpagina", Handlers.ListarPagina)
	r.HandleFunc("/obtenerpagina/{id}", Handlers.ObtenerPaginaporId)
	r.HandleFunc("/guardarpagina", Handlers.GuardarPagina)
	r.HandleFunc("/eliminarpagina/{id}", Handlers.EliminarPagina)

	// URL TipoRol
	r.HandleFunc("/listartiporol", Handlers.ListarTipoRol)
	r.HandleFunc("/listartiporoldata", Handlers.ListarTipoRolData)
	r.HandleFunc("/guardartiporol", Handlers.GuardarTipoRol)
	r.HandleFunc("/obtenertiporol/{id}", Handlers.ObtenerTipoRolPorId)

	//URL Login
	r.HandleFunc("/", Handlers.Login)
	r.HandleFunc("/cerrarsesion", Handlers.CerrarSesion)
	r.HandleFunc("/llenarmenu", Handlers.LlenarMenu)
	r.HandleFunc("/login/{usu}/{contra}", Handlers.IngresarUsuario)

	//URL PaginaTipoRol
	r.HandleFunc("/paginatiporol", Handlers.PaginaTipoRol)
	r.HandleFunc("/paginatiporol/nueva", Handlers.NuevaPaginaTipoRol)
	r.HandleFunc("/paginatiporol/editar/{id}", Handlers.EditarPaginaTipoRol)
	r.HandleFunc("/obtenerpaginatiporol/{id}", Handlers.FiltrarPaginaTipoRolPorId)

	r.HandleFunc("/noencontro", func(w http.ResponseWriter, r *http.Request) {

		http.NotFound(w, r)
	})
	r.HandleFunc("/error", func(w http.ResponseWriter, r *http.Request) {

		http.Error(w, "Error en el servidor", 500)
	})

	var upgrader = websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		CheckOrigin: func(r *http.Request) bool {
			return true
		},
	}

	var clients = make(map[*websocket.Conn]bool)

	r.HandleFunc("/socket", func(w http.ResponseWriter, r *http.Request) {
		ws, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}

		clients[ws] = true

		defer func() {
			delete(clients, ws)
			ws.Close()
		}()

		for {
			msgType, msg, err := ws.ReadMessage()
			if err != nil {
				break
			}

			for client := range clients {
				err := client.WriteMessage(msgType, msg)
				if err != nil {
					client.Close()
					delete(clients, client)
				}
			}
		}
	})

	/* var upgrader = websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
	}
	var clients = make(map[*websocket.Conn]bool)
	r.HandleFunc("/socket", func(w http.ResponseWriter, r *http.Request) {
		ws, _ := upgrader.Upgrade(w, r, nil)
		clients[ws] = true
		for {
			msgType, msg, err := ws.ReadMessage()
			if err != nil {
				delete(clients, ws)
			}

			for client := range clients {
				err := client.WriteMessage(msgType, msg)
				if err != nil {
					return
				}
			}
		}
	})
	*/
	http.ListenAndServe(":8000", r)

}

type Pasatiempo struct {
	Nombre      string
	Descripcion string
}

type Persona struct {
	IdPersona int
	Nombre    string
	ApPaterno string
	Edad      int
	EsHombre  bool
	Amigos    []string
	Hobby     []Pasatiempo
}

func BienvenidoNombre(nombrePagina string) string {
	return "Bienvenido a la pagina " + nombrePagina
}
