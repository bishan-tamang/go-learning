package main

import (
	"encoding/json"
	"fmt"
)

// Exercise 1: User JSON
// Create a User struct with:
// - ID int
// - Name string
// - Email string
// - Age int
type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Age   int    `json:"age"`
}

// Exercise 2: omitempty
// Create a Product struct with:
// - ID int
// - Name string
// - Description string
// - Price float64

// Use omitempty for Description. Create a product without a description and check the JSON output.
type Product struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description,omitempty"`
	Price       float64 `json:"price"`
}

// Exercise 3: Ignore a field
// Create an Employee struct with:
// - ID int
// - Name string
// - Salary float64
// - Password string

// Use the appropriate tag to prevent the password from appearing in JSON.
type Employee struct {
	ID       int     `json:"id"`
	Name     string  `json:"name"`
	Salary   float64 `json:"salary"`
	Password string  `json:"-"`
}

func main() {
	// Add JSON tags using lowercase names. Create a user and print its JSON using json.Marshal().
	user := User{
		ID:    1,
		Name:  "Bishan",
		Email: "bishan@example.com",
		Age:   22,
	}

	if jsonData, err := json.Marshal(user); err != nil {
		fmt.Println("Error: ", err)
		return
	} else {
		fmt.Println(string(jsonData))
	}

	// Exercise 2
	product := Product{
		ID:    101,
		Name:  "Laptop",
		Price: 499.99,
	}

	if jsonData, err := json.Marshal(product); err != nil {
		fmt.Println("Error: ", err)
		return
	} else {
		fmt.Println(string(jsonData))
	}

	// Exercise 3
	employee := Employee{
		Name:     "Bishan",
		Password: "password",
	}

	if jsonData, err := json.Marshal(employee); err != nil {
		fmt.Println("Error: ", err)
		return
	} else {
		fmt.Println(string(jsonData))
	}
}
