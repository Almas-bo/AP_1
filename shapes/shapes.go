package shapes

import (
	"fmt"
	"math"
)

// Shape is implemented by every figure that can report its area and perimeter (S1).
type Shape interface {
	Area() float64
	Perimeter() float64
}

// Rectangle has a width and a height (S2).
type Rectangle struct {
	Width, Height float64
}

// Area returns Width * Height.
func (r Rectangle) Area() float64 { return r.Width * r.Height }

// Perimeter returns 2 * (Width + Height).
func (r Rectangle) Perimeter() float64 { return 2 * (r.Width + r.Height) }

// Circle has a radius (S2).
type Circle struct {
	Radius float64
}

// Area returns pi * r^2.
func (c Circle) Area() float64 { return math.Pi * c.Radius * c.Radius }

// Perimeter returns 2 * pi * r.
func (c Circle) Perimeter() float64 { return 2 * math.Pi * c.Radius }

// Square has one side length (S2).
type Square struct {
	Side float64
}

// Area returns Side^2.
func (s Square) Area() float64 { return s.Side * s.Side }

// Perimeter returns 4 * Side.
func (s Square) Perimeter() float64 { return 4 * s.Side }

// Triangle has three side lengths (S2).
type Triangle struct {
	SideA, SideB, SideC float64
}

// Area uses Heron's formula: sqrt(p(p-a)(p-b)(p-c)), where p is half the perimeter.
func (t Triangle) Area() float64 {
	p := t.Perimeter() / 2
	return math.Sqrt(p * (p - t.SideA) * (p - t.SideB) * (p - t.SideC))
}

// Perimeter returns a + b + c.
func (t Triangle) Perimeter() float64 { return t.SideA + t.SideB + t.SideC }

// RunDemo stores one of each shape in a []Shape and prints them in a loop (S3).
func RunDemo() {
	shapeList := []Shape{
		Rectangle{Width: 3, Height: 4},
		Circle{Radius: 1},
		Square{Side: 2},
		Triangle{SideA: 3, SideB: 4, SideC: 5},
	}

	fmt.Println()
	fmt.Println("=== Shapes ===")
	for _, s := range shapeList {
		fmt.Printf("%-10s area: %6.2f  perimeter: %6.2f\n", typeName(s), s.Area(), s.Perimeter())
	}
}

// typeName returns the shape's type name using a type switch.
func typeName(s Shape) string {
	switch s.(type) {
	case Rectangle:
		return "Rectangle"
	case Circle:
		return "Circle"
	case Square:
		return "Square"
	case Triangle:
		return "Triangle"
	default:
		return "Unknown"
	}
}
