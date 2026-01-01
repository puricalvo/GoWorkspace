package Models

type Producto struct {
	Idproducto      int
	Nombreproducto  string
	Descripcion     string
	Precio          float64
	Stock           int
	IdCategoria     int
	Nombrecategoria string
	ListaCategoria  []Categoria
	Errores         []string
}
