// temperature.go
package temperature

import "fmt"

// Temperature хранит температуру в градусах Цельсия
type Temperature struct {
	celsius float64
}

const (
	absoluteZeroC = -273.15
)

// newTemperature создаёт температуру с ограничением на абсолютный ноль
func newTemperature(celsius float64) Temperature {
	if celsius < absoluteZeroC {
		celsius = absoluteZeroC
	}
	return Temperature{celsius: celsius}
}

// NewCelsius создаёт температуру из градусов Цельсия
func NewCelsius(c float64) Temperature {
	return newTemperature(c)
}

// NewFahrenheit создаёт температуру из градусов Фаренгейта
func NewFahrenheit(f float64) Temperature {
	c := (f - 32) * 5 / 9
	return newTemperature(c)
}

// NewKelvin создаёт температуру из кельвинов
func NewKelvin(k float64) Temperature {
	c := k - 273.15
	return newTemperature(c)
}

// Celsius возвращает температуру в градусах Цельсия
func (t Temperature) Celsius() float64 {
	return t.celsius
}

// Fahrenheit возвращает температуру в градусах Фаренгейта
func (t Temperature) Fahrenheit() float64 {
	return t.celsius*9/5 + 32
}

// Kelvin возвращает температуру в кельвинах
func (t Temperature) Kelvin() float64 {
	return t.celsius + 273.15
}

// String возвращает строку в формате "X.Y°C" с одним знаком после запятой
func (t Temperature) String() string {
	return fmt.Sprintf("%.1f°C", t.celsius)
}
