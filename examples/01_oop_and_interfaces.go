package main

import (
	"fmt"
	"math"
)

// В Go нет классов и наследования в стиле Java/C++.
// Обычно "ООП" строится на: struct + методы + композиция + интерфейсы.

type User struct {
	ID   int
	Name string
}

func (u User) String() string {
	return fmt.Sprintf("User{ID=%d, Name=%q}", u.ID, u.Name)
}

// Композиция (встраивание): Admin "имеет" User, а не "наследует" его.
type Admin struct {
	User
	Permission string
}

func (a Admin) String() string {
	return fmt.Sprintf("Admin{%s, Permission=%q}", a.User.String(), a.Permission)
}

// Интерфейс задаёт поведение.
type Shape interface {
	Area() float64
}

type Circle struct{ R float64 }

func (c Circle) Area() float64 { return math.Pi * c.R * c.R }

type Rect struct{ W, H float64 }

func (r Rect) Area() float64 { return r.W * r.H }

func PrintArea(s Shape) {
	fmt.Printf("area=%.2f\n", s.Area())
}

func main() {
	u := User{ID: 1, Name: "Vlad"}
	a := Admin{User: User{ID: 2, Name: "Root"}, Permission: "all"}

	fmt.Println(u.String())
	fmt.Println(a.String())
	fmt.Println("admin embedded field access:", a.Name)

	PrintArea(Circle{R: 3})
	PrintArea(Rect{W: 4, H: 5})

	// any + type assertion
	var x any = Circle{R: 2}
	if c, ok := x.(Circle); ok {
		fmt.Println("type assertion ok, circle radius:", c.R)
	}
}

