package grafo

import (
	TDADiccionario "tdas/diccionario"
)

const (
	_MENSAJE_NO_VERTICE = "No existe el vertice en el grafo"
	_MENSAJE_NO_ARISTA  = "La arista no pertenece al grafo"
)

type grafoDiccionario[K comparable] struct {
	vertices TDADiccionario.Diccionario[K, TDADiccionario.Diccionario[K, int]]
	dirigido bool
}

func CrearGrafo[K comparable](dirigido bool) Grafo[K] {
	return &grafoDiccionario[K]{
		vertices: TDADiccionario.CrearHash[K, TDADiccionario.Diccionario[K, int]](),
		dirigido: dirigido,
	}
}

func (grafo *grafoDiccionario[K]) AgregarVertice(v K) {
	if grafo.HayVertice(v) {
		return
	}
	grafo.vertices.Guardar(v, TDADiccionario.CrearHash[K, int]())
}

func (grafo *grafoDiccionario[K]) HayVertice(v K) bool {
	return grafo.vertices.Pertenece(v)
}

func (grafo *grafoDiccionario[K]) BorrarVertice(v K) {
	grafo.verificarExistenciaVertice(v)

	var vecinos []K
	if grafo.dirigido {
		vecinos = grafo.ObtenerVertices()
	} else {
		vecinos = grafo.Adyacentes(v)
	}
	for _, w := range vecinos {
		adyacentesW := grafo.vertices.Obtener(w)
		if adyacentesW.Pertenece(v) {
			adyacentesW.Borrar(v)
		}
	}

	grafo.vertices.Borrar(v)
}

func (grafo *grafoDiccionario[K]) AgregarArista(v, w K, peso int) {
	grafo.verificarExistenciaVertice(v)
	grafo.verificarExistenciaVertice(w)

	grafo.vertices.Obtener(v).Guardar(w, peso)
	if !grafo.dirigido {
		grafo.vertices.Obtener(w).Guardar(v, peso)
	}
}

func (grafo *grafoDiccionario[K]) Peso(v, w K) int {
	grafo.verificarExistenciaVertice(v)
	adyacentesV := grafo.vertices.Obtener(v)
	if !adyacentesV.Pertenece(w) {
		panic(_MENSAJE_NO_ARISTA)
	}
	return adyacentesV.Obtener(w)
}

func (grafo *grafoDiccionario[K]) ObtenerVertices() []K {
	resultado := make([]K, 0, grafo.vertices.Cantidad())

	grafo.vertices.Iterar(func(v K, _ TDADiccionario.Diccionario[K, int]) bool {
		resultado = append(resultado, v)
		return true
	})

	return resultado
}

func (grafo *grafoDiccionario[K]) Adyacentes(v K) []K {
	grafo.verificarExistenciaVertice(v)

	adyacentesV := grafo.vertices.Obtener(v)
	resultado := make([]K, 0, adyacentesV.Cantidad())
	adyacentesV.Iterar(func(w K, _ int) bool {
		resultado = append(resultado, w)
		return true
	})

	return resultado
}

func (grafo *grafoDiccionario[K]) verificarExistenciaVertice(v K) {
	if !grafo.HayVertice(v) {
		panic(_MENSAJE_NO_VERTICE)
	}
}

