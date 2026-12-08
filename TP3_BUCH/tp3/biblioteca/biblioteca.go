package biblioteca

import (
	TDACola "TP3_BUCH/tp3/tdas/cola"
	TDADiccionario "TP3_BUCH/tp3/tdas/diccionario"
	TDAGrafo "TP3_BUCH/tp3/tdas/grafo"
	TDAPila "TP3_BUCH/tp3/tdas/pila"
)

const (
	SIN_LIMITE = -1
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

		if limite != SIN_LIMITE && orden.Obtener(v) == limite {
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

	bfs(grafo, []K{origen}, SIN_LIMITE, padres, orden, func(v, w K, esNuevo bool) bool {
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

	bfs(grafo, origenesExistentes, SIN_LIMITE, padres, orden, func(v, w K, esNuevo bool) bool {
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

	bfs(grafo, []K{origen}, SIN_LIMITE, padres, orden, func(v, w K, esNuevo bool) bool {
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
func CFCsGrafo[K comparable](grafo TDAGrafo.Grafo[K]) [][]K {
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
