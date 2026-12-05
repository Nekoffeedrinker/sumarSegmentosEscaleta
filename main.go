package main

import (
	"fmt"
	"io"
)

type Tiempo struct {
	hora    int
	minuto  int
	segundo int
}

func CorregirTiempo(entrada Tiempo) Tiempo {
	if entrada.segundo >= 60 {
		entrada.minuto += entrada.segundo / 60
		entrada.segundo = entrada.segundo % 60
	}
	if entrada.minuto >= 60 {
		entrada.hora += entrada.minuto / 60
		entrada.minuto = entrada.minuto % 60
	}
	return entrada
}

func SumarTiempo(a, b Tiempo) Tiempo {
	resultado := Tiempo{
		hora:    a.hora + b.hora,
		minuto:  a.minuto + b.minuto,
		segundo: a.segundo + b.segundo,
	}
	return CorregirTiempo(resultado)
}

func ImprimirTiempo(impr Tiempo) string {
	if impr.hora > 0 {
		return fmt.Sprintf("%d:%02d:%02d", impr.hora, impr.minuto, impr.segundo)
	}

	if impr.minuto > 0 {
		return fmt.Sprintf("%d:%02d", impr.minuto, impr.segundo)
	}

	return fmt.Sprintf("%d", impr.segundo)
}

func main() {
	// entrada := []int{
	// 	16, 22, 52,
	// 	10, 18, 35, 22, 48, 60, 14, 27, 33, 90, 8, 40,
	// 	45, 75, 600, 900, 540, 1200, 780, 240,
	// 	// 86400,
	// }

	fmt.Println("---| Calculadora de Segmentos |---")
	fmt.Println("Escribe tu segmento en segundos enteros y presiona [Enter].")
	fmt.Println("Para calcular, pon '0'.")

	var entrada []int
	for {
		var calcular int
		_, error := fmt.Scan(&calcular)
		if error == io.EOF { // se cerró la entrada (Ctrl+D)
			fmt.Printf("\n Se cerro el programa. \n")
			return
		}
		if error != nil {
			fmt.Println("Eso no es un número entero, intenta de nuevo.")
			var descartar string
			fmt.Scanln(&descartar) // descarta lo que escribió mal
			continue
		}
		if calcular < 0 {
			fmt.Println("Usa un números mayores que 0.")
			continue
		}
		if calcular == 0 {
			if len(entrada) >= 2 {
				break
			} else if len(entrada) == 1 {
				fmt.Println("Ingresa al menos un segmento más.")
				continue
			} else {
				fmt.Println("Ingresa al menos dos segmentos.")
				continue
			}
		}
		entrada = append(entrada, calcular)
	}

	var segmentos []Tiempo
	for _, v := range entrada {
		t := Tiempo{segundo: v} // t.segundo = v
		t = CorregirTiempo(t)
		segmentos = append(segmentos, t)
	}

	acumulado := make([]Tiempo, len(segmentos))
	for i := range segmentos {
		if i < 1 {
			acumulado[i] = segmentos[i]
		} else {
			acumulado[i] = SumarTiempo(acumulado[i-1], segmentos[i])
		}
	}

	fmt.Println()
	fmt.Println("+-------------+----------+----------+")
	fmt.Println("|  Segmento   |  Tiempo  | T. acumu |")
	fmt.Println("+-------------+----------+----------+")
	for s := range segmentos {
		fmt.Printf("| Segmento %2d ", s+1)
		fmt.Printf("| %8s ", ImprimirTiempo(segmentos[s]))
		fmt.Printf("| %8s ", ImprimirTiempo(acumulado[s]))
		fmt.Printf("| \n")
	}
	fmt.Println("+-------------+----------+----------+")

	var suma Tiempo
	for _, v := range segmentos {
		suma = SumarTiempo(suma, v)
	}

	fmt.Println()
	fmt.Println("El tiempo total es:", ImprimirTiempo(suma))
}
