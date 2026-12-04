package main

import "fmt"

// Display all available products
func displayInventory(inventory map[string]int) {
	fmt.Println("\n--- Available Products ---")

	if len(inventory) == 0 {
		fmt.Println("Inventory is empty.")
		return
	}

	for product, stock := range inventory {
		fmt.Printf("%s: %d\n", product, stock)
	}
}

// Add a new product
func addProduct(inventory map[string]int) {
	var product string
	var stock int

	fmt.Print("Enter product name: ")
	fmt.Scan(&product)

	if _, exists := inventory[product]; exists {
		fmt.Println("Product already exists.")
		return
	}

	fmt.Print("Enter product stock: ")
	fmt.Scan(&stock)

	if stock < 0 {
		fmt.Println("Stock cannot be negative.")
		return
	}

	inventory[product] = stock

	fmt.Println("Product added successfully!")
}

// Update existing product stock
func updateProduct(inventory map[string]int) {
	var product string
	var stock int

	fmt.Print("Enter product name: ")
	fmt.Scan(&product)

	if _, exists := inventory[product]; !exists {
		fmt.Println("Product not found.")
		return
	}

	fmt.Print("Enter new stock quantity: ")
	fmt.Scan(&stock)

	if stock < 0 {
		fmt.Println("Stock cannot be negative.")
		return
	}

	inventory[product] = stock

	fmt.Println("Product stock updated successfully!")
}

// Search for a product
func searchProduct(inventory map[string]int) {
	var product string

	fmt.Print("Enter product name to search: ")
	fmt.Scan(&product)

	stock, exists := inventory[product]

	if exists {
		fmt.Printf("%s has %d units in stock.\n", product, stock)
	} else {
		fmt.Println("Product not found.")
	}
}

// Delete a product
func deleteProduct(inventory map[string]int) {
	var product string

	fmt.Print("Enter product name to delete: ")
	fmt.Scan(&product)

	if _, exists := inventory[product]; !exists {
		fmt.Println("Product not found.")
		return
	}

	delete(inventory, product)

	fmt.Println("Product deleted successfully!")
}

// Main inventory management system
func inventoryManagementSystem() {
	inventory := map[string]int{
		"Laptop":   10,
		"Mouse":    25,
		"Keyboard": 15,
	}

	for {
		fmt.Println("\n===== INVENTORY MANAGEMENT SYSTEM =====")
		fmt.Println("1. Display all products")
		fmt.Println("2. Add a new product")
		fmt.Println("3. Update product stock")
		fmt.Println("4. Search for a product")
		fmt.Println("5. Delete a product")
		fmt.Println("6. Display final inventory and exit")

		var choice int

		fmt.Print("\nEnter your choice: ")
		fmt.Scan(&choice)

		switch choice {
		case 1:
			displayInventory(inventory)

		case 2:
			addProduct(inventory)

		case 3:
			updateProduct(inventory)

		case 4:
			searchProduct(inventory)

		case 5:
			deleteProduct(inventory)

		case 6:
			fmt.Println("\n--- Final Inventory ---")
			displayInventory(inventory)
			fmt.Println("Thank you for using the system!")
			return

		default:
			fmt.Println("Invalid choice. Please try again.")
		}
	}
}

func main() {
	inventoryManagementSystem()
}
