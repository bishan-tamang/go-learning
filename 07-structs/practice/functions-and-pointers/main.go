package main

import "fmt"

// Exercise 4: Student Details Function
type Student struct {
	Name  string
	Age   int
	Email string
}

func displayStudent(student Student) {
	// Display all student information inside the function.
	fmt.Println(student.Name)
	fmt.Println(student.Age)
	fmt.Println(student.Email)
}

// Exercise 5: Update Product Price
type Product struct {
	ID    int
	Name  string
	Price float64
	Stock int
}

func updatePrice(prduct *Product) {
	// Update its price inside the function.
	prduct.Price = 200.99
}

// Exercise 6: Bank Account
type Account struct {
	AccountHolder string
	Balance       float64
}

func deposit(account *Account, amount float64) {
	// Deposit should increase the balance.
	account.Balance += amount
}

func withdraw(account *Account, amount float64) {
	// Do not allow withdrawals greater than the available balance.
	if amount > account.Balance {
		fmt.Println("Sufficient Balance")
		return
	}

	// Withdraw should decrease the balance.
	account.Balance -= amount
}

func main() {
	// Exercise 4
	student := Student{
		Name:  "Bishan",
		Age:   22,
		Email: "bishan@example.com",
	}

	// Pass a student to the function.
	displayStudent(student)

	// Exercise 5
	// Create a product with an initial price.
	product := &Product{
		ID:    101,
		Name:  "Laptop",
		Price: 99.99,
		Stock: 25,
	}

	// Pass its pointer to the function.
	updatePrice(product)

	// Print the price from main().
	fmt.Println(product.Price)

	// Exercise 6
	account := &Account{
		AccountHolder: "Bishan",
		Balance:       100.99,
	}

	deposit(account, 50.00)
	withdraw(account, 10.99)

	// Print the final balance.
	fmt.Println(account.Balance)
}
