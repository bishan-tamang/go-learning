package main

import "fmt"

// 1. What is a function?
// A function is reusable block of code that perform a particular task.
func add(a, b int) int {
	return a + b
}

// 2. What is Method?
// A method is a function with a receiver that associates it with a particular type.
type Rectangle struct {
	Width  int
	Height int
}

func (r Rectangle) Area() int {
	return r.Width * r.Height
}

// 3. Function vs Method - Same problem
// Let's use Employee example.

// Approach A - Using a function
type Employee struct {
	Name          string
	MonthlySalary int
}

func annualSalary(e Employee) int {
	return 12 * e.MonthlySalary
}

// Approach B - Using a method
func (e Employee) AnnualSalary() int {
	return e.MonthlySalary * 12
}

// Both produce:
// 1200000

// What actually changed?
// Function declaration
// func annualSalary(e Employee) int

// Method declaration
// func (e Employee) AnnualSalary() int

// Function call
// annualSalary(employee)

// Method call
// employee.AnnualSalary()

// The Employee value moved from an ordinary parameter to the receiver position
// Both example receives a copy of the employee value.

// Key differences
// Feature												Function												Method
// Declaration											func annualSalary(e Employee) int						func (e Employee) AnnualSalary()
// Calling syntax										annualSalary(employee)									employee.AnnualSalary()
// Receiver												No														Yes
// Associated with a type								No receiver associated									Yes
// Can take parameters									Yes														Yes
// Can return multiple value							Yes														Yes
// Can modify original data through pointer				Yes														Yes
// Can directly satisfy interface method requirement	No														Yes
// Same name for different receiver types				No														Yes
// Pefromance											Depends on implementation								Depends on implementation

// There is no inherent performance advantage to choosing a method over a function.

// 5. Can methods also accept parameters?
// You, a method can have both a receiver and ordinary parameters.

// Consider a product discount calculator.
type Product struct {
	Name  string
	Price int
}

// Using a function
func discountPrice(p Product, discount int) int {
	return p.Price - discount
}

// Using a method
func (p Product) DiscountedPrice(discount int) int {
	return p.Price - discount
}

// Let's break down the method.
// Component					Purpose
// p Product					Receiver
// DiscountedPrice				Method name
// discount int					Input parameter
// int							Return type
// p.Price						Data from the receiver
// discount						Data supplied by the caller

// Important: A receiver provides the value the method operators on. Ordinary parameters privide additional infromation needed to perform that operation.

// 6. Can different types have methods with the same name?
// Yes, this is one important advantage of methods.
type Square struct {
	Side int
}

func (r Rectangle) Areas() int {
	return r.Width * r.Height
}

func (s Square) Areas() int {
	return s.Side * s.Side
}

// Both methods have exactly the same name.
// Go identifies which method to call using receiver's type.
// Receiver 		Method			Calculation
// Rectangle		Areas()			Width x Height
// Square			Areas() 		Side x Side

// What if we use function?
// The following code will produce a compilation error when declared in the same package.
// func Area(r Rectangle) int {
//     return r.Width * r.Height
// }

// func Area(s Square) int {
//     return s.Side * s.Side
// }

// Go does not support function overloading.
// Function overloading means defining multiple functions with the same name but different parameter lists in the same scope.

// With ordinary functions, we could instead write:
func RectangleArea(r Rectangle) int {
	return r.Width * r.Height
}

func SquareArea(s Square) int {
	return s.Side * s.Side
}

// Methods allow us to use the natural name Area() for both types.
// However, you also cannot declare two methods with the same name on the same receiver base type, even if their parameters differ.

// 7. When should you use a function?
// Use a function when an operation is independent of a particular type's behavior.
// Example 1 - Mathmatical operation
func Add(a, b int) int {
	return a + b
}

// Example 2- Temperature conversion
func CelsiusToFahrenheit(c float64) float64 {
	return c*9/5 + 32
}

// Example 3 — Comparing two values
func IsEven(n int) bool {
	return n%2 == 0
}

// 8. When should use a mathod?
// Use a method when an operation represents meaningful behavior assoicated with a type.
// Example 1 — User
type User struct {
	Name string
	Age  int
}

func (u User) IsAdult() bool {
	return u.Age >= 18
}

// Usage:
// user.IsAdult()

// Example 2 — Employee
func (e Employee) AnnualSalarys() int {
	return e.MonthlySalary * 12
}

// Usage:
// employee.AnnualSalary()

// Example 3 — Product
type Products struct {
	Name     string
	Price    int
	Quantity int
}

func (p Products) InStock() bool {
	return p.Quantity > 0
}

// Usage:
// product.InStock()

// Each operation describes something meaningful about its receiver.

// 9. Real-world Go backend example
// Imagine you're building e-commerce backend.
type Order struct {
	ID       int
	Price    int
	Quantity int
}

func (o Order) Subtotal() int {
	return o.Price * o.Quantity
}

func (o Order) Total(deliveryFee int) int {
	return o.Subtotal() + deliveryFee
}

func FormatCurrency(amount int) string {
	return fmt.Sprintf("NPR %d", amount)
}

// Why did we use both?
// Operation			Choice			Reason
// Subtotal()			Method			Uses order data
// Total()				Method			Represents order behavior
// FormatCurrency()		Function		Can format any monetary amount

// fmt.Sprintf() creates a formatted string and returns it, while fmt.Printf() prints the formatted text directly.
// Notice how Total() also calls Subtotal(). This is the same technique we discussed in your previous exercise.

// 10. Common mistakes beginners make
// . Creating a struct simply to group unrealted function.
// . Turning every function into a method.
// . Assuming methods are faster than function.
// . Assuming only methods can modify data.
// . Assuming method can't accept additional parameter.

func main() {
	// 1. Calling the function
	result := add(10, 20)
	fmt.Println(result)

	// Output: 30
	// A function can receive input through parameters, perform an operation and return a result.

	// 2. Calling the method
	r := Rectangle{
		Width:  10,
		Height: 5,
	}

	fmt.Println(r.Area())

	// Output: 50
	// The receiver is what makes a method different from an ordinary function.

	// 3. Calling them
	employee := Employee{
		Name:          "Bishan",
		MonthlySalary: 100000,
	}

	fmt.Println("Using a function:", annualSalary(employee))
	fmt.Println("Using a method:", employee.AnnualSalary())

	// 5. Calling them
	product := Product{
		Name:  "Keyboard",
		Price: 5000,
	}

	fmt.Println(discountPrice(product, 100))
	fmt.Println(product.DiscountedPrice(100))

	// Output:
	// 399
	// 399

	// Here, we assume the discount is valid fixed amount.

	// 6.
	rectangle := Rectangle{
		Width:  10,
		Height: 5,
	}

	square := Square{
		Side: 4,
	}

	fmt.Println(rectangle.Areas())
	fmt.Println(square.Areas())

	// Output:
	// 50
	// 16

	// 9.
	order := Order{
		ID:       101,
		Price:    1500,
		Quantity: 3,
	}

	subtotal := order.Subtotal()
	total := order.Total(100)

	fmt.Println("Subtotal:", FormatCurrency(subtotal))
	fmt.Println("Total:", FormatCurrency(total))

	// Output:
	// Subtotal: NPR 4500
	// Total: NPR 4600
}
