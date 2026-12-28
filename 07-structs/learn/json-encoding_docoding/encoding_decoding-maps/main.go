package main

import (
	"encoding/json"
	"fmt"
)

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Age   int    `json:"age"`
}

func main() {
	// You can also convert Go maps into JSON
	user := map[string]any{
		"id":    1,
		"name":  "Bishan",
		"email": "bishan@example.com",
		"age":   22,
	}

	jsonData, err := json.Marshal(user)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(string(jsonData))

	// Output:
	// {"email":"bishan@example.com","id":1,"name":"Bishan", "age":22}

	// Here, any is an alias for interface{}. It allows a map value to hold different types.

	// You can also decode JSON into a map:
	var users map[string]any

	if err := json.Unmarshal(jsonData, &users); err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(users["name"])
	fmt.Println(users["email"])
	fmt.Println(users["age"])

	// Important: When decoding JSON into map[string]any, JSON numbers are normally decoded as float64, not int.
}
