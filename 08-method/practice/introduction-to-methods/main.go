package main

import "fmt"

// Exercise 1 — Student introduction
// Create a struct named Student with the following fields.
// Field	Type
// Name		string
// Age		int
// Course	string
type Student struct {
	Name   string
	Age    int
	Course string
}

// Create a method named introduce() that prints the student's information.
func (s Student) Introduce() {
	fmt.Printf("My name is %s.\n", s.Name)
	fmt.Printf("I am %d years old.\n", s.Age)
	fmt.Printf("I am studying %s.\n", s.Course)
}

// Exercise 2 — Rectangle calculator
// Create a Rectangle struct with two fields.
// - Width
// - Height
type Rectangle struct {
	Width  int
	Height int
}

// Implement two methods.
// Both methods should return an integer.
// Area()
func (r Rectangle) area() int {
	return r.Width * r.Height
}

// Perimeter()
func (r Rectangle) perimeter() int {
	return 2 * (r.Width + r.Height)
}

// Exercise 3 — Employee salary
// Create an Employee struct.
// Field			Type
// Name				string
// MonthlySalary	int
// Bonus			int
type Employee struct {
	Name          string
	MonthlySalary int
	Bonus         int
}

// Implement two methods.
// - AnnualSalary() — returns the yearly salary.
// - TotalIncome() — returns the yearly salary including the annual bonus.4
// Challenge: Can you call one method from another to avoid repeating the salary calculation?
func (e Employee) annualSalaryWithBonus() (int, int) {
	annualSalary := 12 * e.MonthlySalary
	totalIncome := annualSalary + e.Bonus

	return annualSalary, totalIncome
}

func main() {
	// Exercise 1
	student := Student{
		Name:   "Bishan",
		Age:    22,
		Course: "IT",
	}

	student.Introduce()

	// Exercise 2
	rectangle := Rectangle{
		Width:  10,
		Height: 5,
	}

	fmt.Printf("\nArea of rectangle: %d\n", rectangle.area())
	fmt.Printf("Perimeter of rectangle: %d\n", rectangle.perimeter())

	// Exercise 3
	employee := Employee{
		Name:          "Bishan",
		MonthlySalary: 50000,
		Bonus:         20000,
	}

	annualSalary, totalIncome := employee.annualSalaryWithBonus()

	fmt.Printf("\nEmployee: %s\n", employee.Name)
	fmt.Printf("Annual Salary: %d\n", annualSalary)
	fmt.Printf("Total Income: %d\n", totalIncome)
}
