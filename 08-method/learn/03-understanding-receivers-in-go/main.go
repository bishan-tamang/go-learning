package main

import (
	"fmt"
)

// Learning objectives
// By the end of this lesson, you should understand:
// - What a receiver is.
// - Why receivers are needed.
// - How Go passes values to receivers.
// - Receiver naming conventions.
// - The difference between receivers and parameters.
// - How one method calls another method.
// - Rules and restrictions for declaring receivers.

// 1. What is receiver?
// A receiver is a special parameter that associates a method with a particular type.

// Consider this example:
type Student struct {
	Name string
	Age  int
}

func (s Student) Introduce() {
	fmt.Printf("My name is %s.\n", s.Name)
}

// Focus on this part:
// (s Student)

// This is the receiver declaration.
// Component 			Meaning
// s					Receiver variable
// Student 				Receiver type
// (s Student)			Receiver declaration
// Introduce()			Method name and parameter list

// This receiver allows the method to access the data of the value on which it is called.

// 2. How does a receiver work?
// Consider this complete program.
type Product struct {
	Name     string
	Price    float64
	Quantity int
}

func (p Product) DisplayProduct() {
	fmt.Printf("\nProduct Name: %s\n", p.Name)
	fmt.Printf("Product Price: %.2f\n", p.Price)
	fmt.Printf("Product Quantity: %d\n", p.Quantity)

	// Output:
	// Product Name: Laptop
	// Product Price: 499
	// Product Quantity: 25
}

// step-by-step execution
// Step 1 - Create a struct value
// product := Product{
// 		Name:     "Laptop",
// 		Price:    499,
// 		Quantity: 25,
// 	}

// The variable product contains three fields.
// Field 			Value
// Name				Laptop
// Price			499
// Quantiry			25

// Step 3 - Pass the value to the receiver
// func (p Product) DisplayProduct()

// The receiver s receive a copy of product.

// Step 4 - Access the fields
// p.Name
// p.Price
// p.Quantity

// The method access the fields through its receiver.
//					   						product
//										Product value

// 									product.DisplayProduct()

//									Receivers receives a copy

// 					p.Name = "Laptop"		p.Price = 499 		p.Quantiry = 25

// 								Print product information

// The important things to understand is that product and p are seperate variable containing the same field value in this example.

// 3. A receiver behaves like a parameter
// This is one of the most important concepts in Go methods.

// Consider a normal function.
func Introduce(s Student) {
	fmt.Println(s.Name)
}

// Calling it:
// Introduce(student)

// Now consider a method.
func (s Student) Introduction() {
	fmt.Println(s.Name)
}

// Calling it:
// student.Introduction()

// Both receive the studnet value.
// Function							Method
// func Introduce(s Student)		func (s Student) Introduction()
// Introduce(student)				student.Introduction()
// Ordinary parameter				Receiver parameter

// You can think of the receiver as a special input to the method.
// Go also allows the following syntax for this method.
// student.Introduction(student)

// This is called a method expresson. We'll study it in details in lesson 14.
// For now, remember that the receiver receives the value used to call the method.

// 4. Does the receiver name need to match the variable name?
// No, the receiver name doesn't need to match the variable name.

type User struct {
	Name string
}

func (u User) Greet() {
	fmt.Println("Hello", u.Name)
}

// You can call this method using different variable names.
// user := User{Name: "Bishan"}
// customer := User{Name: "Ram"}
// admin := User{Name: "Sita"}

// user.Greet()
// customer.Greet()
// admin.Greet()

// Output:
// Hello Bishan
// Hello Ram
// Hello Sita

// What happens during each call?
// Method call			Value received by u 			u.Name
// user.Greet()			Copy of user					Bishan
// customer.Greet()		Copy of customer				Ram
// Admin.Greet()		Copy of admin					Sita

// Thre receiver name u  exist inside the method. It doesn not depend on the variable name used by the caller.

// 5. Receiver naming conventions
// Technically, you can use any valid variable as a recever name.
// All of these declaration are valid alternatives.

// func (u User) Greet() {}
// func (user User) Greet() {}
// func (x User) Greet() {}
// func (this User) Greet() {}

// However, Go developers generally use short, meaningful receiver names.
// Recommended naming
// Type					Recommended receiver
// user					u
// student				s
// employee				e
// product				p
// rectangle			r
// account				a
// bankAccount			b or ba
// userService			s or us
// userRepository		r or ur
// httpServer			s

// Avoid using this and self
// Language such as	 java and python use specail conventious such as this and self.
// Go receiver are ordinary named parameters, so, these names are unnecessary.

// Less idomatic
// func (this Employee) AnnualSalary() int {
//     return this.MonthlySalary * 12
// }

// Idiomatic Go
// func (e Employee) AnnualSalary() int {
//     return e.MonthlySalary * 12
// }

// Keep receiver names consistent
// Avoid
// func (e Employee) AnnualSalary() int {
//     return e.MonthlySalary * 12
// }

// func (emp Employee) GetBonus() int {
//     return emp.Bonus
// }

//	func (employee Employee) GetName() string {
//	    return employee.Name
//	}

// Prefer
// func (e Employee) AnnualSalary() int {
//     return e.MonthlySalary * 12
// }

// func (e Employee) TotalIncome() int {
//     return e.AnnualSalary() + e.Bonus
// }

//	func (e Employee) HasBonus() bool {
//	    return e.Bonus > 0
//	}

// Use the same receiver name consistently accross methods belonging to the same type.

// 6. Reciver vs Regular parameters
// A method can have both a receiver and ordinary parameters.
type Products struct {
	Name  string
	Price int
}

func (p Products) CalculateTotal(quantity int) int {
	return p.Price * quantity
}

// Calling the method:
// product := Product{
//     Name:  "Keyboard",
//     Price: 2500,
// }

// total := product.CalculateTotal(3)

// fmt.Println(total)

// Output: 7500

// Let's investigate where the data comes from.
// Expression			Value		Source
// p.Name				Keyboard	Receiver
// p.Price				2500		Receiver
// quantity				3			Regular Parameters
// p.Price * quantiry	7500		Calculation

// Key differences
// Feature				Receiver									Regular parameter
// Position				Before method name							After method name
// Purpose				Associated method with a typ				Supplies additional input
// Number allows		Exactly one per method						Zero or more
// Example				(p Products)								(quantity int)
// Supplied through		products.									(3)

// Multiple regular parameters
// func (p Products) FinalPrice(quantity int, discount int) int {
// 	return (p.Price - discount) * quantity
// }

// Because both parameters have the same type, we can simplify the declaration.
func (p Products) FinalPrice(quantity, discount int) int {
	return (p.Price - discount) * quantity
}

// Usage:
// fmt.Println(products.FinalPrice(3, 500))

// Output: 6000

// 7. Calling one method from another using the receiver
type Employee struct {
	Name          string
	MonthlySalary int
	Bonus         int
}

func (e Employee) AnnualSalary() int {
	return e.MonthlySalary * 12
}

func (e Employee) TotalIncome() int {
	return e.AnnualSalary() + e.Bonus
}

// Focus on this lineL
// return e.AnnualSalary() + e.Bonus

// The receiver can access both fields and methods.
// e.Name			// Field
// e.MonthlySalary	// Field
// e.Bonus			// Field
// e.AnnualSalary	// Method

// Execution flow
// employee.TotalIncome() -> TotalIncome receives employee data	-> e.AnnualSalary() - > 100000 * 12 -> Return 1200000	->  1200000 + 20000 -> Return 1220000

// Why is this useful?
// Imagine your company changes how annual salary is calculated.
// You only need to udpate AnnualSalary(). Every method that calls it automatically uses the updated calculation.
// This impoves maintainability and reduces duplicate logice.

// 8. Receiver scope
// Scope means the region of code where a variable is accessible.
// A receiver is accessible within its methods body.
type users struct {
	Name string
}

func (u users) Greet() {
	fmt.Println(u.Name) // Valid
}

// func main() {
// 	fmt.Println(u.Name) // Compilation error
// }

// The second statement produces an error because u is not declared inside main() or in an enclosing scope.

// Each method has its own receiver variable.
// func (u User) Greet() {
//     fmt.Println(u.Name)
// }

// func (u User) Display() {
//     fmt.Println(u.Name)
// }

// Although both receivers are neamed u, but they are separated local variables.

// 9. Can a receiver be unnamed?
// Yes, go allows unnamed receivers when the method does not  need to access receiver data.
type Server struct{}

func (Server) Version() string {
	return "1.0.0"
}

// Notice the declaration:
// func (Server) Version() string

// The receiver type is present, but the receiver name is unnamed.
// This can be useful when implementing interfaces with methods that don't require any stored data.
// For a simple standalone version function, an ordinary function or constant might also be a better desgin.

// 10. Types of Receiver in Go
// There are two main receiver forms you need to understand.
// A. Value Receiver
// func (u User) Display() {
//     fmt.Println(u.Name)
// }

// A value receiver receives a copy of the value.

// B. Pointer receiver
// func (u *User) UpdateName(name string) {
//     u.Name = name
// }

// A pointer receiver receives a copy of a pointer to the value.
// A pointer is a value that holds the memmory address of another variable.

// Feature													Value receiver				Pointer receiver
// Syntax													(u User)					(u *User)
// Receives													Copy of the value			Copy of the pointer
// Can directly update original string or integer field		No							Yes, with a valid pointer
// Upcomming lesson											Lesson 4					Lesson 5

// A copied struct can still share underlying data through field such as slices, maps and pointers.

// 11. Important receiver rules
// Rule 1 - A method must have exactly one receiver
// Valid:
// func (u User) Display() {}

// Invalid:
// func (u User, p Product) Dsiplay() {}

// If another value is required, pass it as an regular parameter.
// func (u User) Buy(p Product) {}

// Rule 2 - The receiver base type must be defined in the same package
// Suppose you import the time package.
// You cannot directly add a method to time.Time.
// func (t time.Time) Display() {
// 	fmt.Println(t)
// }

// This produces a compilation error.
// You can defined you own type or use composition insted.

// Rule 3 - You can't directly define methods on build-in types
// Invalid:
// func (n int) Double() int {
// 	return n * 2
// }

// However, you can define you own type based on int.
type Number int

func (n Number) Double() int {
	return int(n * 2)
}

// Usage:
// Below main function
// We'll cover this properly in Lesson 7.

// Rule 4 - A field and a directly declared method can't have the same name
// type User struct {
//     Name string
// }

//	func (u User) Name() string {
//	    return u.Name
//	}

// Go does not allow this naming conflict.
// A valid alternative would be:
func (u User) DisplayName() string {
	return u.Name
}

// Rule 5 — Receiver methods must be declared at package level
// You cannot declare a method inside main() or another function.

// 12. Common beginner mistakes
// Mistake 1 — Forgetting the receiver when accessing fields
// Incorrect
// func (e Employee) AnnualSalary() int {
//     return MonthlySalary * 12
// }

// Correct
func (e Employee) AnnualSalarys() int {
	return e.MonthlySalary * 12
}

// Mistake 2 — Using the type name instead of the receiver
// Incorrect
// func (e Employee) AnnualSalary() int {
//     return Employee.MonthlySalary * 12
// }

// Correct
// func (e Employee) AnnualSalary() int {
//     return e.MonthlySalary * 12
// }

// Mistake 3 — Forgetting parentheses when calling another method
// Incorrect
// func (e Employee) TotalIncome() int {
//     return e.AnnualSalary + e.Bonus
// }

// Correct
// func (e Employee) TotalIncome() int {
//     return e.AnnualSalary() + e.Bonus
// }

// There is an important difference.
// Expression				Meaning
// e.AnnualSalary			A function value associated with e
// e.AnnualSalary()			Calls the method and returns its result

func main() {
	student := Student{
		Name: "Bishan",
		Age:  22,
	}

	student.Introduce()

	product := Product{
		Name:     "Laptop",
		Price:    499,
		Quantity: 25,
	}

	product.DisplayProduct()

	Introduce(student)
	student.Introduction()

	user := User{Name: "Bishan"}
	customer := User{Name: "Ram"}
	admin := User{Name: "Sita"}

	user.Greet()
	customer.Greet()
	admin.Greet()

	products := Products{
		Name:  "Keyboard",
		Price: 2500,
	}

	total := products.CalculateTotal(3)

	fmt.Println(total)

	fmt.Println(products.FinalPrice(3, 500))

	employee := Employee{
		Name:          "Bishan",
		MonthlySalary: 100000,
		Bonus:         20000,
	}

	fmt.Println("Total Income: ", employee.TotalIncome())
	// Output:
	// Total Income:  1220000

	server := Server{}

	fmt.Println(server.Version())
	// Output: 1.0.0

	n := Number(10)

	fmt.Println(n.Double())
}
