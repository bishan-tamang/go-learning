package main

import "fmt"

// Order struct
type Order struct {
	OrderID      int
	CustomerName string
	ProductName  string
	Quantity     int
	Price        float64
	Status       string
}

// Calculate total price
func calculateTotalPrice(order Order) float64 {
	totalPrice := float64(order.Quantity) * order.Price

	return totalPrice
}

// Update order status
func updateOrderStatus(order *Order) {
	order.Status = "Completed"
}

// Display order details
func displayOrderDetails(order Order) {
	fmt.Println("\n--- Order Details ---")

	fmt.Printf("Order ID: %d\n", order.OrderID)
	fmt.Printf("Customer Name: %s\n", order.CustomerName)
	fmt.Printf("Product Name: %s\n", order.ProductName)
	fmt.Printf("Quantity: %d\n", order.Quantity)
	fmt.Printf("Price: $%.2f\n", order.Price)
	fmt.Printf("Total Price: $%.2f\n", calculateTotalPrice(order))
	fmt.Printf("Status: %s\n", order.Status)
}

func main() {
	// Create an order
	order := Order{
		OrderID:      1,
		CustomerName: "Bishan",
		ProductName:  "Laptop",
		Quantity:     7,
		Price:        99.99,
		Status:       "Pending",
	}

	// Display original order
	displayOrderDetails(order)

	// Update order status
	updateOrderStatus(&order)

	// Display updated order
	displayOrderDetails(order)
}
