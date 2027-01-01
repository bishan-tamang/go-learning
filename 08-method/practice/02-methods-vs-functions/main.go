package main

import "fmt"

// Exercise 1 — Function to method conversion
// Given the following code:

type Circle struct {
	Radius float64
}

func Area(c Circle) float64 {
	return 3.14159 * c.Radius * c.Radius
}

// Your tasks:
// - Convert Area() into a method.
// - Keep the original function.
// - Create a circle with radius 5.
// - Call both the function and the method.
// - Compare their results.

func (c Circle) Area() float64 {
	return 3.14159 * c.Radius * c.Radius
}

// Exercise 2 — Methods with parameters
// Create a Product struct.
// Field	Type
// Name		string
// Price	int
type Product struct {
	Name  string
	Price int
}

// Implement two methods.
func (p Product) DiscountPrice(discount int) int {
	return p.Price - discount
}

func (p Product) FinalPrice(discount int, deliveryFee int) int {
	discountPrice := p.DiscountPrice(discount)

	return discountPrice + deliveryFee
}

// Exercise 3 — Same method name, different types
// Create two structs.
// FullTimeEmployee
type FullTimeEmployee struct {
	Name          string
	MonthlySalary int
}

// PartTimeEmployee
type PartTimeEmployee struct {
	Name       string
	HourlyRate int
	Hours      int
}

// Implement a method with the same name on both types.
func (ft FullTimeEmployee) Salary() int {
	return ft.MonthlySalary
}

func (pt PartTimeEmployee) Salary() int {
	return pt.HourlyRate * pt.Hours
}

func main() {
	// Exercise 1
	circle := Circle{
		Radius: 5,
	}

	functionArea := Area(circle)
	methodArea := circle.Area()

	fmt.Printf("Function: %.2f\n", functionArea)
	fmt.Printf("Method: %.2f\n", methodArea)

	if functionArea == methodArea {
		fmt.Println("Both results are equal.")
	}

	// Exercise 2
	product := Product{
		Name:  "Laptop",
		Price: 100000,
	}

	fmt.Printf("\nOriginal Price: %d\n", product.Price)
	fmt.Printf("Discounted Price: %d\n", product.DiscountPrice(10000))
	fmt.Printf("Final Price: %d\n", product.FinalPrice(10000, 500))

	// Exercise 3
	fullTimeEmployee := FullTimeEmployee{
		Name:          "Bishan",
		MonthlySalary: 50000,
	}

	partTimeEmployee := PartTimeEmployee{
		Name:       "Hari",
		HourlyRate: 100,
		Hours:      8,
	}

	fmt.Printf("Full-time employee salary: %d\n",
		fullTimeEmployee.Salary())

	fmt.Printf("Part-time employee salary: %d\n",
		partTimeEmployee.Salary())
}
