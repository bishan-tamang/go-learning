package main

import "fmt"

type Product struct {
	ID    int
	Name  string
	Price float64
	Stock int
}

// addProduct adds a new product to the product slice.
func addProduct(products []Product, newProduct Product) []Product {
	return append(products, newProduct)
}

// findProduct searches for a product by ID.
func findProduct(products []Product, id int) (Product, bool) {
	for _, product := range products {
		if product.ID == id {
			return product, true
		}
	}

	return Product{}, false
}

// updateProductPrice updates the price of a product.
func updateProductPrice(products []Product, id int, newPrice float64) bool {
	if newPrice < 0 {
		fmt.Println("Price cannot be negative.")
		return false
	}

	for i := range products {
		if products[i].ID == id {
			products[i].Price = newPrice
			return true
		}
	}

	return false
}

// deleteProduct removes a product by ID.
func deleteProduct(products []Product, id int) ([]Product, bool) {
	for i := range products {
		if products[i].ID == id {
			return append(products[:i], products[i+1:]...), true
		}
	}

	return products, false
}

// displayProducts displays all products.
func displayProducts(products []Product) {
	fmt.Println("\n----- Product Inventory -----")

	if len(products) == 0 {
		fmt.Println("No products available.")
		return
	}

	for _, product := range products {
		fmt.Printf(
			"ID: %d | Name: %s | Price: $%.2f | Stock: %d\n",
			product.ID,
			product.Name,
			product.Price,
			product.Stock,
		)
	}
}

// calculateInventoryValue calculates the total value of inventory.
func calculateInventoryValue(products []Product) float64 {
	var total float64

	for _, product := range products {
		total += product.Price * float64(product.Stock)
	}

	return total
}

func main() {
	products := []Product{
		{
			ID:    1,
			Name:  "Laptop",
			Price: 499.99,
			Stock: 15,
		},
		{
			ID:    2,
			Name:  "Mouse",
			Price: 50.25,
			Stock: 25,
		},
		{
			ID:    3,
			Name:  "Keyboard",
			Price: 79.00,
			Stock: 20,
		},
	}

	// Add a product.
	newProduct := Product{
		ID:    4,
		Name:  "Monitor",
		Price: 499.90,
		Stock: 20,
	}

	products = addProduct(products, newProduct)
	fmt.Println("Product added successfully.")

	// Search for a product.
	product, found := findProduct(products, 1)

	if found {
		fmt.Printf("\nProduct Found: %s\n", product.Name)
	} else {
		fmt.Println("\nProduct not found.")
	}

	// Update product price.
	updated := updateProductPrice(products, 1, 999.99)

	if updated {
		fmt.Println("Product price updated successfully.")
	} else {
		fmt.Println("Unable to update product price.")
	}

	// Delete a product.
	var deleted bool

	products, deleted = deleteProduct(products, 3)

	if deleted {
		fmt.Println("Product deleted successfully.")
	} else {
		fmt.Println("Product not found.")
	}

	// Display all products.
	displayProducts(products)

	// Calculate total inventory value.
	total := calculateInventoryValue(products)

	fmt.Printf("\nTotal Inventory Value: $%.2f\n", total)
}
