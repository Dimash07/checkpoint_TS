package main

import (
	"checkpoint_TS/piscine" // Путь: название_модуля/папка
	"fmt"
)

func main() {
	fmt.Println(piscine.RectPerimeter(10, 2))
	fmt.Println(piscine.RectPerimeter(434343, 898989))
	fmt.Println(piscine.RectPerimeter(10, -2))
}
