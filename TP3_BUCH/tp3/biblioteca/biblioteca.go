package biblioteca

import (
	TDAGrafo "tp3/grafo"
	TDACola "tdas/cola"
	TDADiccionario "tdas/diccionario"
	TDAPila "tdas/pila"
	TDAHeap "tdas/cola_prioridad"
	"math"
	"math/rand"
)

const (
	_SIN_LIMITE = -1
	_AMORTIGUACION   = 0.85 //lo que dice en el apunte de wiki del enunciado
	_TOLERANCIA      = 0.000001 //más precision 
	_RESULTADO_MAYOR = 1
	_RESULTADO_MENOR = -1
	_RESULTADO_IGUAL = 0
	_MAX_ITERACIONES_COMUNIDADES = 100
)

/*    5 / 7      */

func bfs[K comparable](grafo TDAGrafo.Grafo[K], origenes []K, limite int, padres TDADiccionario.Diccionario[K, K], orden TDADiccionario.Diccionario[K, int], visitar func(v, w K, esNuevo bool) bool) {
	cola := TDACola.CrearColaEnlazada[K]()
	for _, origen := range origenes {
		if !orden.Pertenece(origen) {
			orden.Guardar(origen, 0)
			cola.Encolar(origen)
		}
	}
	for !cola.EstaVacia() {
		v := cola.Desencolar()
		if limite != _SIN_LIMITE && orden.Obtener(v) == limite {
			continue
		}
		for _, w := range grafo.Adyacentes(v) {
			esNuevo := !orden.Pertenece(w)
			if esNuevo {
				orden.Guardar(w, orden.Obtener(v)+1)
				padres.Guardar(w, v)
				cola.Encolar(w)
			}
			if !visitar(v, w, esNuevo) {
				return
			}
		}
	}
}

func reconstruirCaminoMinimo[K comparable](padres TDADiccionario.Diccionario[K, K], destino K) []K {
	camino := []K{destino}
	actual := destino

	for padres.Pertenece(actual) {
		actual = padres.Obtener(actual)
		camino = append(camino, actual)
	}
	for i, j := 0, len(camino)-1; i < j; i, j = i+1, j-1 {
		camino[i], camino[j] = camino[j], camino[i]
	}

	return camino
}

/*--------------------------------------------------------------------------------------------------*/

/******* 1 - Mínimos Seguimientos ********/
func CaminoMinimoOrigenDestino[K comparable](grafo TDAGrafo.Grafo[K], origen, destino K) []K {
	if !grafo.HayVertice(origen) || !grafo.HayVertice(destino) {
		return nil
	}

	if origen == destino {
		return []K{origen}
	}

	padres := TDADiccionario.CrearHash[K, K]()
	orden := TDADiccionario.CrearHash[K, int]()

	bfs(grafo, []K{origen}, _SIN_LIMITE, padres, orden, func(v, w K, esNuevo bool) bool {
		return w != destino
	})

	if !orden.Pertenece(destino) {
		return nil
	}

	return reconstruirCaminoMinimo(padres, destino)
}

/****** 3 - Persecución rápida ********/
func verificarValidez[K comparable](origenes []K, grafo TDAGrafo.Grafo[K]) []K {
	validos := []K{}
	for _, origen := range origenes {
		if grafo.HayVertice(origen) {
			validos = append(validos, origen)
		}
	}
	return validos
}

func CaminoMinimoAObjetivos[K comparable](grafo TDAGrafo.Grafo[K], origenes []K, objetivos []K) []K {
	prioridad := TDADiccionario.CrearHash[K, int]()
	for i, objetivo := range objetivos {
		if !prioridad.Pertenece(objetivo) {
			prioridad.Guardar(objetivo, i)
		}
	}
	origenesExistentes := verificarValidez(origenes, grafo)
	if len(origenesExistentes) == 0 {
		return nil
	}

	var mejor K
	mejorDistancia := 0
	encontrado := false
	for _, origen := range origenesExistentes {
		if !prioridad.Pertenece(origen) {
			continue
		}
		if !encontrado || prioridad.Obtener(origen) < prioridad.Obtener(mejor) {
			mejor = origen
			encontrado = true
		}
	}

	if encontrado {
		return []K{mejor}
	}

	padres := TDADiccionario.CrearHash[K, K]()
	orden := TDADiccionario.CrearHash[K, int]()

	bfs(grafo, origenesExistentes, _SIN_LIMITE, padres, orden, func(v, w K, esNuevo bool) bool {
		if !esNuevo {
			return true
		}
		distancia := orden.Obtener(w)
		if encontrado && distancia > mejorDistancia {
			return false
		}
		if prioridad.Pertenece(w) {
			if !encontrado || prioridad.Obtener(w) < prioridad.Obtener(mejor) {
				mejor = w
				mejorDistancia = distancia
				encontrado = true
			}
		}
		return true
	})
	if !encontrado {
		return nil
	}
	return reconstruirCaminoMinimo(padres, mejor)
}

/******* 5 - Divulgación de rumor ********/
func VerticesHastaDistancia[K comparable](grafo TDAGrafo.Grafo[K], origen K, n int) []K {
	resultado := []K{}
	if !grafo.HayVertice(origen) {
		return resultado
	}

	padres := TDADiccionario.CrearHash[K, K]()
	orden := TDADiccionario.CrearHash[K, int]()

	bfs(grafo, []K{origen}, n, padres, orden, func(v, w K, esNuevo bool) bool {
		if esNuevo {
			resultado = append(resultado, w)
		}
		return true
	})

	return resultado
}

/******* 6 - Ciclo más corto********/
func CicloCamino[K comparable](grafo TDAGrafo.Grafo[K], origen K) []K {
	if !grafo.HayVertice(origen) {
		return nil
	}

	padres := TDADiccionario.CrearHash[K, K]()
	orden := TDADiccionario.CrearHash[K, int]()

	var cierre K
	encontrado := false

	bfs(grafo, []K{origen}, _SIN_LIMITE, padres, orden, func(v, w K, esNuevo bool) bool {
		if w == origen {
			cierre = v
			encontrado = true
			return false
		}
		return true
	})

	if !encontrado {
		return nil
	}

	return append(reconstruirCaminoMinimo(padres, cierre), origen)
}

/****** 7 - Componentes Fuertemente Conexas ********/
func CFC[K comparable](grafo TDAGrafo.Grafo[K]) [][]K {
	resultados := [][]K{}
	visitados := TDADiccionario.CrearHash[K, bool]()

	for _, v := range grafo.ObtenerVertices() {
		if !visitados.Pertenece(v) {
			orden := TDADiccionario.CrearHash[K, int]()
			masBajo := TDADiccionario.CrearHash[K, int]()
			pila := TDAPila.CrearPilaDinamica[K]()
			apilados := TDADiccionario.CrearHash[K, bool]()
			contadorGlobal := 0

			dfsCFC(grafo, v, visitados, orden, masBajo, pila, apilados, &resultados, &contadorGlobal)
		}
	}

	return resultados
}

func dfsCFC[K comparable](grafo TDAGrafo.Grafo[K], v K, visitados TDADiccionario.Diccionario[K, bool], orden TDADiccionario.Diccionario[K, int], masBajo TDADiccionario.Diccionario[K, int], pila TDAPila.Pila[K], apilados TDADiccionario.Diccionario[K, bool], cfcs *[][]K, contadorGlobal *int) {
	orden.Guardar(v, *contadorGlobal)
	masBajo.Guardar(v, *contadorGlobal)
	*contadorGlobal++

	visitados.Guardar(v, true)
	pila.Apilar(v)
	apilados.Guardar(v, true)

	for _, w := range grafo.Adyacentes(v) {
		if !visitados.Pertenece(w) {
			dfsCFC(grafo, w, visitados, orden, masBajo, pila, apilados, cfcs, contadorGlobal)
		}
		if apilados.Pertenece(w) {
			masBajo.Guardar(v, min(masBajo.Obtener(v), masBajo.Obtener(w)))
		}
	}

	if orden.Obtener(v) == masBajo.Obtener(v) {
		nuevaCFC := []K{}

		for {
			w := pila.Desapilar()
			apilados.Borrar(w)
			nuevaCFC = append(nuevaCFC, w)

			if w == v {
				break
			}
		}

		*cfcs = append(*cfcs, nuevaCFC)
	}
}




/** 2 **/

func EntrantesDeCadaVertice[K comparable](grafo TDAGrafo.Grafo[K]) TDADiccionario.Diccionario[K, []K] {
	entrantes := TDADiccionario.CrearHash[K, []K]()
	vertices := grafo.ObtenerVertices()
	for _, v := range vertices {
		entrantes.Guardar(v, []K{})
	}
	for _, u := range vertices {
		for _, v := range grafo.Adyacentes(u) {
			entrantes.Guardar(v, append(entrantes.Obtener(v), u))
		}
	}
	return entrantes
}

func PageRank[K comparable](grafo TDAGrafo.Grafo[K]) TDADiccionario.Diccionario[K, float64] {
	vertices := grafo.ObtenerVertices()
	n := float64(len(vertices))
	entrantes := EntrantesDeCadaVertice(grafo)
	puntajes := TDADiccionario.CrearHash[K, float64]()
	for _, v := range vertices {
		puntajes.Guardar(v, 1/n)
	}

	for {
		nuevos := TDADiccionario.CrearHash[K, float64]()
		diferencia := 0.0
		for _, v := range vertices {
			suma := 0.0
			for _, u := range entrantes.Obtener(v) {
				suma += puntajes.Obtener(u) / float64(len(grafo.Adyacentes(u)))
			}
			nuevo := (1-_AMORTIGUACION)/n + _AMORTIGUACION*suma
			nuevos.Guardar(v, nuevo)
			diferencia += math.Abs(nuevo - puntajes.Obtener(v))
		}

		puntajes = nuevos
		if diferencia < _TOLERANCIA {
			break
		}
	}
	return puntajes
}

//MAYOR A MENOR
func OrdenarPorPuntaje[K comparable](puntajes TDADiccionario.Diccionario[K, float64]) []K {
	vertices := make([]K, 0, puntajes.Cantidad())
	puntajes.Iterar(func(v K, _ float64) bool {
		vertices = append(vertices, v)
		return true
	})

	heap := TDAHeap.CrearHeapArr(vertices, func(a, b K) int {
		puntajeA := puntajes.Obtener(a)
		puntajeB := puntajes.Obtener(b)
		if puntajeA > puntajeB {
			return _RESULTADO_MAYOR
		}
		if puntajeA < puntajeB {
			return _RESULTADO_MENOR
		}
		return _RESULTADO_IGUAL
	})
	ranking := make([]K, 0, len(vertices))
	for !heap.EstaVacia() {
		ranking = append(ranking, heap.Desencolar())
	}
	return ranking
}



/*** 4 ***/
func Comunidades[K comparable](grafo TDAGrafo.Grafo[K]) [][]K {
	vertices := grafo.ObtenerVertices()
	n := len(vertices)

	posiciones := TDADiccionario.CrearHash[K, int]()
	for i, v := range vertices {
		posiciones.Guardar(v, i)
	}

	entrantes := EntrantesDeCadaVertice(grafo)
	entrantesPos := make([][]int, n)
	for i, v := range vertices {
		for _, u := range entrantes.Obtener(v) {
			entrantesPos[i] = append(entrantesPos[i], posiciones.Obtener(u))
		}
	}
	// 1. Cada vértice arranca con su propia etiqueta.
	etiquetas := make([]int, n)
	for i := range etiquetas {
		etiquetas[i] = i
	}
	// 2. Orden aleatorio, fijo para todas las iteraciones.
	orden := rand.Perm(n)

	// 3. Cada vértice toma la etiqueta más frecuente entre sus entrantes.
	//    La actualización es asincrónica: se usan las etiquetas más recientes.
	for iteracion := 0; iteracion < _MAX_ITERACIONES_COMUNIDADES; iteracion++ {
		huboCambios := false
		for _, i := range orden {
			if len(entrantesPos[i]) == 0 {
				continue
			}
			nueva := etiquetaMasFrecuente(entrantesPos[i], etiquetas)
			if nueva != etiquetas[i] {
				etiquetas[i] = nueva
				huboCambios = true
			}
		}
		if !huboCambios {
			break
		}
	}
	// 4. Agrupo los vértices según su etiqueta final.
	indiceComunidad := TDADiccionario.CrearHash[int, int]()
	comunidades := [][]K{}

	for i, v := range vertices {
		etiqueta := etiquetas[i]
		if !indiceComunidad.Pertenece(etiqueta) {
			indiceComunidad.Guardar(etiqueta, len(comunidades))
			comunidades = append(comunidades, []K{})
		}
		indice := indiceComunidad.Obtener(etiqueta)
		comunidades[indice] = append(comunidades[indice], v)
	}

	return comunidades
}

// etiquetaMasFrecuente devuelve la etiqueta que más se repite entre los vecinos.
// En caso de empate, devuelve la primera que alcanzó la frecuencia máxima.
func etiquetaMasFrecuente(vecinos []int, etiquetas []int) int {
	frecuencias := TDADiccionario.CrearHash[int, int]()
	mejor := etiquetas[vecinos[0]]
	mejorFrecuencia := 0

	for _, j := range vecinos {
		etiqueta := etiquetas[j]

		frecuencia := 1
		if frecuencias.Pertenece(etiqueta) {
			frecuencia = frecuencias.Obtener(etiqueta) + 1
		}
		frecuencias.Guardar(etiqueta, frecuencia)

		if frecuencia > mejorFrecuencia {
			mejor = etiqueta
			mejorFrecuencia = frecuencia
		}
	}

	return mejor
}