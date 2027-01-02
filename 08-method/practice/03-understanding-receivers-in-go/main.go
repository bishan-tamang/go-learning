package main

import "fmt"

// Exercise 1 — Book information
// Create a Book struct.
// Field	Type
// Title	string
// Author	string
// Price	int
type Book struct {
	Title  string
	Author string
	Price  int
}

// Requirements:
// - Display() prints the book information.
// - IsExpensive() returns true when the price exceeds 1,000.
// - Create two different books.
// - Call both methods on both books.
// - Use consistent receiver names.

// Implement the following methods.
func (b Book) Display() {
	fmt.Printf("Title: %s\n", b.Title)
	fmt.Printf("Author: %s\n", b.Author)
	fmt.Printf("Price: %d\n", b.Price)
}

func (b Book) IsExpensive() bool {
	return b.Price > 1000
}

// Exercise 2 — Shopping cart
// Create a Cart struct.
// Field			Type
// ProductName		string
// Price			int
// Quantity			int
type Cart struct {
	ProductName string
	Price       int
	Quantity    int
}

// Requirements
// - Subtotal() calculates price multiplied by quantity.
// - DiscountedTotal() must call Subtotal().
// - FinalTotal() must call DiscountedTotal().
// - Assume valid, nonnegative inputs and a discount no greater than the subtotal.

// Implement three methods.
func (c Cart) Subtotal() int {
	if c.Price < 0 || c.Quantity < 0 {
		return 0
	}

	return c.Price * c.Quantity
}

func (c Cart) DiscountedTotal(discount int) int {
	return c.Subtotal() - discount
}

func (c Cart) FinalTotal(disocunt, deliveryFee int) int {
	return c.DiscountedTotal(disocunt) + deliveryFee
}

// Exercise 3 — Student result system
// Create a struct.
type Student struct {
	Name    string
	English int
	Math    int
	Science int
}

// Requirements
// - TotalMarks() calculates the sum of all three subjects.
// - Average() must call TotalMarks().
// - IsPassed() returns true only if the student scores at least 40 in every subject.
// - DisplayResult() must call the other three methods.
// - Use a consistent receiver name.

// Implement four methods.
func (s Student) TotalMarks() int {
	return s.English + s.Math + s.Science
}

func (s Student) Average() float64 {
	return float64(s.TotalMarks()) / 3
}

func (s Student) IsPassed() bool {
	return s.English >= 40 && s.Math >= 40 && s.Science >= 40
}

func (s Student) DisplayResult() {
	fmt.Println("\nStudent:", s.Name)
	fmt.Println("Total Marks:", s.TotalMarks())
	fmt.Printf("Average: %.2f\n", s.Average())
	fmt.Println("Passed:", s.IsPassed())
}

func main() {
	books := []Book{
		{
			Title:  "Go Programming",
			Author: "Bishan",
			Price:  499,
		},
		{
			Title:  "C Programming",
			Author: "Alex",
			Price:  1111,
		},
	}

	for _, book := range books {
		book.Display()

		if book.IsExpensive() {
			fmt.Println("Expensive")
		} else {
			fmt.Println("Not expensive")
		}

		fmt.Println("----------------------")
	}

	cart := Cart{
		ProductName: "Keyboard",
		Price:       2500,
		Quantity:    3,
	}

	fmt.Println("\n--- Shopping Cart ---")
	fmt.Println("Product:", cart.ProductName)
	fmt.Println("Price:", cart.Price)
	fmt.Println("Quantity:", cart.Quantity)
	fmt.Println("Subtotal:", cart.Subtotal())
	fmt.Println("Discounted Total:", cart.DiscountedTotal(500))
	fmt.Println("Final Total:", cart.FinalTotal(500, 100))

	student := Student{
		Name:    "Bishan",
		English: 80,
		Math:    90,
		Science: 70,
	}

	student.DisplayResult()
}
