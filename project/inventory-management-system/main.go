package main

import (
	"fmt"
)

type Product struct {
	ID    int
	Name  string
	Price float64
	Stock int
}

// Add Product
func addProduct(products []Product, newProduct Product) ([]Product, bool) {
	fmt.Println("------ Add Product ------")

	// Validate new product infromation
	if newProduct.ID <= 0 ||
		newProduct.Name == "" ||
		newProduct.Price <= 0 ||
		newProduct.Stock <= 0 {
		return products, false
	}

	// Check duplicate Product ID
	for _, product := range products {
		if product.ID == newProduct.ID {
			return products, false
		}
	}

	return append(products, newProduct), true
}

// Update product prices
func updateProduct(products []Product, id int, newPrice float64) ([]Product, bool) {
	fmt.Println("\n------ Update product prices ------")

	// Loop to update product price
	for i := range products {
		if products[i].ID == id {

			// Validate proudct price
			if newPrice <= 0 {
				return products, false
			}

			products[i].Price = newPrice
			return products, true
		}
	}

	return products, false
}

// Increase stock
func increaseStock(products []Product, id int, quantity int) ([]Product, bool) {
	fmt.Println("\n------ Increase Stock ------")

	if quantity <= 0 {
		return products, false
	}

	for i := range products {
		if products[i].ID == id {
			products[i].Stock += quantity
			return products, true
		}
	}

	return products, false
}

// Decrease stock
func decreaseStock(products []Product, id int, quantity int) ([]Product, bool) {
	fmt.Println("\n------ Decrease Stock ------")

	if quantity <= 0 {
		return products, false
	}

	for i := range products {
		if products[i].ID == id {
			// Check sufficient stock
			if quantity > products[i].Stock {
				return products, false
			}

			products[i].Stock -= quantity
			return products, true
		}
	}

	return products, false
}

// Delete products
func deleteProduct(products []Product, id int) ([]Product, bool) {
	fmt.Println("\n------ Delete Products ------")

	for i := range products {
		if products[i].ID == id {
			return append(products[:i], products[i+1:]...), true
		}
	}

	return products, false
}

// Find low-stock products
// Find low-stock products
func findLowStockProducts(products []Product, threshold int) ([]Product, bool) {
	lowStockProducts := []Product{}

	for _, product := range products {
		if product.Stock < threshold {
			lowStockProducts = append(lowStockProducts, product)
		}
	}

	if len(lowStockProducts) == 0 {
		return nil, false
	}

	return lowStockProducts, true
}

// Calculate total inventory value
func totalInventoryValue(products []Product) (float64, bool) {
	fmt.Println("------ Total Inventory Value ------")

	if len(products) == 0 {
		return 0, false
	}
	totalValue := 0.0

	for _, product := range products {
		totalValue += product.Price * float64(product.Stock)
	}

	return totalValue, true
}

func main() {
	products := []Product{
		{
			ID:    101,
			Name:  "Laptop",
			Price: 999.99,
			Stock: 25,
		},
		{
			ID:    102,
			Name:  "Mouse",
			Price: 49.99,
			Stock: 15,
		},
		{
			ID:    103,
			Name:  "Keyboard",
			Price: 75.25,
			Stock: 20,
		},
	}

	// Create new product
	newProduct := Product{
		ID:    104,
		Name:  "Monitor",
		Price: 299.99,
		Stock: 10,
	}

	var success bool

	products, success = addProduct(products, newProduct)

	if success {
		fmt.Println("Product added successfully.")
	} else {
		fmt.Println("Invalid product infromaton or duplicate product ID.")
	}

	// Update product prices
	products, success = updateProduct(products, 103, 60.25)

	if success {
		fmt.Println("Product price updated successfully.")
	} else {
		fmt.Println("Product not found or Invalid price.")
	}

	// Increase/Decrease Stock
	var choice string
	var quantity int

	fmt.Print("\nChoose (Increase/Decrease): ")

	if _, err := fmt.Scan(&choice); err != nil {
		fmt.Println("Invalid input!")
		return
	}

	fmt.Print("Enter quantity: ")

	if _, err := fmt.Scan(&quantity); err != nil {
		fmt.Println("Invalid quantity!")
		return
	}

	switch choice {
	case "Increase":
		products, success = increaseStock(products, 102, quantity)

		if success {
			fmt.Println("Product stock increased successfully.")
		} else {
			fmt.Println("Invalid quantity or product ID not found.")
		}

	case "Decrease":
		products, success = decreaseStock(products, 102, quantity)

		if success {
			fmt.Println("Product stock decreased successfully.")
		} else {
			fmt.Println("Invalid quantity, insufficient stock, or product ID not found.")
		}

	default:
		fmt.Println("Invalid input! Please choose Increase or Decrease.")
	}

	// Delete product
	products, success = deleteProduct(products, 103)

	if success {
		fmt.Println("Product deleted successfully.")
	} else {
		fmt.Println("Product not found.")
	}

	// Find low-stock product
	lowstockProducts, success := findLowStockProducts(products, 10)

	if success {
		fmt.Println("\n------ Low Stock Products ------")

		for _, product := range lowstockProducts {
			fmt.Println(product)
		}
	} else {
		fmt.Println("No Low-stock products found.")
	}

	totalValue, success := totalInventoryValue(products)

	if success {
		fmt.Printf("Total Inventory Value: %.2f\n", totalValue)
	} else {
		fmt.Println("No products available to calculate inventory value.")
	}
}
