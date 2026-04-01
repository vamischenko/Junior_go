package main

import (
	"fmt"
	"strings"
)

func stringsDemo() {
	s := "привет"

	fmt.Println("== strings ==")
	fmt.Println("s:", s)
	fmt.Println("len(s) bytes:", len(s))
	fmt.Println("bytes:", []byte(s))

	runes := []rune(s)
	fmt.Println("len(s) runes:", len(runes))
	fmt.Println("runes:", runes)

	for i, r := range s {
		fmt.Printf("range i=%d r=%c\n", i, r)
	}

	// "Копирование" строки: присваивание копирует только заголовок.
	t := s
	fmt.Println("t := s ->", t)

	// Явно создать новый backing store можно через Clone.
	u := strings.Clone(s)
	fmt.Println("strings.Clone(s) ->", u)
}

func slicesDemo() {
	fmt.Println("\n== slices ==")

	a := [5]int{10, 20, 30, 40, 50}
	s := a[1:4]

	fmt.Println("array a:", a)
	fmt.Println("slice s:", s, "len:", len(s), "cap:", cap(s))

	s[0] = 999
	fmt.Println("after s[0]=999 array a:", a)

	x := make([]int, 0, 2)
	fmt.Println("x init:", x, "len:", len(x), "cap:", cap(x))

	x = append(x, 1, 2)
	fmt.Println("x after append 1,2:", x, "len:", len(x), "cap:", cap(x))

	y := append(x, 3) // может перевыделить память
	fmt.Println("x:", x, "len:", len(x), "cap:", cap(x))
	fmt.Println("y:", y, "len:", len(y), "cap:", cap(y))
}

func intsDemo() {
	fmt.Println("\n== int32/int64 ==")
	var a int32 = 10
	var b int64 = 20

	sum := int64(a) + b
	fmt.Println("sum:", sum)

	var x int = 5
	fmt.Printf("type of int: %T, value=%d\n", x, x)
}

func mapsDemo() {
	fmt.Println("\n== map ==")
	m := map[string]int{
		"alice": 10,
		"bob":   20,
	}

	m["carol"] = 30
	fmt.Println("m:", m)

	v := m["unknown"]
	fmt.Println(`m["unknown"] ->`, v)

	if v, ok := m["alice"]; ok {
		fmt.Println(`m["alice"] ->`, v, "ok:", ok)
	}

	delete(m, "bob")
	fmt.Println("after delete bob:", m)
}

func main() {
	stringsDemo()
	slicesDemo()
	intsDemo()
	mapsDemo()
}

