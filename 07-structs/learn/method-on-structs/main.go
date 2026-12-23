package main

import "fmt"

// 9. Methods on structs
// 9.1 What is a Method in Go?
// A method is a function attached to a particular type.
// In Go, methods are commonly used with structs to define what an object can do.

// Normal function:
type Student struct {
	Name string
	Age  int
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
	// methodStudent.displayMethodStudent()

	// The method belongs to the MethodStudent type.
}
