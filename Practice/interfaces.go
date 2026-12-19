package practice

import "math"

//interface of two methods
//Each method s
type Shape interface {
	Area() float64
	Perimeter() float64
}

type Rectangle struct {
	Width, Height float64
}

type Circle struct {
	Radius float64
}

func (rect Rectangle) Area() float64 {
	return rect.Height * rect.Width
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (rect Rectangle) Perimeter() float64 {
	return (rect.Height + rect.Width) * 2
}

func (c Circle) Perimeter() float64 {
	return math.Pi * c.Radius * 2
}

func CalculateArea(s Shape) float64 {
	return s.Area()
}
func CalculatePerimeter(s Shape) float64 {
	return s.Perimeter()
}
