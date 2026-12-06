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

func main() {
	withoutStruct()
	withStruct()
}
