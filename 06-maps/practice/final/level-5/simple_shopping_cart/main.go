package main

import "fmt"

// Display all available products and prices.
func displayProducts(prices map[string]float64) {
	fmt.Println("\n---- Available Products ----")

	if len(prices) == 0 {
		fmt.Println("No products available.")
		return
	}

	for product, price := range prices {
		fmt.Printf("%s : Rs. %.2f\n", product, price)
	}
}

// Add a product to the shopping cart.
func addProduct(prices map[string]float64, cart map[string]int) {
	fmt.Println("\n---- Add Product to Cart ----")

	var product string
	var quantity int

	fmt.Print("Enter product name: ")
	if _, err := fmt.Scan(&product); err != nil {
		fmt.Println("Invalid product input!")
		return
	}

	// Check whether the product exists.
	if _, exist := prices[product]; !exist {
		fmt.Println("Invalid product! Please select an available product.")
		return
	}

	fmt.Print("Enter quantity: ")
	if _, err := fmt.Scan(&quantity); err != nil {
		fmt.Println("Invalid quantity input!")
		return
	}

	// Validate quantity.
	if quantity <= 0 {
		fmt.Println("Quantity must be greater than zero.")
		return
	}

	// Add quantity or increase existing quantity.
	cart[product] += quantity

	fmt.Printf("%d %s added to cart successfully!\n", quantity, product)
}

// Display all items in the shopping cart.
func displayCart(cart map[string]int) {
	fmt.Println("\n---- Shopping Cart ----")

	if len(cart) == 0 {
		fmt.Println("Your cart is empty.")
		return
	}

	for product, quantity := range cart {
		fmt.Printf("%s : %d\n", product, quantity)
	}
}

// Calculate the total cost of all cart items.
func calculateTotalCost(prices map[string]float64, cart map[string]int) {
	fmt.Println("\n---- Total Cost ----")

	if len(cart) == 0 {
		fmt.Println("Your cart is empty.")
		return
	}

	total := 0.0

	for product, quantity := range cart {
		price := prices[product]
		subtotal := price * float64(quantity)

		fmt.Printf("%s: %d x Rs. %.2f = Rs. %.2f\n",
			product, quantity, price, subtotal)

		total += subtotal
	}

	fmt.Printf("\nTotal Cost: Rs. %.2f\n", total)
}

// Remove a product from the shopping cart.
func removeProduct(cart map[string]int) {
	fmt.Println("\n---- Remove Product from Cart ----")

	var product string

	fmt.Print("Enter product name to remove: ")
	if _, err := fmt.Scan(&product); err != nil {
		fmt.Println("Invalid input!")
		return
	}

	if _, exist := cart[product]; !exist {
		fmt.Println("Product not found in your cart!")
		return
	}

	delete(cart, product)

	fmt.Printf("%s removed from cart successfully!\n", product)
}

// Main shopping cart application.
func simpleShoppingCart() {
	prices := map[string]float64{
		"Laptop":   850.00,
		"Mouse":    25.00,
		"Keyboard": 45.00,
	}

	cart := make(map[string]int)

	for {
		fmt.Println("\n===== Simple Shopping Cart =====")
		fmt.Println("1. Display all products and prices.")
		fmt.Println("2. Add product to cart.")
		fmt.Println("3. Display all cart items.")
		fmt.Println("4. Calculate total cost.")
		fmt.Println("5. Remove product from cart.")
		fmt.Println("6. Exit")

		var choice int

		fmt.Print("\nEnter your choice: ")

		if _, err := fmt.Scan(&choice); err != nil {
			fmt.Println("Invalid input! Please enter a number.")
			return
		}

		switch choice {
		case 1:
			displayProducts(prices)

		case 2:
			addProduct(prices, cart)

		case 3:
			displayCart(cart)

		case 4:
			calculateTotalCost(prices, cart)

		case 5:
			removeProduct(cart)

		case 6:
			fmt.Println("Thank you for using the shopping cart!")
			return

		default:
			fmt.Println("Invalid choice! Please try again.")
		}
	}
}

func main() {
	simpleShoppingCart()
}
