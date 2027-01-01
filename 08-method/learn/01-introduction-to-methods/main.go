package main

import "fmt"

// Lesson - 1 ---- Introduction to Methods
// 1. What is method?
// A method is a function with a receiver that associates it with a particular type.
// In simple English, a method defines something a particular type of value can do.

// Imagine a bank account.
// Data
// . Account holder
// . Balance
// . Account number

// Behavior
// . Deposite money
// . Withdraw money
// . Check balance
// . Transfer money

// In Go, we can represent these using structs and methods.
// Concept			Responsibility
// Struct			Stores related data
// Method			Define behavior associated with a type

// 2. Why do we need methods?
// Let's start with something you already know.
type Rectangle struct {
	Width  int
	Height int
}

// Using a normal function
func area(r Rectangle) int {
	return r.Width * r.Height
}

// Using a method
func (r Rectangle) area() int {
	return r.Width * r.Height
}

// 3. Method syntax
// The general syntax is:
// func (receiver Type) methodName(parameters) ReturnType {
// 	// Method body
// }

// Method calling syntax
// variableName.MethodName(argument)

// VariablName means the name of the variable that holds a value of the receiver type.
// type Product struct {
//     Name  string
//     Price int
// }

// func (p Product) DiscountedPrice(discount int) int {
//     return p.Price - discount
// }

// You create a variable:
// product := Product{
//     Name:  "Laptop",
//     Price: 1000,
// }

// Here product is the variable name, and its type is Product.

// let's break down our example.
func (r Rectangle) perimeter() int {
	return 2 * (r.Width + r.Height)
}

// Component			Meaning
// func					Declare a function or method
// r 					Receiver name
// Rectangle			Receiver type
// (r Rectangle)		Receiver declaration
// perimeter			Method name
// ()					No additional parameters
// int					Retrun type
// return				Sends the result back

// The most important new concept here is the receiver.

// 4. What is a receiver?
// A receiver is a special parameter that associates a method with a particular type.
// func (r Rectangle) perimeter() int {
// 	return 2 * (r.Width + r.Height)
// }

// Here, r represents the rectangle value on which the method is called.
// For example:
// In main function.

// 5. Multiple values using the same method.
// One method can work with many values of the same type.
// Below main function.

// 6. Real-world backend example
// Imagine you're developing an e-commerce application.
type Product struct {
	Name     string
	Price    int
	Quantity int
}

func (r Product) totalPrice() int {
	return r.Price * r.Quantity
}

// 7. Important rules to remember
// Rule 1 -- Methods are declared outside the struct
type User struct {
	Name string
}

func (u User) Greet() {
	fmt.Println("Hello", u.Name)
}

// Rule 2 -- Receiver names are ordinary variable names
// Both declaration are valid.
// func (u User) Greet() {}
// func (user User) Greet() {}

// Go developers generally prefer short, meaningful recevier names.
// Type				Recommendation receiver
// User				u
// Product			p
// Rectangle		r
// BankAccount		a or ba
// Server			s

// Rule 3 -- Methods are called using dot notation.
// user.Greet()
// product.TotalPrice()
// rectangle.Area()

// Rule 4 -- A type can have multiple methods.
// For example, a rectangle could have:
// rectangle.Area()
// rectangle.Perimeter()
// rectangle.IsSquare()

// Rule 5 -- You can declare methods on eligible types defined in your own package.
// Go also supports methods on user-defined types based on integers, strings, slices and other types. We'll explore these later.

// 8. How the method executes
// Your variable
// product
// . Name = Laptop
// . Price = 1000

//										Method call
//										product.DiscountPrice(100)

// Receiver receivers a copy
// p Product
// . Name = Laptop
// . Price = 1000

//										Parameter receives the argument
//										discount = 100

// Method executes
// return p.Price - discount
// 1000 - 100 = 900

//									900
//									finalPrice
//									Returned value

func main() {
	r := Rectangle{
		Width:  10,
		Height: 5,
	}

	// Using a normal function
	fmt.Println("Using normal function:", area(r))
	// Output: 50

	// This works perfectly.
	// However, calculating the area is a behavior naturally associated with a rectangle.
	// Go allows us to express that relationship directly.

	// Using a method
	fmt.Println("Using method:", r.area())
	// Output: 50

	// Notice what changed.
	// Normal function					Method
	// func area(r rectangle) int		func (r Rectangle) area() int
	// area(r)							r.area()

	// Both perform the same calculation.
	// The method makes the realtionship between the rectangle and its behavior explicit.

	r.perimeter()

	rect := Rectangle{
		Width:  20,
		Height: 10,
	}

	fmt.Println(rect.perimeter())
	// when you call rect.perimeter(), the receiver r receives a copy of rect.

	// Inside the method:
	// r.Width = 20
	// r.Height = 10

	// Therefore, the calculation becomes:
	// return 20 * 10

	// Which return 200.
	// We'll explore exacly how copying works when we study value and pointer receivers.

	r1 := Rectangle{Width: 10, Height: 5}
	r2 := Rectangle{Width: 20, Height: 4}
	r3 := Rectangle{Width: 7, Height: 3}

	fmt.Println(r1.area())
	fmt.Println(r2.area())
	fmt.Println(r3.area())

	// Output:
	// 50
	// 80
	// 21

	// How Go evaluates each call
	// Method call			Receiver's width	Receiver's height	Result
	// r1.area()			10					5					50
	// r2.area()			20					4					80
	// r3.area()			7					3					21

	// We write the method once and reuse it with different rectangles.

	product := Product{
		Name:     "Laptop",
		Price:    100000,
		Quantity: 7,
	}

	totalPrice := product.totalPrice()
	fmt.Println("Product Name:", product.Name)
	fmt.Println("Total price: ", totalPrice)

	// Output:
	// Laptop
	// 700000

	// Here, the product struct stores the data, and totalPrice() defines how to calculate the total.
	// This is useful in backend development because we can keep business logic close to the data it operates on.
	// Business logic means the rules and calculations that determine how an application works.

	user := User{
		Name: "Bishan",
	}

	user.Greet()
}
