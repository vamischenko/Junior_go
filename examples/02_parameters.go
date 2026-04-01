package main

import "fmt"

// В Go аргументы функций передаются "по значению":
// копируется значение (для slice/map/channel/function/interface копируется "заголовок/дескриптор").
// Для изменения исходных данных обычно используют указатель или изменяемые структуры (slice/map).

type Counter struct {
	N int
}

func (c Counter) IncByValue() { // работает с копией
	c.N++
}

func (c *Counter) IncByPtr() { // меняет исходный объект
	c.N++
}

func addOneValue(x int) { x++ }
func addOnePtr(x *int)  { (*x)++ }

func main() {
	c := Counter{N: 0}
	c.IncByValue()
	fmt.Println("after IncByValue:", c.N) // 0

	c.IncByPtr()
	fmt.Println("after IncByPtr:", c.N) // 1

	a := 10
	addOneValue(a)
	fmt.Println("after addOneValue:", a) // 10

	addOnePtr(&a)
	fmt.Println("after addOnePtr:", a) // 11
}

