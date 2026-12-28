package main

import (
	"encoding/json"
	"fmt"
)

// 5. Encoding and decoding slices
// In real backend applications, you often work with multiple users, products, employees and orders.
// Let's see how to encode a slice of structs.

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func main() {
	users := []User{
		{
			ID:   1,
			Name: "Ram",
			Age:  22,
		},
		{
			ID:   2,
			Name: "Sita",
			Age:  23,
		},
		{
			ID:   3,
			Name: "Hari",
			Age:  24,
		},
	}

	jsonData, err := json.MarshalIndent(users, "", "    ")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println(string(jsonData))

	// Output:
	// 	[
	//     {
	//         "id": 1,
	//         "name": "Ram",
	//         "age": 22
	//     },
	//     {
	//         "id": 2,
	//         "name": "Sita",
	//         "age": 23
	//     },
	//     {
	//         "id": 3,
	//         "name": "Hari",
	//         "age": 24
	//     }
	// ]

	// What is json.MarshalIndent()?
	// You have already seen:
	// json.Marshal(user)

	// Now:
	// json.MarshalIndent(user, "", " ")

	// It produces formatted, readable JSON.
	// Function						Purpose
	// json.Marshal()				compact JSON
	// json.MarshalIndent()			Formatted JSON

	// You can also decode a JSON array into a slice:
	var receiveUsers []User

	if err := json.Unmarshal(jsonData, &receiveUsers); err != nil {
		fmt.Println("Error:", err)
		return
	}

	for _, user := range receiveUsers {
		fmt.Println(user.Name, user.Age)
	}
}
