package main

import (
	"fmt"
	"sync"
	"time"
)

func imprimirRango(id, desde, hasta int, wg *sync.WaitGroup) {
	defer wg.Done()
	for num := desde; num <= hasta; num++ {
		fmt.Printf("[Goroutine %d] -> %d\n", id, num)
	}
}

func main() {
	var inicio, fin, numHilos int

	fmt.Print("Valor inicial: ")
	fmt.Scan(&inicio)

	fmt.Print("Valor final: ")
	fmt.Scan(&fin)

	fmt.Print("Cantidad de hilos: ")
	fmt.Scan(&numHilos)

	if inicio > fin {
		fmt.Println("Error: el valor inicial no puede ser mayor que el valor final.")
		return
	}

	if numHilos <= 0 {
		fmt.Println("Error: la cantidad de hilos debe ser mayor a 0.")
		return
	}

	total := fin - inicio + 1
	tamanoBloque := total / numHilos
	sobrante := total % numHilos

	var wg sync.WaitGroup
	cursor := inicio
	tiempoInicio := time.Now()

	for i := 0; i < numHilos; i++ {
		// Distribuir el sobrante entre los primeros hilos
		extras := 0
		if i < sobrante {
			extras = 1
		}
		desde := cursor
		hasta := cursor + tamanoBloque + extras - 1
		cursor = hasta + 1

		wg.Add(1)
		go imprimirRango(i+1, desde, hasta, &wg)
	}

	// Esperar a que todas las goroutines terminen
	wg.Wait()
	elapsed := time.Since(tiempoInicio)
	fmt.Println("\nTodas las goroutines han terminado.")
	fmt.Printf("Tiempo total: %.6f segundos\n", elapsed.Seconds())
}
