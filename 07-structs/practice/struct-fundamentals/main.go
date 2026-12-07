package main

import "fmt"

// Exercise 1: Student Information
type Student struct {
	Name     string
	Age      int
	Grade    string
	IsPassed bool
}

func exercise1() {
	// Create a student using a named struct literal.
	student := Student{
		Name:     "Bishan",
		Age:      22,
		Grade:    "A",
		IsPassed: true,
	}

	// Print all fields.
	fmt.Println(student.Name)
	fmt.Println(student.Age)
	fmt.Println(student.Grade)
	fmt.Println(student.IsPassed)

	// Change the student's grade.
	student.Grade = "A+"

	// Print the updated information.
	fmt.Println(student.Grade)
}

// Exercise 2: Product Management
type Product struct {
	ID    int
	Name  string
	Price float64
	Stock int
}

func exercise2() {
	// Create three products.
	product1 := Product{
		ID:    1,
		Name:  "Laptop",
		Price: 200.99,
		Stock: 10,
	}

	product2 := Product{
		ID:    2,
		Name:  "Mouse",
		Price: 9.99,
		Stock: 25,
	}

	product3 := Product{
		ID:    3,
		Name:  "Keyboard",
		Price: 49.99,
		Stock: 15,
	}

	// Print their information.
	fmt.Println(product1.ID, ",", product1.Name, ",", product1.Price, ",", product1.Stock)
	fmt.Println(product2.ID, ",", product2.Name, ",", product2.Price, ",", product2.Stock)
	fmt.Println(product3.ID, ",", product3.Name, ",", product3.Price, ",", product3.Stock)

	// Update the stock of one product.
	product1.Stock = 50

	// Calculate and print the total inventory value of that product (Price × Stock).
	totalInventoryValue := product1.Price * float64(product1.Stock)

	fmt.Println("Total Inventory value: ", totalInventoryValue)
}

// Exercise 3: Zero-Value Employee
type Employee struct {
	Name       string
	Department string
	Salary     float64
	IsActive   bool
}

func exercise3() {
	// Declare an empty employee using var.
	var employee Employee

	// Print all zero values.
	fmt.Println(employee.Name)
	fmt.Println(employee.Department)
	fmt.Println(employee.Salary)
	fmt.Println(employee.IsActive)

	// Assign values afterward.
	employee.Name = "Bishan"
	employee.Department = "Tech"
	employee.Salary = 100.99
	employee.IsActive = true

	// Print the updated employee.
	fmt.Println(employee.Name)
	fmt.Println(employee.Department)
	fmt.Println(employee.Salary)
	fmt.Println(employee.IsActive)
}

func main() {
	exercise1()
	exercise2()
	exercise3()
}
