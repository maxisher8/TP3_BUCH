package biblioteca

import (
	TDACola "TP3_BUCH/tp3/tdas/cola"
	TDADiccionario "TP3_BUCH/tp3/tdas/diccionario"
	TDAGrafo "TP3_BUCH/tp3/tdas/grafo"
	TDAPila "TP3_BUCH/tp3/tdas/pila"
	biblioteca "TP3_BUCH/tp3/biblioteca"
	"fmt"
)

/*1*/
func CaminoMinimo[K comparable](grafo TDAGrafo.Grafo[K], origen, destino K) {
	camino := CaminoMinimoOrigenDestino(grafo, origen, destino)
	if len(camino) == 0 {
		fmt.Println("Seguimiento Imposible")
	}
	for _, v := range camino {
		fmt.Printf("%v -> ", v)
	}
}

/*3*/
func