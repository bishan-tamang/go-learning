package main

import "fmt"

// Structs are one of the most important Go concepts for backend development. You use them to represent real-world entities such as users, products, order,
// payments, API requests and database records.

// 1. What is struct?
// A struct is a user-defined data type that groups multiple related pieces of information into a single unit.

// Imagine storing a user's information. You need a name, email, age, and whether the account is active.
// Without a struct, you might use separate variable;
func withoutStruct() {
	name := "Ram"
	email := "ram@example.com"
	age := 25
	active := true

	fmt.Println(name, email, age, active)
}

// This works for one user, but imagine managing 100 students. Managing separate variables become difficult.
// A struct solves this problem by grouping related infromation together.

// A struct groups the related information together.
type User struct {
	Name   string
	Email  string
	Age    int
	Active bool
}

func withStruct() {
	// Now you can represent a complete user as one value.

	var user User

	user.Name = "Ram"
	user.Email = "ram@emaple.con"
	user.Age = 25
	user.Active = true

	// Access individual fields using dot notation:
	fmt.Println(user.Name)   // Ram
	fmt.Println(user.Email)  // ram@example.com
	fmt.Println(user.Age)    // 25
	fmt.Println(user.Active) // true
}

// Understand it step by step
// Step 1: Define the struct
// type User struct {
// 	Name   string
// 	Email  string
// 	Age    int
// 	Active bool
// }

// Let's break it down:
// Code			Meaning
// type			Creates a new type
// User			Name of our struct
// struct 		Tells Go we're defining a struct
// Name			A field that store a name
// Email		A field that store an email
// Age			A field that store an age
// Active		A field that store a boolean

// Step 2: Create a struct variable
// var user User
// Here:
// . user is the variable name.
// . User is the struct type.

// Step 3: Assign value to fields
// user.Name = "Ram"
// user.Email = "ram@example.com"
// user.Age = 25
// user.Active = true

// The dot(.) operator allows us to access struct fields.
// For example:
// user.Name
// user.Email
// user.Age
// user.Active

// Rememeber: A struct is like a container, and its fields are the individual pieces of infromation inside it.
// Real-world usage: Structs are the foundation for modeling users, products, orders, API payloads, and database records in Go.

// 2. Creating structs - the three method you need
// Method A: Struct literal with name fields
// This is the most you'll use most often.
// Syntax:
// variable := StructName {
// 	FieldName: value,
// 	FieldName: Value,
// }

// Example:
type Person struct {
	Name string
	Age  int
	City string
}

func structLiteral() {
	person1 := Person{
		Name: "Bishan",
		Age:  22,
		City: "Lalitpur",
	}

	fmt.Println(person1.Name)
	fmt.Println(person1.Age)
	fmt.Println(person1.City)
}

// Output:
// Bishan
// 22
// Lalitpur

// How this work?
// person1 := Person{
// 	Name: "Bishan",
// 	Age: 22,
// 	City: "Lalitpur",
// }

// . person1 - Variable Name.
// . Person - Struct type.
// . {} - contains the field values.
// . Name: "Bishan" - Assign a value to the Name field.

// Why use this method?
// . Create and initializes s struct in one step.
// . Easy to read.
// . You don't need to remember the order of field.
// . You can initialize only the fields you need; other fields get zero values.

// For example:
// person1 := Person{
// 	Name: " Bishan",
// }

// Here, Age become 0 and City becomes "".

// Method B: Zero-Value Struct
// This method creates an empty struct variable frist. You can assign values later.

// Syntax: var variable StructName

// For example:
func zeroValueStruct() {
	var person Person

	// Assign value later
	person.Name = "Bishan"
	person.Age = 22
	person.City = "Lalitpur"

	fmt.Println(person.Name)
	fmt.Println(person.Age)
	fmt.Println(person.City)
}

// What happens when you create this?
// var person Person

// Go automatically assigns zero values to all fields.
// Field			Zero Value
// Name				""
// Age				0
// City				""

// For example:
// var person Person

// fmt.Println(person.Name)	// ""
// fmt.Println(person.Age)	// 0
// fmt.Println(person.City)	// ""

// When should you use this?
// When you want to create a struct first and fill in its infromation later.

// Method C: Pointer Struct Literal
// This method creates a struct and give you a pointer to it.

// Syntax:
// variable := &StructName {
// 	FieldName: value,
// }

// For example with a pointer - Pointer struct literal
// Now look at this:
func pointerStructLiteral() {
	person := &Person{
		Name: "Bishan",
		Age:  22,
	}

	// Notice the & before Person.
	// What happens?
	// . Person{} creates a struct value.
	// . & gets the address of the struct.
	// . person stores a pointer to the struct.
	// . Its type is *Person.

	// You can check its type:
	fmt.Printf("%T\n", person)

	// Output: *main.Person

	// You can still modify and access its fields:
	person.Name = "Ram"
	person.Age = 25

	fmt.Println(person.Name)
	fmt.Println(person.Age)

	// Output:
	// Ram
	// 25

	// Why this work?
	// Go automatically allows you to access struct fields through a pointer.

	// These two statements are equivalent:
	// person.Age = 25

	// 		or

	// (*person).Age = 25
}

// The real difference: Passing structs to functions.
// This is where pointer become especially useful.
// Imagine you want a function to update a student's name.

// A. Without pointer
type Student struct {
	Name string
	Age  int
}

func updateName(student Student) {
	student.Name = "Ram"

	fmt.Println(student.Name) // Output: Ram
}

// B. With Pointer
type Students struct {
	Name string
	Age  int
}

func updateNames(students *Students) {
	students.Name = "Ram"
}

func main() {
	withoutStruct()
	withStruct()
	structLiteral()
	zeroValueStruct()
	pointerStructLiteral()

	student := Student{
		Name: "Bishan",
		Age:  22,
	}

	updateName(student)

	fmt.Println(student.Name) // Output: Bishan

	// Why?
	// When you pass student to the function, Go copied the struct.

	// The function changes its own copy, not the original.

	students := &Students{
		Name: "Bishan",
		Age:  22,
	}

	updateNames(students)

	fmt.Println(students.Name) // Output: Ram

	// Why?
	// The function receives a pointer to the original struct.
	// Therefore, it can modify the origianl struct.
}
