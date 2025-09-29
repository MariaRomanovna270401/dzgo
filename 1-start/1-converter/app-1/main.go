package main

import "fmt"

func main() {
	const usdineur = 0.85
	const usdinrub = 83.07
	var convert float64 = usdinrub / usdineur
	fmt.Println("Курс EUR/RUB:", convert)
}
