package main

import "fmt"

// 9. Methods on structs
// 9.1 What is a Method in Go?
// A method is a function attached to a particular type.
// In Go, methods are commonly used with structs to define what an object can do.

// Normal function:
type Student struct {
	Name  string
	Age   int
	Marks float64
}

func displayStudent(student Student) {
	fmt.Println(student.Name, student.Age)
}

// Now, the same functionality using a method.
func (s Student) displayMethodStudent() {
	fmt.Println(s.Name, s.Age)
}

// Method syntax
// func (receiver ReceiverType) methodName(parameters) returnType {
// 	// method body
// }

// Let's understand each part:
// func (s Student) displayMethodStudent() {
// 	fmt.Println(s.Name, s.Age)
// }

// Part						Meaning
// func						Declares a function or method
// (s Student)				Receiver
// s						Receiver variable
// Student					Receiver type
// displayMethodStudent 	Method name
// ()						Parameters
// {}						Method body

// Important: The receiver connects the method to the Student struct.

// 9.2 Value Receiver
// A value receiver receives a capy of the struct.

// Example:
func (s Student) displayInfo() {
	fmt.Println("Name:", s.Name)
	fmt.Println("Age:", s.Age)

	// Output:
	// Name: Bishan
	// Age: 22
}

// Here:
// func (s Student) displayInfo()

// Go passess a copy of student to the method.
// Think of it like this:
// student												s inside method
// . Name: Bishan		-> Copy passed to method		. Name: Bishan
// . Age: 22											. Age: 22

// Chaning s.Age inside this method doesn't change the original struct.

func (s Student) updateAge() {
	s.Age = 21
	fmt.Println("Chanage age: ", s.Age)
}

// 9.3 Pointer Receiver
// A pointer receiver allows a method to modify the original struct.
// This is one of the most important concepts in Go methods.
// Example:
func (s *Student) updateAges(newAges int) {
	s.Age = newAges

	// Output: 	25
}

// Notice:
// func (s *Student) updateMarks(newAges int)

// The *Student means the receivr is a pointer to a Student.
// That means the method can modify the original struct.

// Visaul explanation
// Before calling the method
// student												Original student updated
// . Name: Bishan				-> updateAges(25)		// . Name: Bishan
// . Ages: 22											// . Age: 25

// Value receiver vs Pointer receiver
// Value receiver						Pointer receiver
// (s Student)							(s *Student)
// Receives a copy						Receives a pointer
// Does not modify original sturct		Can modify original struct
// Good for read-only method			Good for modifying methods.

// Remember this simple rule.
// . Use value receivers when you only need to read data and the struct is reasonably small.
// . Use pointer receivers when you need to modify the struct.
// . Be consistent with receiver types accross methods of the same struct.

// 9.4 Methods with	Parameters and Retrun Values
// Methods can accept parameters and return value just like normal functionas.

// Example:
type Product struct {
	Name  string
	Price float64
}

func (p Product) calculateDiscount(discount float64) float64 {
	return p.Price - (p.Price * discount / 100)
}

// Here:
// . p Product is the receiver.
// . discount float64 is the parameter.
// . float64 after the paranthesses is the return type.

// 9.5 Multiple Methods on Struct
// You can define multiple methods for the same struct.
// This is extermely  common in real-world applications.

// Example:
type Students struct {
	ID    int
	Name  string
	Marks float64
}

// Display student infromation
func (s Students) displayStudentInfo() {
	fmt.Printf("\nID: %d | Name: %s | Marks: %.2f\n", s.ID, s.Name, s.Marks)
}

// Check wheather the student passed.
func (s Students) isPassed() bool {
	return s.Marks >= 40
}

// Update student marks.
func (s *Students) updateMark(marks float64) {
	s.Marks = marks
}

// Output:
// ID: 101 | Name: Bishan | Marks: 85.00
// Passed: true
// ID: 101 | Name: Bishan | Marks: 95.00

// Notice how each method has a seperate resonsibility:
// . displayStudentInfo() -> Display infromation.
// . isPassed() -> Checks students status.
// . updateMark() -> Updates students marks.

// This makes your code easier to organize and maintain.

// 9.6 Calling One method from Another method.
// A method can call another method belonging to the same struct.

// Example:
type Rectangle struct {
	Width  float64
	Height float64
}

func (r Rectangle) area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) displayArea() {
	fmt.Println("Area: ", r.area())
}

// Output: Area: 50

// Here:
// fmt.Println("Area: ", r.area())

// The displayArea() method calls the area() method using the same receiver.
// This is useful for avoiding duplicate logic.

// 9.7 Important Rules to Remember
// Rule								 	Exaplanation
// Methods have receivers				A receiver connects a method to a type
// Methods can have parameters			Just like normal function
// Methods can retrun values			Including mutltiple values
// Value receiver						Work with copies
// Pointer receiver						Can modify oriiginal values
// Mutltiple methods					One struct can have many methods
// 	Method calls						Use variable.methodName()

// One more important distinction: Methods are not limited to structs. Go allows methods an other defined types too, provided receiver type is
// defined in the same package.

func main() {
	student := Student{
		Name: "Bishan",
		Age:  22,
	}
	displayStudent(student)
	student.displayMethodStudent()

	// Notice the difference:
	// Normal function
	// displayStudent(methodStudent)

	// Method
	// student.displayMethodStudent()

	// The method belongs to the MethodStudent type.

	student.displayInfo()
	student.updateAge()
	fmt.Println("After update: ", student.Age) // Output: 22
	// Why? Because we changed the copy, not the original.

	fmt.Println("Before pointer receiver Age: ", student.Age)
	student.updateAges(25)
	fmt.Println("After pointer receiver Age: ", student.Age)

	product := Product{
		Name:  "Laptop",
		Price: 1000,
	}

	finalPrice := product.calculateDiscount(10)
	fmt.Println("\nFinal Price: ", finalPrice)
	fmt.Printf("Product price: %.2f\n", product.Price)
	// Notice that the original product price remains 1000.

	students := Students{
		ID:    1,
		Name:  "Ram",
		Marks: 85,
	}

	students.displayStudentInfo()
	fmt.Println("Passed: ", students.isPassed())
	students.updateMark(95)
	students.displayStudentInfo()

	rectangle := Rectangle{
		Width:  10,
		Height: 5,
	}

	rectangle.area()
	rectangle.displayArea()
}
