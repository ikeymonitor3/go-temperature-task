// main.go
package main

import (
	"fmt"

	"github.com/ikeymonitor3/go-temperature-task/temperature"
)

func main() {
	t1 := temperature.NewCelsius(25.0)
	fmt.Println(t1)                                      // 25.0°C
	fmt.Printf("В Фаренгейтах: %.1f\n", t1.Fahrenheit()) // 77.0

	t2 := temperature.NewFahrenheit(98.6)
	fmt.Println(t2) // 37.0°C

	t3 := temperature.NewKelvin(0)
	fmt.Println(t3) // -273.1°C

	t4 := temperature.NewCelsius(-300)
	fmt.Println(t4) // -273.1°C (абсолютный ноль)
}
