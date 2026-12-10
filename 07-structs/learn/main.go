package main

import "fmt"

// Structs are one of the most important Go concepts for backend development. You use them to represent real-world entities such as users, products, order,
// payments, API requests and database records.

// 1. What is struct?
// A struct is a user-defined data type that allows you to group multiple related fields into one structure.

// Let's understand this with a real-world example.

// Imagine you want to store infromation about an employee.

// An employee has:
// . ID
// . Name
// . Age
// . Department
// . Salary

// Without structs, you might write:
func withoutStruct() {
	employeeID := 101
	employeeName := "Ram"
	employeeAge := 25
	employeeDepartment := "IT"
	employeeSalary := 50000.0

	fmt.Println(employeeID, employeeName, employeeAge, employeeDepartment, employeeSalary)
}

// This works, but imagine managining 100 employees.
// You would need many separate variables. It become difficult to organized and manage the infromation.

// A struct solves this problem by grouping related information together.
type Employee struct {
	ID         int
	Name       string
	Age        int
	Department string
	Salary     float64
}

// Let's understand each part
// Code				Meaning
// type				Defines a new type
// Employee			Name of our struct
// struct 			Declares a struct
// ID				A field
// int				Field's data type
// Name				Another field
// string			Field's data type

// Think of it like this:
// Employee struct
// ID				int
// Name				string
// Age				int
// Department		string
// Salary			float64

// One Employee type contaning five realted fields.

// Important: Defining a struct does not automatically create an employee. It only defines the structure that employee data will follow.

// 2. Creating structs - the three method you need
// Method A: Struct literal with name fields
// This is the most you'll use most often.
// Syntax:
// variable := StructName {
// 	FieldName: value,
// 	FieldName: Value,
// }

// Example:
type Person struct {
	Name string
	Age  int
	City string
}

func structLiteral() {
	person1 := Person{
		Name: "Bishan",
		Age:  22,
		City: "Lalitpur",
	}

	fmt.Println(person1.Name)
	fmt.Println(person1.Age)
	fmt.Println(person1.City)
}

// Output:
// Bishan
// 22
// Lalitpur

// How this work?
// person1 := Person{
// 	Name: "Bishan",
// 	Age: 22,
// 	City: "Lalitpur",
// }

// . person1 - Variable Name.
// . Person - Struct type.
// . {} - contains the field values.
// . Name: "Bishan" - Assign a value to the Name field.

// Why use this method?
// . Create and initializes s struct in one step.
// . Easy to read.
// . You don't need to remember the order of field.
// . You can initialize only the fields you need; other fields get zero values.

// For example:
// person1 := Person{
// 	Name: " Bishan",
// }

// Here, Age become 0 and City becomes "".

// Method B: Zero-Value Struct
// This method creates an empty struct variable frist. You can assign values later.

// Syntax: var variable StructName

// For example:
func zeroValueStruct() {
	var person Person

	// Assign value later
	person.Name = "Bishan"
	person.Age = 22
	person.City = "Lalitpur"

	fmt.Println(person.Name)
	fmt.Println(person.Age)
	fmt.Println(person.City)
}

// What happens when you create this?
// var person Person

// Go automatically assigns zero values to all fields.
// Field			Zero Value
// Name				""
// Age				0
// City				""

// For example:
// var person Person

// fmt.Println(person.Name)	// ""
// fmt.Println(person.Age)	// 0
// fmt.Println(person.City)	// ""

// When should you use this?
// When you want to create a struct first and fill in its infromation later.

// Method C: Pointer Struct Literal
// This method creates a struct and give you a pointer to it.

// Syntax:
// variable := &StructName {
// 	FieldName: value,
// }

// For example with a pointer - Pointer struct literal
// Now look at this:
func pointerStructLiteral() {
	person := &Person{
		Name: "Bishan",
		Age:  22,
	}

	// Notice the & before Person.
	// What happens?
	// . Person{} creates a struct value.
	// . & gets the address of the struct.
	// . person stores a pointer to the struct.
	// . Its type is *Person.

	// You can check its type:
	fmt.Printf("%T\n", person)

	// Output: *main.Person

	// You can still modify and access its fields:
	person.Name = "Ram"
	person.Age = 25

	fmt.Println(person.Name)
	fmt.Println(person.Age)

	// Output:
	// Ram
	// 25

	// Why this work?
	// Go automatically allows you to access struct fields through a pointer.

	// These two statements are equivalent:
	// person.Age = 25

	// 		or

	// (*person).Age = 25
}

// The real difference: Passing structs to functions.
// This is where pointer become especially useful.
// Imagine you want a function to update a student's name.

// A. Without pointer
type Student struct {
	Name string
	Age  int
}

func updateName(student Student) {
	student.Name = "Ram"

	fmt.Println(student.Name) // Output: Ram
}

// B. With Pointer
type Students struct {
	Name string
	Age  int
}

func updateNames(students *Students) {
	students.Name = "Ram"
}

// 3. Accessing and Updating Struct Fields
// Once you create a struct, you can access and update its fields using the dot (.) operator.

// A. Accessging Struct Fields
// Accessgin means, retrieving or reading a field's value.

// Syntax:
// variableName.FieldName

// Example:
func accessgingStructField() {
	person := Person{
		Name: "Bishan",
		Age:  22,
		City: "Lalitpur",
	}

	// Access fields
	fmt.Println(person.Name)
	fmt.Println(person.Age)
	fmt.Println(person.City)

	// Output:
	// Bishan
	// 22
	// Lalitpur
}

// B. Updating Struct fields
// Updating means changing an existing field's value.

// Syntax
// variableName.FieldName = newValue

// Example:
func updatingStructField() {
	person := Person{
		Name: "Bishan",
		Age:  22,
		City: "Lalitpur",
	}

	// Update fields
	person.Name = "Mamita"
	person.Age = 21
	person.City = "Diktel"

	fmt.Println(person.Name)
	fmt.Println(person.Age)
	fmt.Println(person.City)

	// Output:
	// Mamita
	// 21
	// Diktel
}

// Important:
// Opeartion			Meaning				Example
// Accessing			Reading a field		person.Name
// Updating				Changing a field	person.Name = "Ram"

// Remember: You can use the dot (.) operator to access and update struct fields, whether you have a noraml struct variable or a pointer to a struct.

// 4. Comparing Struct
// Go allows you to compare two struct values using:
// . == - Checks whether two structs are equal.
// . != - Checks whether two structs are different.

// A. Comparing struct using ==
func equal() {
	person1 := Person{
		Name: "Bishan",
		Age:  22,
		City: "Lalitpur",
	}

	person2 := Person{
		Name: "Bishan",
		Age:  22,
		City: "Lalitpur",
	}

	fmt.Println(person1 == person2)

	// Output: true
}

// Why?
// Go compares every field in both structs. Sine all coresponding field have equal values, the result is true.

// B. Comparing structs using !=
func notEqual() {
	person1 := Person{
		Name: "Bishan",
		Age:  22,
		City: "Lalitpur",
	}

	person2 := Person{
		Name: "Kailash",
		Age:  20,
		City: "Lalitpur",
	}

	fmt.Println(person1 != person2)

	// Output: true
}

// Why?
// At least one corresponding field has a different vaue, so the structs are not equal.

// C. Important: When can you compare structs?
// A struct is comparable using == and != only when all its fields have comparable type.

// Field type								Comparable?
// int										Yes
// string									Yes
// float64									Yes
// bool										Yes
// Array (if elements are comparable)		Yes
// Slice									No
// Map										No
// Function									No

// For example, a struct contaning a slice cannot be directly comparable using ==.

func main() {
	withoutStruct()
	structLiteral()
	zeroValueStruct()
	pointerStructLiteral()

	// Withour Pointer
	student := Student{
		Name: "Bishan",
		Age:  22,
	}

	updateName(student)

	fmt.Println(student.Name) // Output: Bishan

	// Why?
	// When you pass student to the function, Go copied the struct.

	// The function changes its own copy, not the original.

	// With Pointer
	students := &Students{
		Name: "Bishan",
		Age:  22,
	}

	updateNames(students)

	fmt.Println(students.Name) // Output: Ram

	// Why?
	// The function receives a pointer to the original struct.
	// Therefore, it can modify the origianl struct.

	accessgingStructField()
	updatingStructField()
	equal()
	notEqual()
}
