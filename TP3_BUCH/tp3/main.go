package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	TDAGrafo "tp3/grafo"
)

const _SEPARADOR_TSV = "\t"

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "Uso: ./algopoli <archivo.tsv>")
		os.Exit(1)
	}

	grafo := cargarGrafo(os.Args[1])
	if grafo == nil {
		fmt.Fprintln(os.Stderr, "Error al leer el archivo:", os.Args[1])
		os.Exit(1)
	}

	algopoli := &algoPoli{grafo: grafo}

	entrada := bufio.NewScanner(os.Stdin)
	for entrada.Scan() {
		algopoli.ejecutarComando(entrada.Text())
	}
}

func cargarGrafo(ruta string) (TDAGrafo.Grafo[string]) {
	archivo, err := os.Open(ruta)
	if err != nil {
		return nil
	}
	defer archivo.Close()

	grafo := TDAGrafo.CrearGrafo[string](true)
	scanner := bufio.NewScanner(archivo)

	for scanner.Scan() {
		campos := strings.Split(scanner.Text(), _SEPARADOR_TSV)
		if len(campos) != 2 {
			continue
		}

		v := campos[0]
		w := campos[1]

		grafo.AgregarVertice(v)
		grafo.AgregarVertice(w)
		grafo.AgregarArista(v, w, 1)
	}
	return grafo
}