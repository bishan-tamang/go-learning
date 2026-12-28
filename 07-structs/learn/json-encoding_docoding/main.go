package main

import (
	"encoding/json"
	"fmt"
)

// Go JSON Encoding and Decoding

// 1. What is JSON?
// JSON stands for Javascript Object Notation.
// It is common formate used to exchange data between application.

// Fo example, imagine a frontend sends user infromation to your Go backend:
// {
//     "id": 1,
//     "name": "Bishan",
//     "email": "bishan@example.com",
//     "age": 22
// }

// This is JSON data.

// Think about a backend application:
//		Frontend application	<-			Go backend											<-			Frontend applicatoin
//		Sends JSON data			-> 			Decodes JSON-Processes data-Encodes JSON			-> 			Receive JSON response

// 2. What are encoding and decoding?
// First, understand these two terms.

// Encoding
// Encoding means converting Go data into JSON.

// For example:
// user := User{
//     ID:    1,
//     Name:  "Bishan",
//     Email: "bishan@example.com",
// }

// Convert it into JSON:
// {
//     "id": 1,
//     "name": "Bishan",
//     "email": "bishan@example.com"
// }

// Encoding means converting  Go struct data into JSON data.

// Decoding
// Decoding means converting JSON data into Go data.

// For example:
// {
//     "id": 1,
//     "name": "Bishan",
//     "email": "bishan@example.com"
// }

// Convert it into a Go struct:
// User{
//     ID:    1,
//     Name:  "Bishan",
//     Email: "bishan@example.com",
// }

// Decoding means converting JSON data into  Go struct data.

// Remember:
// . Encoding: Go to JSON.
// . Decoding: JSON to GO.

// 3. Encoding JSON using json.Marshal()
// Go provides the encoding/json package to work with JSON.

// Let's create a simple example.
// Example is in main function.
type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// 4. Decoding JSON using json.Unmarshal()
// Now 	let's do the opposite.
// We have json data and want to convert into a Go struct.

// 7. Common mistakes
// Mistake											Correct approach
// Forgetting encoding/json import					Import the package
// Passing user to Unmarshal						Pass &user
// Ignoring errors									Always check errors
// Printing []byte without conversion				Use string(jsonData)
// Using mismatched JSON and Go types				Use compatible types
// Expecting missing JSON fields to cause errors	Missing fields generally keep their zero values

// One more important point: Unmarshal() does not require every JSON key to exist.
// If the JSON doesn't contain age, the Go field Age will remain 0 for a newly zero-valued struct.

func main() {
	user := User{
		ID:    1,
		Name:  "Ram",
		Email: "ram@example.com",
	}

	// 3.
	jsonData, err := json.Marshal(user)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println(string(jsonData))
	// Output:
	// {"id":1,"name":"Ram","email":"ram@example.com"}

	// Understand the important line
	// jsonData, err := json.Marshal(user)

	// What happens here?
	// 1. json.Marshal() receivers the Go struct.
	// 2. It converts the struct into JSON.
	// 3. It returns JSON data as a []byte.
	// 4. If something goes wrong, it retruns an error.

	// Why do we use string(jsonData)?
	// Because json.Marshal() returns bytes ([]byte), and converting them to a string makes them easier to print.

	// Important: Always check the error returned by json.Marshal().

	// 4.
	var receiveUser User

	if err := json.Unmarshal(jsonData, &receiveUser); err != nil {
		fmt.Println("Error:", err)
		return
	} else {
		fmt.Println("\nID:", receiveUser.ID)
		fmt.Println("Name:", receiveUser.Name)
		fmt.Println("Email:", receiveUser.Email)
	}

	// Output:
	// ID: 1
	// Name: Ram
	// Email: ram@example.com

	// Understand the important lines
	// 1. JSON data
	// jsonData := []byte(`{"id":1,"name":"ram","email":"ram@example.com"}`)
	// We store JSON as bytes.

	// 2. Create an empty struct variable
	// var receiveUser User
	// We create a User variable to store the decoded data.

	// 3. Decode JSON
	// err := json.Unmarshal(jsonData, &receiveUser)

	// This is important.
	// . jsonData: JSON bytes that we want to decode.
	// . &receiveUser: Address of the struct where decoded values should be stroed.
	// . err: Stores any decoding error.

	// Why &receiveUser?
	// Because Unmarshal() needs a pointer so it can modify the original struct variable.
}
