package main

import (
	biblioteca "TP3_BUCH/tp3/biblioteca"
	TDADiccionario "TP3_BUCH/tp3/tdas/diccionario"
	TDAGrafo "TP3_BUCH/tp3/tdas/grafo"
	"fmt"
)

type algoPoli struct {
	grafo   TDAGrafo.Grafo[string]
	ranking []string   // nil hasta el primer mas_imp o persecucion
}

const (
	_SEGUIMIENTO_IMPOSIBLE = "Seguimiento imposible"
	_SEPARADOR_CAMINO      = " -> "
	_NO_SE_ENCONTRO          = "No se encontro recorrido"
	_SEPARADOR_LISTA 	 = ", "
	_SEPARADOR_PARAMETROS  = ","
	_MIN_PARAMETROS = 2

	_CMD_MIN_SEGUIMIENTOS = "min_seguimientos"
	_CMD_MAS_IMP          = "mas_imp"
	_CMD_PERSECUCION      = "persecucion"
	_CMD_DIVULGAR         = "divulgar"
	_CMD_DIVULGAR_CICLO   = "divulgar_ciclo"
	_CMD_CFC              = "cfc"
)

type algoPoli struct {
	grafo   TDAGrafo.Grafo[string]
	ranking []string
	cfcs    [][]string
}

func (a *algoPoli) ejecutarComando(linea string) {
	campos := strings.Fields(linea)
	if len(campos) == 0 {
		return
	}

	comando := campos[0]
	parametros := campos[1:]

	switch comando {
		case _CMD_MIN_SEGUIMIENTOS:
			a.minSeguimientos(parametros)
		case _CMD_MAS_IMP:
			a.masImportantes(parametros)
		case _CMD_PERSECUCION:
			a.persecucion(parametros)
		case _CMD_DIVULGAR:
			a.divulgar(parametros)
		case _CMD_DIVULGAR_CICLO:
			a.divulgarCiclo(parametros)
		case _CMD_CFC:
			a.cfc()
		}
}

func (a *algoPoli) obtenerRanking() []string {
	if a.ranking == nil {
		puntajes := biblioteca.PageRank(a.grafo)
		a.ranking = biblioteca.OrdenarPorPuntaje(puntajes)
	}

	return a.ranking
}

/*1*/
func (a *algoPoli) minSeguimientos(parametros []string) {
	if len(parametros) != 2 {
		return
	}

	camino := biblioteca.CaminoMinimoOrigenDestino(grafo, parametros[0], parametros[1])
	if camino == nil {
		fmt.Println(_SEGUIMIENTO_IMPOSIBLE)
		return
	}

	fmt.Println(strings.Join(camino, _SEPARADOR_CAMINO))
}

/*3*/
func (a *algoPoli) persecucion(parametros []string) {
	if len(parametros) != _MIN_PARAMETROS {
		return
	}

	agentes := strings.Split(parametros[0], _SEPARADOR_PARAMETROS)

	k, err := strconv.Atoi(parametros[1])
	if err != nil || k <= 0 {
		return
	}

	ranking := a.obtenerRanking()
	if k > len(ranking) {
		k = len(ranking)
	}

	camino := biblioteca.CaminoMinimoAObjetivos(a.grafo, agentes, ranking[:k])
	if camino == nil {
		fmt.Println(_SEGUIMIENTO_IMPOSIBLE)
		return
	}

	fmt.Println(strings.Join(camino, _SEPARADOR_CAMINO))
}

/*5*/
func (a *algoPoli) divulgar(parametros []string) {
	if len(parametros) != _MIN_PARAMETROS {
		return
	}

	n, err := strconv.Atoi(parametros[1])
	if err != nil || n < 0 {
		return
	}

	alcanzados := biblioteca.VerticesHastaDistancia(grafo, parametros[0], n)
	fmt.Println(strings.Join(alcanzados, _SEPARADOR_LISTA))
}

/*6*/
func (a *algoPoli) divulgarCiclo(parametros []string) {
	if len(parametros) != 1 {
		return
	}

	ciclo := biblioteca.CicloCamino(grafo, parametros[0])
	if ciclo == nil {
		fmt.Println(_NO_SE_ENCONTRO)
		return
	}

	fmt.Println(strings.Join(ciclo, _SEPARADOR_CAMINO))
}

/*7*/