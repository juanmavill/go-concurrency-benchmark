# print_range.go

Programa en Go que imprime los números de un rango `[inicio, fin]` distribuyendo el trabajo entre N goroutines. El rango se reparte equitativamente y el sobrante se asigna a las primeras goroutines. Usa `sync.WaitGroup` para esperar a que todas terminen y reporta el tiempo total de ejecución.

## Compilación y ejecución

```bash
go build -o print_range.exe print_range.go
.\print_range.exe
```

O directamente:

```bash
go run print_range.go
```

El programa pide por entrada estándar:

1. Valor inicial
2. Valor final
3. Cantidad de goroutines

## Benchmark

Rango fijo **1 a 1.000.000**.
Equipo: Windows 11, Go 1.26.4.

> **Importante:** los tiempos dependen muchísimo de **dónde** va la salida. La consola de Windows es lentísima renderizando un millón de líneas. Por eso se reportan tres escenarios:

| Goroutines | Salida a consola (s) | Salida a archivo `> out.txt` (s) | Salida a `NUL` — sólo trabajo (s) |
|-----------:|---------------------:|---------------------------------:|----------------------------------:|
| 1          | 29.560               | 6.888                            | 0.699                             |
| 2          | 35.389               | 8.804                            | 0.852                             |
| 4          | 36.617               | 8.920                            | 0.993                             |
| 8          | 35.239               | 8.951                            | 1.127                             |
| 16         | 37.352               | 9.191                            | 1.282                             |
| 32         | 35.687               | 9.082                            | 1.213                             |
| 64         | —                    | 8.879                            | 1.112                             |

(Los valores de la columna "consola" son mediciones reales en terminal interactivo. Los tiempos a `NUL` incluyen el arranque del proceso. 64 goroutines no se midió en consola.)

### Observaciones

- Aumentar el número de goroutines **no mejora** el tiempo, y de hecho lo empeora ligeramente.
- La causa es que `fmt.Printf` toma un lock interno sobre `os.Stdout` para que cada `Write` sea atómico, así que las goroutines quedan serializadas al imprimir. La carga es **I/O-bound**, no CPU-bound.
- Cuando la salida va a la consola el cuello de botella es el **renderizado del terminal**, lo que explica la enorme diferencia con la salida a archivo (≈4×) y con `NUL` (≈30×).
- Para ver beneficio del paralelismo, el trabajo de cada goroutine debería ser cómputo real, no `fmt.Printf`.
