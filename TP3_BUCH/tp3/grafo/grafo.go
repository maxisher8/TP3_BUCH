package grafo

type Grafo[K comparable] interface {

	// Agrega el vértice v. Si ya existía, no hace nada.
	AgregarVertice(v K)

	// Devuelve true si v pertenece al grafo.
	HayVertice(v K) bool

	// Borra el vértice v y todas las aristas que lo tocan. Si v no pertenece al grafo, entra en pánico.
	BorrarVertice(v K)

	// Agrega la arista v -> w (y w -> v si el grafo no es dirigido). Si alguno de los vértices no existe, entra en pánico.
	AgregarArista(v, w K, peso int)

	// Devuelve el peso de la arista v -> w. Si no existe, entra en pánico.
	Peso(v, w K) int

	// Devuelve todos los vértices del grafo.
	ObtenerVertices() []K

	// Devuelve los vértices w tales que existe la arista v -> w. Si v no pertenece al grafo, entra en pánico.
	Adyacentes(v K) []K
}
