package main

import "fmt"

// User struct
type User struct {
	ID       int
	Name     string
	Email    string
	Age      int
	IsActive bool
}

// Display user information
func displayUser(user User) {
	fmt.Println("--- User Information ---")
	fmt.Println("ID:", user.ID)
	fmt.Println("Name:", user.Name)
	fmt.Println("Email:", user.Email)
	fmt.Println("Age:", user.Age)
	fmt.Println("Is Active:", user.IsActive)
}

// Update user's name and email
func updateUser(user *User) {
	user.Name = "Hari"
	user.Email = "hari@example.com"
}

// Deactivate user
func deactivateUser(user *User) {
	user.IsActive = false
}

func main() {
	// Create a user
	user := User{
		ID:       1,
		Name:     "Ram",
		Email:    "ram@example.com",
		Age:      22,
		IsActive: true,
	}

	// Display original user
	displayUser(user)

	// Update user information
	updateUser(&user)

	// Deactivate user
	deactivateUser(&user)

	// Display final user information
	fmt.Println("\n--- Updated User Information ---")
	displayUser(user)
}
