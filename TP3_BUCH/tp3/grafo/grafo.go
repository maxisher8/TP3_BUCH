package grafo

type grafo interface {

	// Agrega el vértice v. Sin ninguna restricción.
	AgregarVertice(v K)

	// Borra el vértice v y todas las aristas que lo tocan. Si v no existe en el grafo, entra en pánico con el mensaje: "No existe el vertice en el grafo".
	BorrarVertice(v K)

	// Agrega la arista v -> w (y w -> v si el grafo no es dirigido). Si alguno de los vértices no existe, entra en pánico con el mensaje: "No existe el vertice en el grafo".
	AgregarArista(v, w K, peso int)

	// Devuelve el peso de la arista v -> w. Si no existe alguno de los vértices, entra en pánico con el mensaje: "No existe el vertice en el grafo".
	Peso(v, w K) int

	// Devuelve todos los vértices del grafo. Si el grafo es dirigido, devuelve todos los vértices w tales que existe la arista v -> w. Si v no existe, entra en pánico con el mensaje: "No existe el vertice en el grafo".
	ObtenerVertices() []K

	// Devuelve los vértices w tales que existe la arista v -> w. Si v no existe, entra en pánico con el mensaje: "No existe el vertice en el grafo".
	Adyacentes(v K) []K
}