package main

import (
	"fmt"
	"sort"
)

// Level 1: Beginner - Map Fundamentals

// Exercise 1: Student Information
func studentInformation() {
	ages := map[string]int{
		"Ram":  20,
		"Hari": 22,
		"Sita": 21,
	}

	// Print the age of Ram.
	fmt.Printf("Age of Ram: %d\n", ages["Ram"])

	// Add a new student.
	ages["Bishan"] = 22

	// Update Hari's age.
	ages["Hari"] = 23

	// Delete Sita.
	delete(ages, "Sita")

	// Print the final map.
	fmt.Println("Final map:", ages)
}

// Exercise 2: Product Price Checker
func productPriceChecker() {
	products := map[string]float64{
		"Laptop":   850.50,
		"Mouse":    25.00,
		"Keyboard": 0,
	}

	var product string

	fmt.Print("Enter a product: ")
	if _, err := fmt.Scan(&product); err != nil {
		fmt.Println("Invalid input! Please try again.")
		return
	}

	productPrice, ok := products[product]

	if ok {
		fmt.Printf("Product price: %.2f\n", productPrice)
	} else {
		fmt.Println("Product not found!")
	}
}

// Exercise 3: Country and Capital
func countryCapital() {
	capitals := map[string]string{
		"Nepal": "Kathmandu",
		"Japan": "Tokyo",
		"India": "New Delhi",
	}

	// Print the capital of Nepal.
	fmt.Printf("The capital of Nepal: %s\n", capitals["Nepal"])

	// Add another country.
	capitals["France"] = "Paris"

	// Assign India's correct capital.
	capitals["India"] = "New Delhi"

	// Delete Japan.
	delete(capitals, "Japan")

	// Print all countries and capitals.
	for country, capital := range capitals {
		fmt.Printf("Country: %s, Capital: %s\n", country, capital)
	}
}

// Level 2: Intermediate - Map Operations and Logic

// Exercise 4: Student Marks Analyzer
func studentMarksAnalyzer() {
	marks := map[string]int{
		"Ram":    85,
		"Sita":   92,
		"Hari":   67,
		"Bishan": 95,
		"Mamita": 78,
	}

	// Handle an empty map.
	if len(marks) == 0 {
		fmt.Println("No student records available.")
		return
	}

	totalMarks := 0
	var highestMark int
	var lowestMark int
	isFirst := true

	countPass := 0
	countFail := 0

	for studentName, mark := range marks {
		fmt.Printf("Student Name: %s, Mark: %d\n", studentName, mark)

		// Calculate total marks.
		totalMarks += mark

		// Initialize highest and lowest marks.
		if isFirst {
			highestMark = mark
			lowestMark = mark
			isFirst = false
		}

		// Find highest mark.
		if mark > highestMark {
			highestMark = mark
		}

		// Find lowest mark.
		if mark < lowestMark {
			lowestMark = mark
		}

		// Count passed and failed students.
		if mark >= 40 {
			countPass++
		} else {
			countFail++
		}
	}

	// Calculate average.
	averageMarks := float64(totalMarks) / float64(len(marks))

	fmt.Printf("\nTotal marks: %d\n", totalMarks)
	fmt.Printf("Average marks: %.2f\n", averageMarks)
	fmt.Printf("Highest mark: %d\n", highestMark)
	fmt.Printf("Lowest mark: %d\n", lowestMark)
	fmt.Printf("Total students passed: %d\n", countPass)
	fmt.Printf("Total students failed: %d\n", countFail)
}

// Exercise 5: User ID Lookup
func userIDLookup() {
	users := map[int]string{
		101: "Ram",
		102: "Sita",
		103: "Hari",
		104: "Bishan",
	}

	var userID int

	fmt.Print("Enter a user ID: ")
	if _, err := fmt.Scan(&userID); err != nil {
		fmt.Println("Invalid input! Please try again.")
		return
	}

	if name, ok := users[userID]; ok {
		fmt.Printf("Username: %s\n", name)
	} else {
		fmt.Println("User not found!")
	}
}

// Exercise 6: Sorted Student Report
func sortedStudentReport() {
	marks := map[string]int{
		"Ram":    85,
		"Sita":   92,
		"Hari":   78,
		"Bishan": 95,
		"Mamita": 88,
	}

	// Collect student names into a slice.
	studentNames := make([]string, 0, len(marks))

	for name := range marks {
		studentNames = append(studentNames, name)
	}

	// Sort student names alphabetically.
	sort.Strings(studentNames)

	// Display the sorted report.
	fmt.Println("\n--- Sorted Student Report ---")

	for _, name := range studentNames {
		fmt.Printf("Student: %s, Marks: %d\n", name, marks[name])
	}
}

// Level 3: Practical Projects

// Exercise 7: Inventory Management System
func inventoryManagementSystem() {
	inventory := map[string]int{
		"Laptop":   10,
		"Mouse":    25,
		"Keyboard": 15,
	}

	// Display available products.
	fmt.Println("\n--- Available Inventory ---")

	for product, stock := range inventory {
		fmt.Printf("Product: %s, Stock: %d\n", product, stock)
	}

	// Add a new product.
	inventory["USB"] = 17

	// Update an existing product.
	inventory["Laptop"] += 5

	// Search for a product.
	var product string

	fmt.Print("\nEnter a product to search: ")
	if _, err := fmt.Scan(&product); err != nil {
		fmt.Println("Invalid input!")
		return
	}

	if stock, ok := inventory[product]; ok {
		fmt.Printf("Product: %s, Stock: %d\n", product, stock)

		// Delete the product only if it exists.
		delete(inventory, product)
		fmt.Println("Product deleted successfully!")
	} else {
		fmt.Println("Product not found! Nothing was deleted.")
	}

	// Calculate total stock.
	totalStock := 0

	for _, stock := range inventory {
		totalStock += stock
	}

	fmt.Printf("\nTotal items in stock: %d\n", totalStock)

	// Display updated inventory.
	fmt.Println("\n--- Updated Inventory ---")

	for product, stock := range inventory {
		fmt.Printf("Product: %s, Stock: %d\n", product, stock)
	}
}

// Exercise 8: Simple Shopping Cart
func simpleShoppingCart() {
	prices := map[string]float64{
		"Laptop":   850.00,
		"Mouse":    25.00,
		"Keyboard": 45.00,
	}

	cart := make(map[string]int)

	// Display available products.
	fmt.Println("\n=== Available Products ===")

	for product, price := range prices {
		fmt.Printf("Product: %s, Price: $%.2f\n", product, price)
	}

	// Allow multiple shopping cart operations.
	for {
		fmt.Println("\n=== Shopping Cart Menu ===")
		fmt.Println("1. Add a product")
		fmt.Println("2. Remove a product")
		fmt.Println("3. Display cart")
		fmt.Println("4. Checkout and exit")

		var choice int

		fmt.Print("Choose an option: ")
		if _, err := fmt.Scan(&choice); err != nil {
			fmt.Println("Invalid input!")
			return
		}

		switch choice {

		case 1:
			// Ask which product to purchase.
			var product string

			fmt.Print("Enter a product: ")
			if _, err := fmt.Scan(&product); err != nil {
				fmt.Println("Invalid input!")
				return
			}

			// Check whether the product exists.
			if _, ok := prices[product]; !ok {
				fmt.Println("Product not found!")
				continue
			}

			// Ask for quantity.
			var quantity int

			fmt.Print("Enter quantity: ")
			if _, err := fmt.Scan(&quantity); err != nil {
				fmt.Println("Invalid input!")
				return
			}

			// Reject zero or negative quantities.
			if quantity <= 0 {
				fmt.Println("Quantity must be greater than zero!")
				continue
			}

			// Add or increase product quantity.
			cart[product] += quantity

			fmt.Println("Product added to cart successfully!")

		case 2:
			// Ask which product to remove.
			var removeProduct string

			fmt.Print("Enter a product to remove: ")
			if _, err := fmt.Scan(&removeProduct); err != nil {
				fmt.Println("Invalid input!")
				return
			}

			// Check whether the product exists in the cart.
			if _, ok := cart[removeProduct]; ok {
				delete(cart, removeProduct)
				fmt.Println("Product removed successfully!")
			} else {
				fmt.Println("Product not found in your cart!")
			}

		case 3:
			// Display cart products.
			fmt.Println("\n--- Your Shopping Cart ---")

			if len(cart) == 0 {
				fmt.Println("Your cart is empty.")
				continue
			}

			for product, quantity := range cart {
				fmt.Printf("Product: %s, Quantity: %d\n", product, quantity)
			}

		case 4:
			// Display final cart and calculate total.
			fmt.Println("\n=== Final Shopping Cart ===")

			if len(cart) == 0 {
				fmt.Println("Your cart is empty.")
			}

			totalCost := 0.0

			for product, quantity := range cart {
				price := prices[product]
				subtotal := price * float64(quantity)

				fmt.Printf(
					"Product: %s, Quantity: %d, Subtotal: $%.2f\n",
					product,
					quantity,
					subtotal,
				)

				totalCost += subtotal
			}

			fmt.Printf("\nTotal cost: $%.2f\n", totalCost)
			fmt.Println("Thank you for shopping!")
			return

		default:
			fmt.Println("Invalid option! Please choose between 1 and 4.")
		}
	}
}

func main() {
	studentInformation()
	productPriceChecker()
	countryCapital()
	studentMarksAnalyzer()
	userIDLookup()
	sortedStudentReport()
	inventoryManagementSystem()
	simpleShoppingCart()
}
