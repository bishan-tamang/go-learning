package main

import (
	"encoding/json"
	"fmt"
)

// Exercise 6: User JSON system
// Create a User struct with:

// Your tasks:
// 1. Add appropriate JSON tags.
// 2. Hide the password from JSON.
// 3. Use omitempty for optional fields.
// 4. Create at least two users.
// 5. Convert each user into JSON.
// 6. Receive JSON using json.Unmarshal().

// Goal: Understand how backend applications convert Go structs to JSON and JSON back into Go structs.
type User struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Age      int    `json:"age,omitempty"`
	Password string `json:"-"`
}

func main() {
	users := []User{
		{
			ID:       1,
			Name:     "Ram",
			Email:    "ram@example.com",
			Age:      21,
			Password: "rampassword",
		},
		{
			ID:       2,
			Name:     "Hari",
			Email:    "hari@example.com",
			Password: "haripassword",
		},
	}

	// Convert each user into JSON
	jsonData, err := json.Marshal(users)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("json.Marshal:", string(jsonData))

	// Receive JSON using json.Unmarshal().
	var receivedUsers []User

	if err := json.Unmarshal(jsonData, &receivedUsers); err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println(receivedUsers)
}
