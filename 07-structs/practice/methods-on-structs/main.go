package main

import "fmt"

// Exercise 1: Student Information
type Student struct {
	Name  string
	Age   int
	Marks float64
}

// Display student information.
func (s Student) displayInfo() {
	fmt.Println("------ Student Information ------")
	fmt.Printf("Name: %s\n", s.Name)
	fmt.Printf("Age: %d\n", s.Age)
	fmt.Printf("Marks: %.2f\n", s.Marks)
}

// Exercise 2: Rectangle Calculator
type Rectangle struct {
	Width  float64
	Height float64
}

// Calculate rectangle area.
func (r Rectangle) area() float64 {
	return r.Width * r.Height
}

// Calculate rectangle perimeter.
func (r Rectangle) perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

// Exercise 3: Product Discount
type Product struct {
	Name  string
	Price float64
}

// Calculate final price after discount.
func (p Product) calculateDiscount(discount float64) float64 {
	if discount < 0 || discount > 100 {
		return p.Price
	}

	return p.Price - (discount / 100 * p.Price)
}

// Exercise 4: Student Marks Management

// Check whether the student passed.
func (s Student) isPassed() bool {
	return s.Marks >= 40
}

// Update student marks using pointer receiver.
func (s *Student) updateMarks(newMarks float64) bool {
	if newMarks < 0 || newMarks > 100 {
		return false
	}

	s.Marks = newMarks
	return true
}

// Calculate student grade.
func (s Student) getGrade() string {
	if s.Marks < 0 || s.Marks > 100 {
		return "Invalid Marks"
	}

	if s.Marks >= 80 {
		return "A"
	} else if s.Marks >= 60 {
		return "B"
	} else if s.Marks >= 40 {
		return "C"
	}

	return "F"
}

func main() {

	// Exercise 1: Student Information
	student := Student{
		Name:  "Bishan",
		Age:   22,
		Marks: 89,
	}

	student.displayInfo()

	// Exercise 2: Rectangle Calculator
	rectangle := Rectangle{
		Width:  10,
		Height: 6,
	}

	fmt.Println("\n------ Rectangle Calculator ------")
	fmt.Println("Area:", rectangle.area())
	fmt.Println("Perimeter:", rectangle.perimeter())

	// Exercise 3: Product Discount
	product := Product{
		Name:  "Laptop",
		Price: 499,
	}

	fmt.Println("\n------ Product Discount ------")
	fmt.Println("Product:", product.Name)
	fmt.Printf("Original Price: %.2f\n", product.Price)
	fmt.Printf("Final Price: %.2f\n", product.calculateDiscount(15))

	// Exercise 4: Student Marks Management
	fmt.Println("\n------ Student Marks Management ------")

	students := Student{
		Name:  "Ram",
		Age:   21,
		Marks: 39,
	}

	students.displayInfo()

	if students.isPassed() {
		fmt.Println("Student Passed.")
	} else {
		fmt.Println("Student Failed.")
	}

	fmt.Println("\nBefore Updating Marks:", students.Marks)

	// Update marks.
	if students.updateMarks(89) {
		fmt.Println("Marks updated successfully.")
	} else {
		fmt.Println("Invalid marks.")
	}

	fmt.Println("After Updating Marks:", students.Marks)

	// Display updated grade.
	fmt.Println("Grade:", students.getGrade())
}
