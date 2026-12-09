package main

import "fmt"

type User struct {
	ID       int
	Username string
	Email    string
	Password string
	IsActive bool
}

// Display user information.
func displayUserInformation(user User) {
	fmt.Println("\n===== User Information =====")
	fmt.Printf("ID: %d\n", user.ID)
	fmt.Printf("Username: %s\n", user.Username)
	fmt.Printf("Email: %s\n", user.Email)
	fmt.Printf("Is Active: %t\n", user.IsActive)
}

// Update username and email.
func updateUser(user *User) {
	var username string
	var email string

	fmt.Print("\nEnter updated username: ")
	if _, err := fmt.Scan(&username); err != nil {
		fmt.Println("Invalid username.")
		return
	}

	if username == "" {
		fmt.Println("Username cannot be empty.")
		return
	}

	fmt.Print("Enter updated email: ")
	if _, err := fmt.Scan(&email); err != nil {
		fmt.Println("Invalid email.")
		return
	}

	if email == "" {
		fmt.Println("Email cannot be empty.")
		return
	}

	user.Username = username
	user.Email = email

	fmt.Println("User updated successfully.")
}

// Activate account.
func activateUser(user *User) {
	user.IsActive = true
	fmt.Println("Account activated successfully.")
}

// Deactivate account.
func deactivateUser(user *User) {
	user.IsActive = false
	fmt.Println("Account deactivated successfully.")
}

func main() {
	var user User

	// Register a new user.
	fmt.Println("===== User Registration =====")

	fmt.Print("Enter ID: ")
	if _, err := fmt.Scan(&user.ID); err != nil || user.ID <= 0 {
		fmt.Println("Invalid ID.")
		return
	}

	fmt.Print("Enter username: ")
	if _, err := fmt.Scan(&user.Username); err != nil || user.Username == "" {
		fmt.Println("Invalid username.")
		return
	}

	fmt.Print("Enter email: ")
	if _, err := fmt.Scan(&user.Email); err != nil || user.Email == "" {
		fmt.Println("Invalid email.")
		return
	}

	fmt.Print("Enter password: ")
	if _, err := fmt.Scan(&user.Password); err != nil || user.Password == "" {
		fmt.Println("Invalid password.")
		return
	}

	user.IsActive = false

	fmt.Println("\nRegistration successful!")

	// Display registered user.
	displayUserInformation(user)

	// Update user information.
	updateUser(&user)

	// Display updated user.
	displayUserInformation(user)

	// Account management.
	var choice int

	fmt.Println("\n===== Account Management =====")
	fmt.Println("1. Activate account")
	fmt.Println("2. Deactivate account")

	fmt.Print("Choose an option: ")
	if _, err := fmt.Scan(&choice); err != nil {
		fmt.Println("Invalid option.")
		return
	}

	switch choice {
	case 1:
		activateUser(&user)
	case 2:
		deactivateUser(&user)
	default:
		fmt.Println("Invalid option.")
	}

	// Display final user information.
	displayUserInformation(user)
}
