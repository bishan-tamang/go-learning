package main

import (
	"encoding/json"
	"fmt"
)

// 1. What are struct tags?
// Struct tags is extra information attached to a struct filed.
// It tells other Go packages how to handle that filed.

// For example:
// type User struct {
// 	Name  string `json:"name"`
// 	Email string `json:"email"`
// 	Age   int    `json:"age"`
// }

// Here:
// . Name, Email and Age are struct fields.
// . `json:"name"`, `json:"email"` and `json:"age"` are struct tags.
// . The json package uses these tags when  converting Go structs to JSON.

// Struct tags help Go connect these two name.

// 2. Why do we need struct tags?
// Imagine you have this struct:
type Student struct {
	Name  string
	Email string
	Age   int
}

// You want to send this user's infromation to a frontend application as JSON.
// Without struct tags, Go uses the field name:
// {
// 	"Name": "Bishan"
// 	"Email": "bishan@example.com"
// 	"Age": 22
// }

// But most APIs commonly use lowercase JSON keys:
// {
// 	"name": "Bishan"
// 	"email": "bishan@example.com"
// 	"age": 22
// }

// Struct tags let us control those JSON names.

// 3. Using JSON struct tags
// Let's see a complete example.
type User struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Age   int    `json:"age"`
}

// 4. Common JSON struct tag options.
// These are the most useful options to learn first.

// A. Rename a field
type Product struct {
	Name string `json:"name"`
}

// JSON output:
// {"name":"Laptop"}

// B. omitempty
// This is very useful.
// It tells Go:
// If the field has its zero value, don't include it in the JSON output.
type USers struct {
	Name  string `json:"name"`
	Email string `json:"email,omitempty"`
	Age   int    `json:"age,omitempty"`
}

// Example in main function.

// C. - (ignore a field)
// Sometimes you have information inside your Go struct that you don't want to expose in JSON.
// Use json: "-"
type User2 struct {
	Name     string `json:"name"`
	Password string `json:"-"`
}

// Example in main function.

// 5. JSON tags when receving data
// Struct tags whork in both direction
// . json.Marshal() - Go struct to JSON
// . json.Unmarshal() - JSON to GO struct

// 5.1 Sending data: Go struct -> JSON
// Imagine your backend sends this Go struct data to your frontend:
// You use json.Marshal().
type User3 struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Age   int    `json:"age"`
}

// 5.2 Receving data: JSON -> Go struct
// Imagine your frontend sends this JSON data to your Go backend:
// {
//     "name": "Ram",
//     "email": "ram@example.com",
//     "age": 25
// }

// Your Go backend needs to convert that JSON data into a Go struct.
// You use json.Unmarshal():
// Check below in main function:

// 6. Other useful struct tags
// Stuct tags aren't only for JSON. Differenct packages use them for different purpose.
// Tag		Common purpose
// json		JSON conversion
// db		Database column mapping
// validate	Input validation
// form		Form-data mapping
// xml		XML conversion

// For example:
// type User struct {
//     ID    int    `json:"id" db:"user_id"`
//     Name  string `json:"name" db:"full_name"`
//     Email string `json:"email" db:"email_address"`
// }

// Here, the same field has two tags:
// . json:"name" — JSON key.
// . db:"full_name" — database column name.

// Important: Adding a db or validate tag alone doesn't perform database mapping or validation. You need a package that understands that tag.

// 7. Struct tags syntax
// Understand this pattern:
// FieldName FieldType: `"key":"value"`

// For multiple tags:
// FieldName FieldType `json:"name" db:"full_name"`
// The tags are written inside backticks.
// Struct tags are metadata. They don't automatically change the field's Go type or value.

func main() {
	user := User{
		Name:  "Bishan",
		Email: "bishan@example.com",
		Age:   22,
	}

	if jsonDate, err := json.Marshal(user); err != nil {
		fmt.Println("Error: ", err)
		return
	} else {
		fmt.Println(string(jsonDate))
	}

	// Output:
	// {"name":"Bishan","email":"bishan@example.com","age":22}

	// Understand these important parts:
	// . encoding/json: Go's standard JSON package.
	// . json.Marshal(user): Converts a Go value into JSON data.
	// . json:"name": Tells Go to use name as the JSON key.
	// . string(jsonDate): Converts the resulting bytes into a printable/readable string.

	// Example of omitempty
	user1 := USers{
		Name: "Bishan",
	}

	if jsonDate, err := json.Marshal(user1); err != nil {
		fmt.Println("Error: ", err)
		return
	} else {
		fmt.Println(string(jsonDate))
	}

	// Output:
	// {"name":"Bishan"}

	// Because Email is an empty string and Age is 0, they are omitted.
	// Without omitempty, they would appear

	// Example of - (ignore a field)
	user2 := User2{
		Name:     "Bishan",
		Password: "secret123",
	}

	if jsonDate, err := json.Marshal(user2); err != nil {
		fmt.Println("Error: ", err)
		return
	} else {
		fmt.Println(string(jsonDate))
	}

	// Output:
	// {"name":"Bishan"}

	// This password is excluded from JSON serialization.

	// 5.1
	User3 := User3{
		Name:  "Bishan",
		Email: "bishan@example.com",
		Age:   22,
	}

	if jsonData, err := json.Marshal(User3); err != nil {
		fmt.Println("Error: ", err)
		return
	} else {
		fmt.Println("Sending data (Go struct to JSON): ", string(jsonData))
	}

	// Output:
	// {"name":"Bishan","email":"bishan@example.com","age":22}

	// 5.2
	jsonData := []byte(`{"name":"Ram","email":"ram@example.com","age":25}`)

	var users User

	err := json.Unmarshal(jsonData, &users)
	if err != nil {
		fmt.Println("Error: ", err)
		return
	}

	fmt.Println(user.Name)
	fmt.Println(users.Email)
	fmt.Println(users.Age)

	// Output:
	// Ram
	// ram@example.com
	// 25

	// Notice:
	// json.Unmarshal(jsonData, &user)

	// We pass &users because Unmarshal needs a pointer so it can update the struct.

	// 5.3 How do struct tags help when receiving data?
	// Look at your struct again:
	// type User struct {
	//     Name  string `json:"name"`
	//     Email string `json:"email"`
	//     Age   int    `json:"age"`
	// }

	// The JSON package understands:
	// Incomming JSON key			Go struct Field
	// name							Name
	// email						Email
	// age							Age

	// The struct tags help encoding/json match the incomming JSON keys with the corresponding Go struct field.
	// Important: json.marshal() and json.Unmarshal() both use JSON struct tags.
}
