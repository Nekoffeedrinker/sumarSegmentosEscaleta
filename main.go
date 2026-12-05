package main

import (
	"fmt"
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
	entrada := []int{
		16, 22, 52,
		10, 18, 35, 22, 48, 60, 14, 27, 33, 90, 8, 40,
		45, 75, 600, 900, 540, 1200, 780, 240,
		// 86400,
	}

	var suma Tiempo
	for _, v := range entrada {
		suma.segundo += v
		suma = CorregirTiempo(suma)
	}

	fmt.Println("El tiempo total es:", ImprimirTiempo(suma))
}
