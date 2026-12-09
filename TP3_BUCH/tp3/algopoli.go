package main

import (
	"fmt"
	"strconv"
	"strings"
	"tp3/biblioteca"
	TDAGrafo "tp3/grafo"
)

const (
	_SEGUIMIENTO_IMPOSIBLE = "Seguimiento imposible"
	_SEPARADOR_CAMINO      = " -> "
	_NO_SE_ENCONTRO        = "No se encontro recorrido"
	_SEPARADOR_LISTA       = ", "
	_SEPARADOR_PARAMETROS  = ","
	_MIN_PARAMETROS        = 2

	_CMD_MIN_SEGUIMIENTOS = "min_seguimientos"
	_CMD_MAS_IMP          = "mas_imp"
	_CMD_PERSECUCION      = "persecucion"
	_CMD_DIVULGAR         = "divulgar"
	_CMD_DIVULGAR_CICLO   = "divulgar_ciclo"
	_CMD_CFC              = "cfc"
	_CMD_COMUNIDADES      = "comunidades"
	_CMD_DESCONOCIDO      = "comando desconocido"
)

type algoPoli struct {
	grafo                 TDAGrafo.Grafo[string]
	ranking               []string
	cfcs                  [][]string
	comunidadesCalculadas [][]string
}

func (algopoli *algoPoli) ejecutarComando(linea string) {
	campos := strings.Fields(linea)
	if len(campos) == 0 {
		return
	}

	comando := campos[0]
	parametros := campos[1:]

	switch comando {
	case _CMD_MIN_SEGUIMIENTOS:
		algopoli.minSeguimientos(parametros)
	case _CMD_MAS_IMP:
		algopoli.masImportantes(parametros)
	case _CMD_PERSECUCION:
		algopoli.persecucion(parametros)
	case _CMD_COMUNIDADES:
		algopoli.comunidades(parametros)
	case _CMD_DIVULGAR:
		algopoli.divulgar(parametros)
	case _CMD_DIVULGAR_CICLO:
		algopoli.divulgarCiclo(parametros)
	case _CMD_CFC:
		algopoli.cfc()
	default:
		fmt.Println(_CMD_DESCONOCIDO)
	}
}

func (algopoli *algoPoli) obtenerRanking() []string {
	if algopoli.ranking == nil {
		puntajes := biblioteca.PageRank(algopoli.grafo)
		algopoli.ranking = biblioteca.OrdenarPorPuntaje(puntajes)
	}

	return algopoli.ranking
}

/*1*/
func (algopoli *algoPoli) minSeguimientos(parametros []string) {
	if len(parametros) != 2 {
		return
	}

	camino := biblioteca.CaminoMinimoOrigenDestino(algopoli.grafo, parametros[0], parametros[1])
	if camino == nil {
		fmt.Println(_SEGUIMIENTO_IMPOSIBLE)
		return
	}

	fmt.Println(strings.Join(camino, _SEPARADOR_CAMINO))
}

/*2*/
func (algopoli *algoPoli) masImportantes(parametros []string) {
	if len(parametros) != 1 {
		return
	}

	cantidad, err := strconv.Atoi(parametros[0])
	if err != nil || cantidad < 0 {
		return
	}
	ranking := algopoli.obtenerRanking()
	if cantidad > len(ranking) {
		cantidad = len(ranking)
	}

	fmt.Println(strings.Join(ranking[:cantidad], _SEPARADOR_LISTA))
}

/*3*/
func (algopoli *algoPoli) persecucion(parametros []string) {
	if len(parametros) != _MIN_PARAMETROS {
		return
	}
	agentes := strings.Split(parametros[0], _SEPARADOR_PARAMETROS)
	k, err := strconv.Atoi(parametros[1])
	if err != nil || k <= 0 {
		return
	}
	ranking := algopoli.obtenerRanking()
	if k > len(ranking) {
		k = len(ranking)
	}

	camino := biblioteca.CaminoMinimoAObjetivos(algopoli.grafo, agentes, ranking[:k])
	if camino == nil {
		fmt.Println(_SEGUIMIENTO_IMPOSIBLE)
		return
	}
	fmt.Println(strings.Join(camino, _SEPARADOR_CAMINO))
}

/*4*/
func (algopoli *algoPoli) comunidades(parametros []string) {
	if len(parametros) != 1 {
		return
	}

	minimo, err := strconv.Atoi(parametros[0])
	if err != nil || minimo < 0 {
		return
	}

	if algopoli.comunidadesCalculadas == nil {
		algopoli.comunidadesCalculadas = biblioteca.Comunidades(algopoli.grafo)
	}

	numero := 1
	for _, comunidad := range algopoli.comunidadesCalculadas {
		if len(comunidad) < minimo {
			continue
		}

		fmt.Printf("Comunidad %d: %s\n", numero, strings.Join(comunidad, _SEPARADOR_LISTA))
		numero++
	}
}

/*5*/
func (algopoli *algoPoli) divulgar(parametros []string) {
	if len(parametros) != _MIN_PARAMETROS {
		return
	}

	n, err := strconv.Atoi(parametros[1])
	if err != nil || n < 0 {
		return
	}

	alcanzados := biblioteca.VerticesHastaDistancia(algopoli.grafo, parametros[0], n)
	fmt.Println(strings.Join(alcanzados, _SEPARADOR_LISTA))
}

/*6*/
func (algopoli *algoPoli) divulgarCiclo(parametros []string) {
	if len(parametros) != 1 {
		return
	}

	ciclo := biblioteca.CicloCamino(algopoli.grafo, parametros[0])
	if ciclo == nil {
		fmt.Println(_NO_SE_ENCONTRO)
		return
	}

	fmt.Println(strings.Join(ciclo, _SEPARADOR_CAMINO))
}

/*7*/
func (algopoli *algoPoli) cfc() {
	if algopoli.cfcs == nil {
		algopoli.cfcs = biblioteca.CFC(algopoli.grafo)
	}

	i := 1
	for _, cfc := range algopoli.cfcs {
		fmt.Printf("CFC %d: %s\n", i, strings.Join(cfc, _SEPARADOR_LISTA))
		i++
	}
}
