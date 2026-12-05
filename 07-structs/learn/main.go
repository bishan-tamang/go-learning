package main

import "fmt"

// Structs are one of the most important Go concepts for backend development. You use them to represent real-world entities such as users, products, order,
// payments, API requests and database records.

// 1. What is struct?
// A struct is a custom type that groups related fields into one value.

// Imagine storing a user's information. You need a name, email, age, and whether the account is active.
// Without a struct, you might use separate variable;
func withoutStruct() {
	name := "Ram"
	email := "ram@example.com"
	age := 25
	active := true

	fmt.Println(name, email, age, active)
}

// This works for one user, but it becomes difficult to manage many users.

// A struct groups the related information together.
func withStruct() {
	type User struct {
		Name   string
		Email  string
		Age    int
		Active bool
	}

	// Now you can represent a complete user as one value.

	user := User{
		Name:   "Ram",
		Email:  "ram@example.com",
		Age:    25,
		Active: true,
	}

	// Access individual fields using dot notation:
	fmt.Println(user.Name)   // Ram
	fmt.Println(user.Email)  // ram@example.com
	fmt.Println(user.Age)    // 25
	fmt.Println(user.Active) // true
}

// Visual the struct
// User
// Name						Ram
// Email					ram@example.com
// Age						25
// Active					true

// One User value holds multiple related fields, each with its own type.

// Understand the syntax
// type User struct {
// 	Name string
// 	Age  int
// }

// . type declares a new type.
// . User is the type's name.
// . struct introduces a group of fields.
// . Name string declares a string field.
// . Age int declares an integer field.

// Real-world usage: Structs are the foundation for modeling users, products, orders, API payloads, and database records in Go.

func main() {
	withoutStruct()
	withStruct()
}
