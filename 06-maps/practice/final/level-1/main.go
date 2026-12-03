package main

import (
	"fmt"
)

// Level 1: Map fundamentals
// Goal: Become comfortable creating, accessing, updating, and deleting map entries.

// Exercise 1: Student Information
func studentInformation() {
	// Create a map containing three students and their ages.
	students := map[string]int{
		"Hari": 22,
		"Gita": 21,
		"Sita": 25,
	}

	// Print all student information.
	fmt.Println("All student infromation:", students)

	// Add a new student.
	students["Ram"] = 20

	// Update one student's age.
	students["Sita"] = 19

	// Delete one student.
	delete(students, "Gita")

	// Print the final map.
	fmt.Println("Final map:", students)
}

// Exercise 2: Product Price Checker
func productPriceChecker() {
	prices := map[string]float64{
		"Laptop":   850.50,
		"Mouse":    25.00,
		"Keyboard": 45.00,
	}

	// Print all products and their prices.
	fmt.Println("\n--- Product list ---")
	for product, price := range prices {
		fmt.Printf("Product: %s, Price: %v\n", product, price)
	}

	// Ask the user to enter a product name.
	var productName string

	fmt.Print("Enter a product name: ")
	if _, err := fmt.Scan(&productName); err != nil {
		fmt.Println("Invalid input! Please enter a product name.")
		return
	}

	// Display its price and if the product doesn't exist, display an appropriate message.
	if price, ok := prices[productName]; ok {
		fmt.Printf("It's price %v.\n", price)
	} else {
		fmt.Println("Product not found!")
	}
}

// Exercise 3: User ID Lookup
func userIDLookup() {
	users := map[int]string{
		101: "Ram",
		102: "Hari",
		103: "Sita",
	}

	// Ask the user for a user ID.
	var userID int

	fmt.Println("\n--- User ID Lookup ---")
	fmt.Print("Enter an user ID: ")
	if _, err := fmt.Scan(&userID); err != nil {
		fmt.Println("Invalid input! Please enter an integer.")
		return
	}

	// Find the corresponding username and if the ID doesn't exist, print User not found.
	if user, ok := users[userID]; ok {
		fmt.Printf("User Name: %s\n", user)
	} else {
		fmt.Println("User not found.")
	}
}

// Exercise 4: Zero Value Checker
func zeroValueChecker() {
	stock := map[string]int{
		"Laptop":   10,
		"Mouse":    0,
		"Keyboard": 15,
	}

	// Check whether Mouse exists.
	fmt.Println("\n--- checking stock ---")
	if quantity, ok := stock["Mouse"]; ok {
		fmt.Printf("Mouse quantity: %d\n", quantity)
	} else {
		fmt.Println("Product not found!")
	}

	// Check whether Monitor exists.
	if quantity, ok := stock["Monitor"]; ok {
		fmt.Printf("Monitor stock: %d\n", quantity)
	} else {
		fmt.Println("Product not found!")
	}
}

// Exercise 5: Map Operations
func mapOperations() {
	scores := map[string]int{
		"Ram":  70,
		"Hari": 80,
		"Sita": 90,
	}

	// Add Bishan with a score of 85.
	scores["Bishan"] = 85

	// Update Ram's score to 95.
	scores["Ram"] = 95

	// Delete Hari.
	delete(scores, "Hari")

	// Check whether Sita exists using comma-ok.
	if score, ok := scores["Sita"]; ok {
		fmt.Printf("Sita: %d\n", score)
	} else {
		fmt.Println("Sita did not exist.")
	}

	// Print the final map.
	fmt.Println("\n--- Map Operations ---")
	for name, score := range scores {
		fmt.Printf("Name: %s, Score: %d\n", name, score)
	}
}

func main() {
	studentInformation()
	productPriceChecker()
	userIDLookup()
	zeroValueChecker()
	mapOperations()
}
