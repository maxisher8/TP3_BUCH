package biblioteca

import (
	"math"
	"math/rand"
	TDACola "tdas/cola"
	TDAHeap "tdas/cola_prioridad"
	TDADiccionario "tdas/diccionario"
	TDAPila "tdas/pila"
	TDAGrafo "tp3/grafo"
)

const (
	_SIN_LIMITE                  = -1
	_AMORTIGUACION               = 0.85     //lo que dice en el apunte de wiki del enunciado
	_TOLERANCIA                  = 0.000001 //más precision
	_RESULTADO_MAYOR             = 1
	_RESULTADO_MENOR             = -1
	_RESULTADO_IGUAL             = 0
	_MAX_ITERACIONES_COMUNIDADES = 100
)


func bfs[K comparable](grafo TDAGrafo.Grafo[K], origenes []K, limite int, padres TDADiccionario.Diccionario[K, K], orden TDADiccionario.Diccionario[K, int], visitar func(v, w K) bool) {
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
			if orden.Pertenece(w) {
				continue
			}
			orden.Guardar(w, orden.Obtener(v)+1)
			padres.Guardar(w, v)
			cola.Encolar(w)
			if !visitar(v, w) {
				return
			}
		}
	}
}

func reconstruirCaminoMinimo[K comparable](padres TDADiccionario.Diccionario[K, K], destino K) []K {
	pila := TDAPila.CrearPilaDinamica[K]()
	actual := destino
	pila.Apilar(actual)

	for padres.Pertenece(actual) {
		actual = padres.Obtener(actual)
		pila.Apilar(actual)
	}

	camino := []K{}
	for !pila.EstaVacia() {
		camino = append(camino, pila.Desapilar())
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

	bfs(grafo, []K{origen}, _SIN_LIMITE, padres, orden, func(v, w K) bool {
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

	bfs(grafo, origenesExistentes, _SIN_LIMITE, padres, orden, func(v, w K) bool {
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

	bfs(grafo, []K{origen}, n, padres, orden, func(v, w K) bool {
		resultado = append(resultado, w)
		return true
	})

	return resultado
}

/******* 6 - Ciclo más corto********/
func CicloCamino[K comparable](grafo TDAGrafo.Grafo[K], origen K) []K {
	if !grafo.HayVertice(origen) {
		return nil
	}
	if apuntaA(grafo, origen, origen) {
		return []K{origen, origen}
	}
	padres := TDADiccionario.CrearHash[K, K]()
	orden := TDADiccionario.CrearHash[K, int]()
	var cierre K
	encontrado := false

	bfs(grafo, []K{origen}, _SIN_LIMITE, padres, orden, func(v, w K) bool {
		if apuntaA(grafo, w, origen) {
			cierre = w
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

func apuntaA[K comparable](grafo TDAGrafo.Grafo[K], v, w K) bool {
	for _, i := range grafo.Adyacentes(v) {
		if i == w {
			return true
		}
	}
	return false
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
	n := len(vertices)
	posiciones := TDADiccionario.CrearHash[K, int]()
	for i, v := range vertices {
		posiciones.Guardar(v, i)
	}

	adyacentesPos := make([][]int, n)
	gradoSalida := make([]int, n)
	for i, v := range vertices {
		adyacentes := grafo.Adyacentes(v)
		gradoSalida[i] = len(adyacentes)

		for _, w := range adyacentes {
			adyacentesPos[i] = append(adyacentesPos[i], posiciones.Obtener(w))
		}
	}

	actuales := make([]float64, n)
	nuevos := make([]float64, n)
	aportes := make([]float64, n)

	for i := range actuales {
		actuales[i] = 1 / float64(n)
	}

	for { //... pr(w) / l(w) (?)
		for i := range actuales {
			aportes[i] = 0
			if gradoSalida[i] > 0 {
				aportes[i] = actuales[i] / float64(gradoSalida[i])
			}
		}
		diferencia := 0.0
		for i := range nuevos {
			suma := 0.0
			for _, j := range adyacentesPos[i] {
				suma += aportes[j]
			}
			nuevos[i] = (1-_AMORTIGUACION)/float64(n) + _AMORTIGUACION*suma
			diferencia += math.Abs(nuevos[i] - actuales[i])
		}
		actuales, nuevos = nuevos, actuales
		if diferencia < _TOLERANCIA {
			break
		}
	}
	puntajes := TDADiccionario.CrearHash[K, float64]()
	for i, v := range vertices {
		puntajes.Guardar(v, actuales[i])
	}
	return puntajes
}

// MAYOR A MENOR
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
	//Cada vértice arranca con su propia etiqueta.
	etiquetas := make([]int, n)
	for i := range etiquetas {
		etiquetas[i] = i
	}
	orden := rand.Perm(n)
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
	//Agrupo los vértices según su etiqueta final.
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