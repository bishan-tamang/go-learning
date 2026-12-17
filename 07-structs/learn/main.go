package main

import (
	"fmt"
)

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
func updateNames(student *Student) {
	student.Name = "Ram"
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

// 5. Slice of Structs
// This is one of the most important struct concepts for backend development.

// Why?
// Imagine you're building an Employment Management System.
// You want to store infromation about 100 employees.

// You already know how to create one employee:
// employee1 := Employee{
// 	ID:         101,
// 	Name:       "Bishan",
// 	Age:        22,
// 	Department: "IT",
// 	Salary:     10000.00,
// }

// But how do you store multiple employees together?

// You could create:
// employee1 := Employee{ID: 101, Name: "Bihsan", Age: 22, Department: "IT", Salary: 10000.00}
// employee2 := Employee{ID: 101, Name: "Bihsan", Age: 22, Department: "IT", Salary: 10000.00}
// employee3 := Employee{ID: 101, Name: "Bihsan", Age: 22, Department: "IT", Salary: 10000.00}

// But this isn't suitable when you have hundreds of employees.

// Solution: Slice of Structs
// 5.1 What is a slice of structs?
// A slice of structs is simply a slice that stores multiple struct values.

// For example:
func sliceOfStruct() {
	employees := []Employee{
		{ID: 101, Name: "Bishan", Age: 22, Department: "IT", Salary: 10000.00},
		{ID: 102, Name: "Kailash", Age: 20, Department: "Finance", Salary: 11000.0},
	}

	fmt.Println(employees)
}

// Let's visualize it.
// employees - []Employee
// Index 0			Employee
// ID				101
// Name				Bishan
// Age				22
// Department		IT
// Salary			10000.00

// Index 1			Employee
// ID				102
// Name				Kailash
// Age				20
// Department		Finance
// Salary			11000.0

// Onc slice contaning three Employees struct values.

// Notice:
// . []Employee means a slice of Employee.
// . Each element is an Employee struct.
// . Every employee has its own ID, Name, Age, Department and Salary.

// 5.2 Accessing struct values inside a slice
// You already know how to access slice elements using indexs.
// You also know how to access struct field using the dot (.) operator.

// We simply combine them:
// fmt.Println(employees[0].Name)
// fmt.Println(employees[1].Name)

// Output:
// Bishan
// Kailash

// Understand this expression:
// employees[0].Name

// . employees - slice name.
// . [0] - first element.
// . Name - Name field of that employee

// This combination is extremely important. You'll use it frequently in real Go applications.

// 5.3 Display all employees using a loop
// Instance of printing every elements manually, use range.
func displayEmployees(employees []Employee) {
	fmt.Println("\n--- Employee List ---")

	for _, employee := range employees {
		fmt.Println("ID: ", employee.ID)
		fmt.Println("Name: ", employee.Name)
		fmt.Println("Age: ", employee.Age)
		fmt.Println("Department: ", employee.Department)
		fmt.Println("Salary: ", employee.Salary, "\n")
	}
}

// Output:
// --- Employee List ---
// ID:  101
// Name:  Hari
// Age:  20
// Department:  IT
// Salary:  1000

// ID:  102
// Name:  Ram
// Age:  25
// Department:  Busiess
// Salary:  10000

// ID:  103
// Name:  Sita
// Age:  18
// Department:  Digital Marketing
// Salary:  1000

// ID:  104
// Name:  Gita
// Age:  22
// Department:  Sales
// Salary:  10000

// Notice the function parameter:
// func displayEmployees(employees []Employee)

// We are passing a slice of Employee structs into the function.
// This is how you start building reusable functionality.

// 5.4 Adding employees using append()
// You already know append() from slices.

// The same function works with slices of structs
func addingEmployees() {
	employees := []Employee{
		{ID: 101, Name: "Hari", Age: 20, Department: "IT", Salary: 1000.00},
		{ID: 102, Name: "Ram", Age: 25, Department: "Busiess", Salary: 10000.00},
		{ID: 103, Name: "Sita", Age: 18, Department: "Digital Marketing", Salary: 1000.00},
		{
			ID:         104,
			Name:       "Gita",
			Age:        22,
			Department: "Sales",
			Salary:     10000.00,
		},
	}

	newEmployee := Employee{
		ID:         104,
		Name:       "Sham",
		Age:        26,
		Department: "IT",
		Salary:     1000.00,
	}

	employees = append(employees, newEmployee)

	fmt.Println(employees)
}

// output:
// [{101 Hari 20 IT 1000} {102 Ram 25 Busiess 10000} {103 Sita 18 Digital Marketing 1000} {104 Gita 22 Sales 10000} {104 Sham 26 IT 1000}]

// The important part:
// employees = appand(employees, newEmployee)

// It adds a new Employee struct to the slice.

// 5.5 Updating employees
// Let's say you want to update Ram's age.

// You can use a loop to find the employee.
func updateEmployeeAge(employees []Employee, id int, newAge int) {
	for i := range employees {

		if employees[i].ID == id {
			employees[i].Age = newAge
			return
		}
	}
}

// Call it:
// updateEmployeeAge(employees, 101, 26)

// Why use:
// employees[i].Age = newAge

// Instead of:
// employee.Age = newAge

// Because employee from a range loop is a copy of the current struct value. Using the index let's us modify the actual element in the slice.

// Important: Passing a slice to a function copies the slice descriptor, not the entire underlying array.
// Therefore, updating existing elements through the slice parameter modifies the shared underlying array.

// 5.6 Searching for an employee
// Another common real-world operation.

func findEmployee(employees []Employee, id int) {

	for _, employee := range employees {
		if employee.ID == id {
			fmt.Println("\nID: ", employee.ID)
			fmt.Println("Name: ", employee.Name)
			fmt.Println("Age: ", employee.Age)
			fmt.Println("Department: ", employee.Department)
			fmt.Println("Salary: ", employee.Salary)
			return
		}
	}

	fmt.Println("Employee not found.")
}

// Call:
// findEmployee(employees, 102)

// This is similar to serching for a key in a map, except here we searching through a slice.

// 5.7 Removing an employee
// You already learned how to remove elements from slice.
// Let's apply that knowledge.
func removeEmployee(employees []Employee, id int) []Employee {
	for i := range employees {
		if employees[i].ID == id {
			employees = append(employees[:i], employees[i+1:]...)

			return employees
		}
	}

	return employees
}

// Call:
// employees = removeEmployee(employees, 102)

// This remove the employee whose ID is 102.

// Notice why we return the slice:
// return employees

// Because removing an elements changes the slice length. We need to received the updated slice.

// 5.8 Common mistake and best practices
// Mistake														Better approach
// Using separate variables for every employee					Use []Employee
// Printing every element manually								Use range
// Updating a range variable instead of the slice element		Use employees[i]
// Forgetting to assign the returned slice after removal		Use employees = removeEmployee(...)
// Duplicating search logic everywhere							Create reusable functions
// Using unclear function names									Use names like addEmployee, findEmployee

// 6. Map of Structs
// 6.1 Why do we need a map of structs?
// Imagine you're building an Employee Management System.

// You have three employees:
// Previously, you stored employees using slice:
// employees := []Employee{
//     {ID: 101, Name: "Ram", Department: "IT", Salary: 50000},
//     {ID: 102, Name: "Sita", Department: "HR", Salary: 45000},
//     {ID: 103, Name: "Hari", Department: "Finance", Salary: 60000},
// }

// What if you want to find employee ID 102?
// You need to loop through the slice and check each employee.
// for _, employee := range employees {
//     if employee.ID == 102 {
//         fmt.Println(employee.Name)
//     }
// }

// This works perfectly.
// But Go maps offer another approach.
// You can use an employee's ID as the map key and store theri complete Employee struct as the value.

// 6.2 What is a map of structs?
// A map of structs means storing struct values inside a map using keys.
// Think of a employee ID as a key and employee infromation as its value.

// Understand the structure:
// employees - map[int]Employee

// Key: 101					Employee value
// ID: 101
// Name: Ram
// Department: IT
// Salary: 50000

// Key: 102					Employee value
// ID: 102
// Name: Sita
// Department: HR
// Salary: 45000

// Key: 103					Employee value
// ID: 103
// Name: Hari
// Department: Finance
// Salary: 60000

// The syntax:
// map[int]Employee

// . map - creates a map
// . [int] - key data type
// . Employee - value data type

// Notice that the value is an entire struct, not just a string or integer.

// 6.3 Creating a map of structs
// Syntax:
// map[keyType]StructName

// Example:
func createMapOfStruct() {
	employees := map[int]Employee{
		101: {
			ID:         101,
			Name:       "Ram",
			Age:        25,
			Department: "IT",
			Salary:     50000.00,
		},
		102: {
			ID:         102,
			Name:       "Sita",
			Age:        23,
			Department: "HR",
			Salary:     45000.99,
		},
		103: {
			ID:         103,
			Name:       "Hari",
			Age:        28,
			Department: "Finance",
			Salary:     35000.99,
		},
	}

	fmt.Println(employees)
}

// Let's understand:
// Code					Meaning
// map					Creates a map
// int					key data type
// Employee				Value data type
// 101					Employee ID used as key
// {ID: 101, ...}		Employee struct value

// Think of the struct like this:
// employees - map[int]Employee

// Key: 101					Employee value
// ID: 101
// Name: Ram
// Department: IT
// Salary: 50000.00

// Key: 102					Employee value
// ID: 102
// Name: Sita
// Department: HR
// Salary: 45000.99

// Key: 103					Employee value
// ID: 103
// Name: Hari
// Department: Finance
// Salary: 35000.99

// 6.4 Accessing employee infromation
// This is where maps become convenient.

func accessginEmployeeInfromation() {
	employees := map[int]Employee{
		101: {
			ID:         1,
			Name:       "Bishan",
			Age:        22,
			Department: "IT",
			Salary:     50000.00,
		},
		102: {
			ID:         2,
			Name:       "Mamita",
			Age:        21,
			Department: "HR",
			Salary:     49000.99,
		},
	}

	employee := employees[102]

	fmt.Println(employee.Name)
	fmt.Println(employee.Age)
	fmt.Println(employee.Department)
	fmt.Println(employee.Salary)

	// Output:
	// Mamita
	// 21
	// HR
	// 49000.00

	// You don't need to loop through all employees to find ID 102.
	// You can access the employee directly using the key.

	// You can also access a field directly:
	fmt.Println(employees[101].Name) // Output: Bishan
}

// 6.5 Checking whether an employee exist using comma-ok
// Remember your previous Go maps lesson?

// You learned:
// value, ok := myMap[key]

// The same concept works with struct values.
func commaOK() {
	employees := map[int]Employee{
		101: {
			ID:         1,
			Name:       "Bishan",
			Age:        22,
			Department: "IT",
			Salary:     50000.00,
		},
		102: {
			ID:         2,
			Name:       "Mamita",
			Age:        21,
			Department: "HR",
			Salary:     49000.99,
		},
	}

	if employee, ok := employees[102]; ok {
		fmt.Println("Employee found!")
		fmt.Println(employee.Name)
	} else {
		fmt.Println("Employee not found.")
	}

	// Why use ok?
	// Because if an employee doesn't exist, Go returns the zero value of the struct.
	// The zero value alone cannot reliably tell you whether the employee exists.

	if employee, ok := employees[999]; ok {
		fmt.Println("Employee found!")
		fmt.Println(employee.Name)
	} else {
		fmt.Println("Employee not found.")
	}

	// employee gets an empty Employee stuct.
	// ok becomes false.

	// Always use ok when you need to check whether a key exists.
}

// 6.6 Adding employees
// Adding a new employee is simple.
func adddingEmployees() {
	employees := map[int]Employee{
		101: {
			ID:         1,
			Name:       "Bishan",
			Age:        22,
			Department: "IT",
			Salary:     50000.00,
		},
		102: {
			ID:         2,
			Name:       "Mamita",
			Age:        21,
			Department: "HR",
			Salary:     49000.99,
		},
	}

	employees[103] = Employee{
		ID:         3,
		Name:       "Sophia",
		Age:        19,
		Department: "HR",
		Salary:     25000.99,
	}

	fmt.Println(employees)

	// This adds a new key-value pair.
}

// 6.7 Updating employee information
// You can update the entire struct.
func updatingEmployee() {
	employees := map[int]Employee{
		101: {
			ID:         1,
			Name:       "Bishan",
			Age:        22,
			Department: "IT",
			Salary:     50000.00,
		},
		102: {
			ID:         2,
			Name:       "Mamita",
			Age:        21,
			Department: "HR",
			Salary:     49000.99,
		},
	}

	fmt.Println("Before update: ", employees)

	employees[101] = Employee{
		ID:         101,
		Name:       "Ram",
		Age:        25,
		Department: "Finance",
		Salary:     41000.00,
	}

	fmt.Println("After update: ", employees)

	// Or update a specific field.
	// Here is an important difference from slice.

	// You cannot directly modify a field of a struct stored as a map value.
	// employees[101].Salary = 70000.00 // This does not compiled

	// Why?
	// Map values are not directly addressable:
	// Instead, use this approach:
	employee := employees[101]

	employee.Salary = 70000.00

	employees[101] = employee

	fmt.Println("Update specific field: ", employees)

	// Three steps:
	// 1. Get the employee from the map.
	// 2. Update the employee's field.
	// 3. Store the updated employee back into the map.

	// Remember this rule. It is a very common Go mistake.
}

// 6.8 Deleting an employee
// You already learned delete() from maps.
// It works exactly the same way.
func deleteEmployee() {
	employees := map[int]Employee{
		101: {
			ID:         1,
			Name:       "Bishan",
			Age:        22,
			Department: "IT",
			Salary:     50000.00,
		},
		102: {
			ID:         2,
			Name:       "Mamita",
			Age:        21,
			Department: "HR",
			Salary:     49000.99,
		},
		103: {
			ID:         3,
			Name:       "Ram",
			Age:        25,
			Department: "Finance",
			Salary:     41000.00,
		},
	}

	delete(employees, 102)

	// This removes employee ID 102 from the map.
}

// 6.9 Passing a map of structs to functions.
// You can pass a map of structs to functions just like a normal map.
func displayEmployee(employees map[int]Employee) {
	for id, employees := range employees {
		fmt.Println("ID: ", id)
		fmt.Println("Name: ", employees.Name)
		fmt.Println("Age: ", employees.Age)
		fmt.Println("Department: ", employees.Department)
		fmt.Println("Salary: ", employees.Salary)
	}
}

// One important things: maps are reference-like. When you pass a map to a function, the function can update its entire, and those changes are visible to the caller.

// 6.10 Slice of structs vs Map of structs
// This is one important to understand before building projects.

// Feature				Slice of Structs			Map of Structs
// Declearation			[]Employee					map[int]Employee
// Access				Index						Key
// Search by ID			Loop						Direct lookup
// Add					append()					Assign key
// Delete				Slice operations			delect()
// order				Preserve elements order		No guaranted order

// When should you use each?
// . Use a slice when you need an ordered collection or want to process all records in sequence.
// . Use a map when you frequently look up records using an unique key, such as an employee ID.

// In real backend applications, you'll encounter both.

// 7. Nested Structs
// 7.1 What is nested struct?
// A nested struct means using one struct as a field inside another struct.

// Let's understand with a real-world example.
// Imagine you're building a User Management System

// A User has:
// . ID
// . Name
// . Email
// . Address

// The address itself has:
// . City
// . Country
// . Street

// You could put all these field inside one struct.
// type User struct {
// 	ID      int
// 	Name    string
// 	Email   string
// 	City    string
// 	Country string
// 	street  string
// }

// This works, but imagine your user has more information:
// . Personal address
// . Office address
// . Billing address
// . Shippig address

// The struct become difficult to organize.

// A better approach is to create a seperate Address struct and use it indise User.

// 7.2 Creating you first nested struct
// First, define the Address struct:
type Address struct {
	Street  string
	City    string
	Country string
}

// Now define the User struct:
type User struct {
	ID      int
	Name    string
	Email   string
	Address Address
}

// Look carefully at this field:
// Address Address

// The first Address is the field name.
// The second Address is the struct type.
// In simple word, the User struct conatins another struct called Address.

// 7.3 Creating a nested struct variable
func nestedStructVaraiable() {
	user1 := User{
		ID:    101,
		Name:  "Ram",
		Email: "ram@gmail.com",

		Address: Address{
			Street:  "Main Street",
			City:    "Lalitpur",
			Country: "Nepal",
		},
	}

	fmt.Println(user1)

	// Let's understand the important part:
	// Address: Address{
	// 		Street:  "Main Street",
	// 		City:    "Lalitpur",
	// 		Country: "Nepal",
	// 	}

	// Break it down:
	// Code					Meaning
	// Address				Field inside User
	// Address{}			Creates an Addresss struct
	// Street				Address Field
	// City					Address Field
	// Country 				Address Field

	// Remember: The oute struct is User, and the inner struct is Address.

	// Visualize the structure
	// User							Outer Struct
	// ID: 101
	// Name: Ram
	// Email: ram@gmail.com

	// Address						Nested struct
	// Street: Main street
	// City: Lalitpur
	// Country: Nepal
}

// 7.4 Accessing nested struct field
// You already know how to access normal struct fields using the dot (.) operator.

// For nested structs, you simply use the dot operator mutlitple times.
func accessingNestedStruct() {
	user1 := User{
		ID:    101,
		Name:  "Ram",
		Email: "ram@gmail.com",

		Address: Address{
			Street:  "Main Street",
			City:    "Lalitpur",
			Country: "Nepal",
		},
	}

	fmt.Println(user1.Name)
	fmt.Println(user1.Address.City)
	fmt.Println(user1.Address.Country)

	// Output:
	// Ram
	// Lalitpur
	// Nepal
}

// Understand this expression
// user1.Address.City

// . user1 - User variable
// . Address - Access the Address field
// . City - Access the City field inside Address.

// The same applies to any nested struct.
// Important: YOu don't need syntax to access nested fields. Just chain the field names using dots.

// 7.5 Updating nested struct fields.
// You can also update nested fields using the dot operator.
// For example, imagine the user moves 	from lalitpur to kathmandu.
func updatingNestedStruct() {
	user1 := User{
		ID:    101,
		Name:  "Ram",
		Email: "ram@gmail.com",

		Address: Address{
			Street:  "Main Street",
			City:    "Lalitpur",
			Country: "Nepal",
		},
	}

	user1.Address.City = "Kathmandu"
	user1.Address.Street = "New Road"

	// Display the updated address.
	fmt.Println(user1.Address.City)
	fmt.Println(user1.Address.Street)

	// Output:
	// Kathamdnu
	// New Road

	// The important part:
	// user1.Address.City = "Kathmandu"

	// You're accessgin the City field inside the Address field of user1 and updating it.
}

// 7.6 Multiple nestes struct
// Let's make this more realistic.

// Imagine an employee has:
// . Personal infromation
// . Address infromation
// . Job information

// Instead of putting everything inside one Employee struct, we can organize it into smaller structs.
type PersonalInfo struct {
	Name  string
	Age   int
	Email string
}

type Addresss struct {
	City    string
	Country string
}

type JobInfo struct {
	Department string
	Position   string
	Salary     float64
}

type Employees struct {
	ID       int
	Personal PersonalInfo
	Address  Addresss
	Job      JobInfo
}

// Now create an employee:
func multipleNestedStruct() {
	employee1 := Employees{
		ID: 101,

		Personal: PersonalInfo{
			Name:  "Bishan",
			Age:   22,
			Email: "bishan@example.com",
		},

		Address: Addresss{
			City:    "Lalitpur",
			Country: "Nepal",
		},

		Job: JobInfo{
			Department: "IT",
			Position:   "Junior Backend Developer",
			Salary:     99999.99,
		},
	}

	// Now you can access information like this:
	fmt.Println(employee1.Personal.Name)
	fmt.Println(employee1.Address.City)
	fmt.Println(employee1.Job.Position)
	fmt.Println(employee1.Job.Salary)

	// Output:
	// Bishan
	// Lalitpur
	// Junior Backend Developer
	// 99999.99

	// This is how you organize realted infomation in real-world applications.
}

// 7.7 Passing nested structs to functions
// You can pass a complete nested struct to a function just like a normal struct.
// For example:
func displayUser(user User) {
	fmt.Println("ID: ", user.ID)
	fmt.Println("Name: ", user.Name)
	fmt.Println("Email: ", user.Email)

	fmt.Println("===== Address =====")
	fmt.Println("Street: ", user.Address.Street)
	fmt.Println("City: ", user.Address.City)
	fmt.Println("Country: ", user.Address.Country)
}

// You can also pass only the nested struct:
func displayAddress(address Address) {
	fmt.Println("Street: ", address.Street)
	fmt.Println("City: ", address.City)
	fmt.Println("Country: ", address.Country)
}

// Why is this useful?
// Because you can create resuable functions that work with only the infromation they need.
// For example:
// . displayUser() dispaly complete user information.
// . dispalyAddress() dispaly only address infromation.
// . updateAddress() updates only address information.

// 7.8 Zero values in nested structs
// This is another important concept.
// What happens when you create a User without initializing its addres?
func zeroValue() {
	user := User{
		ID:   101,
		Name: "Bishan",
	}

	// Remember, Go automatically assign zero values.
	// That also happens to nested structs.
	fmt.Println(user.Address.City)
	fmt.Println(user.Address.Country)

	// Output:
	// ""
	// ""

	// Why?
	// Because Address it self a struct, and ifs field recevie their zero values according to theri data type.
	// You can assign values later.
	user.Address.City = "Lalitpur"
	user.Address.Country = "Nepal"

	// Key takeway: A nested struct field has its own zero-valued struct you don't initialize it.
}

// 7.9 Nested struct with slices
// Now let's combie what you've already learned.
// Imagine a school has multiple student's and each student has an address.

// You can store multiple students using a slice of structs, where each student contains a nested Address struct.
type StudentAddress struct {
	City    string
	Country string
}

type Students struct {
	ID      int
	Name    string
	Marks   float64
	Address StudentAddress
}

// Create multiple students:
func nestedStructWithSlices() {
	student := []Students{
		{
			ID:    1,
			Name:  "Ram",
			Marks: 85,
			Address: StudentAddress{
				City:    "Lalitpur",
				Country: "Nepal",
			},
		},
		{
			ID:    2,
			Name:  "Sita",
			Marks: 90,
			Address: StudentAddress{
				City:    "Kathmandu",
				Country: "Nepal",
			},
		},
	}

	// Access theri infomation:
	fmt.Println(student[0].Name)
	fmt.Println(student[0].Address.City)

	fmt.Println(student[1].Name)
	fmt.Println(student[1].Address.City)

	// Output:
	// Ram
	// Lalitpur

	// Sita
	// Kathmandu
}

// Notice how we combine:
// . structs
// . Nested structs
// . Slices
// . Struct field access.

// This combine is very common when working with collection of backend data.

// 7.10 Common mistake and best practices
// Common Mistake										Better approach
// Putting every field into one large struct			Separated related information into smaller structs
// Confusing field name with struct type				Understand Address Address
// Forgetting nested initialization						Use nested struct literals
// Accessging nested fields incorrectly					Use user.Address.City
// Using pointer unnecessarily							Prefer normal nested structs when possible
// Creating deeply nested structures without a reason	Keep your data models simples

// A good rule:
// Use nested structs when a group of fields represents a meaningful, resusable part of another entity.

// For example:
// . User - Address
// . Employee - PersonalInfo
// . Order - Customer
// . Product - Dimensions

// 8. Structs with Slices and Maps
// Structs with Slices and Maps is epecially useful for backend devleopment bacause real-world data often contains collection of information.

// For example:
// . A user can have multiple phone numbers.
// . A student can have multiple marks.
// . A product can have multiple tags.
// . An employee can have skills stored by category.

// 8.1 Struct containing a slice.
// A struct with slice means putting a slice inside a struct.
// A struct can have a slice as one its field.

// Imagine that we want to store a student's infromation and multiple marks.
type StudentSlice struct {
	ID    int
	Name  string
	Marks []int
}

func structWithSlice() {
	student1 := StudentSlice{
		ID:    1,
		Name:  "Bishan",
		Marks: []int{80, 75, 90, 85},
	}

	fmt.Println(student1)

	// Understand this:
	// type StudentInfo struct {
	// 	ID    int
	// 	Name  string
	// 	Marks []int
	// }

	// . ID stores an integer
	// . Name stores a string.
	// . Marks stores multiple integers using a slice.

	// Notice:
	// Marks []int

	// This means the marks field can hold multiple integer values.

	// Accessing slice fields
	// You can access a slice field using dot notation.

	fmt.Println(student1.Marks)
	fmt.Println(student1.Marks[0])
	fmt.Println(student1.Marks[1])

	// Output:
	// 80, 75, 90, 85
	// 80
	// 75

	// Adding elements to a slice field
	// You can use append() just like a normal slice.
	student1.Marks = append(student1.Marks, 95)

	fmt.Println(student1.Marks)

	// Output: 80, 75, 90, 85, 95

	// Important: when adding an elements, assing the result of append() back to the slice field.
	// student1.Marks = append(student1.Marks, 95)

	// This works exactly like looping thorugh a normal slice.
}

// 8.2 Struct contaning a map
// A struct with map means putting a map inside a struct.
// A struct can also contain a map as one of its fields.

// Imagine that we want to store a student's marks by subject.
type StudentMap struct {
	ID    int
	Name  string
	Marks map[string]int
}

func structWithMap() {
	student1 := StudentMap{
		ID:   1,
		Name: "Bishan",
		Marks: map[string]int{
			"Math":    85,
			"Science": 90,
			"English": 80,
		},
	}

	fmt.Println(student1)

	// Understand this field:
	// Marks map[string]int

	// It means:
	// . Key: string (subject name)
	// . Value: int (subject mark)

	// Accessing map field
	fmt.Println(student1.Marks["Math"])
	fmt.Println(student1.Marks["English"])

	// Output:
	// 85
	// 80

	// Adding and updating map values
	// You can add or update map values using the map key.
	student1.Marks["Computer"] = 95 // Add because Computer key did not exist in the marks map.
	student1.Marks["Math"] = 92     // Update because Math key is already exist in the marks map.

	// Delect map value
	delete(student1.Marks, "English")

	// Checking whether a key exists
	// Use the comma-ok pattern:
	mark, ok := student1.Marks["Math"]

	if ok {
		fmt.Println("Math marks: ", mark)
	} else {
		fmt.Println("Subject not found")
	}

	// This is useful because a map lookup can return the zero value even when a key doen't exist..
}

// 8.3 Struct contaning both slices and maps
// Now let's combine both concepts.

// Imagine an employee record containing:
// Basic employee information.
// Multiple skills in a slice.
// Salary infromation by year in a map.

type EmployeeStructWithSliceMap struct {
	Id         int
	Name       string
	Department string
	Skills     []string
	Salary     map[int]float64
}

func structWithSliceAndMap() {
	employee1 := EmployeeStructWithSliceMap{
		Id:         101,
		Name:       "Bishan",
		Department: "Backend Development",
		Skills: []string{
			"Go",
			"SQL",
			"Git",
			"REST API",
		},
		Salary: map[int]float64{
			2024: 25000.00,
			2025: 35000.00,
			2026: 45000.00,
		},
	}

	fmt.Println("Name: ", employee1.Name)
	fmt.Println("Skills: ", employee1.Skills)
	fmt.Println("Salary: ", employee1.Salary)

	// Notice how we initialize both collections inside the struct literal.
	// Skills: []string{"Go", "SQL", "Git"}

	// Salary: map[int]float64{
	//     2024: 25000,
	//     2025: 35000,
	// }

	// Updating employee
	// Adding a new skill
	employee1.Skills = append(employee1.Skills, "Docker")

	// Add a new salary record
	employee1.Salary[2027] = 55000.00

	// Updating department
	employee1.Department = "Senior Backend Development"

	fmt.Println(employee1)

	// You can use all operations you already learned for slices and maps.
}

// 8.4 Passing structs with slices and maps to functions.
// You can pass a struct contaning slices and maps to a function just like any other struct.

// For example:
func displayEmployeeSliceMap(employee EmployeeStructWithSliceMap) {
	fmt.Println("Name: ", employee.Name)

	fmt.Println("Skills: ")
	for _, skill := range employee.Skills {
		fmt.Println("-", skill)
	}

	fmt.Println("Salarys: ")
	for year, salary := range employee.Salary {
		fmt.Println(year, salary)
	}
}

// Important concept:
// Passing a struct by value copies the struct's field, but slices and maps inside it refer to underlying shared data.

// For example
func addSKill(employee EmployeeStructWithSliceMap) {
	employee.Skills = append(employee.Skills, "Docker")
	fmt.Println("Without pointer in main function: ", employee.Skills)
}

// Here, the function receives a copy of the struct. The slice header is copied, and append() may use a new backing array. Therefore, you should not rely
// on this function to update the original struct's slice.

// For predictable updates, use a pointer:
func addSkills(employee *EmployeeStructWithSliceMap) {
	employee.Skills = append(employee.Skills, "Docker")

	fmt.Println("With Pointer: ", employee.Skills)
}

// For a map field, modifying an existing map, through the copied struct is visible to the original map:
func addSalary(employee EmployeeStructWithSliceMap) {
	employee.Salary[207] = 65000.00
}

// This works because the copied map value refers to the same underlying map.

// Best practice: When a function is intended to update a struct, use a pointer receiver/parameter to make that intention clear.

func main() {
	withoutStruct()
	structLiteral()
	zeroValueStruct()
	pointerStructLiteral()

	student := Student{
		Name: "Bishan",
		Age:  22,
	}

	// Without Pointer
	updateName(student)

	fmt.Println(student.Name) // Output: Bishan

	// Why?
	// When you pass student to the function, Go copied the struct.

	// The function changes its own copy, not the original.

	// With Pointer
	updateNames(&student)

	fmt.Println(student.Name) // Output: Ram

	// Why?
	// The function receives a pointer to the original struct.
	// Therefore, it can modify the origianl struct.

	accessgingStructField()
	updatingStructField()
	equal()
	notEqual()
	sliceOfStruct()

	// Call the function
	employees := []Employee{
		{ID: 101, Name: "Hari", Age: 20, Department: "IT", Salary: 1000.00},
		{ID: 102, Name: "Ram", Age: 25, Department: "Busiess", Salary: 10000.00},
		{ID: 103, Name: "Sita", Age: 18, Department: "Digital Marketing", Salary: 1000.00},
		{
			ID:         104,
			Name:       "Gita",
			Age:        22,
			Department: "Sales",
			Salary:     10000.00,
		},
	}

	displayEmployees(employees)
	addingEmployees()
	updateEmployeeAge(employees, 101, 25)
	findEmployee(employees, 102)
	updatedSlice := removeEmployee(employees, 102)
	fmt.Println("\nAfter remove employee: ", updatedSlice)
	createMapOfStruct()
	accessginEmployeeInfromation()
	commaOK()
	adddingEmployees()
	updatingEmployee()
	deleteEmployee()

	employee := map[int]Employee{
		101: {
			ID:         1,
			Name:       "Bishan",
			Age:        22,
			Department: "IT",
			Salary:     50000.00,
		},
		102: {
			ID:         2,
			Name:       "Mamita",
			Age:        21,
			Department: "HR",
			Salary:     49000.99,
		},
		103: {
			ID:         3,
			Name:       "Ram",
			Age:        25,
			Department: "Finance",
			Salary:     41000.00,
		},
	}
	displayEmployee(employee)
	nestedStructVaraiable()
	accessingNestedStruct()
	updatingNestedStruct()
	multipleNestedStruct()

	user := User{
		ID:    101,
		Name:  "Ram",
		Email: "ram@gmail.com",

		Address: Address{
			Street:  "Main Street",
			City:    "Lalitpur",
			Country: "Nepal",
		},
	}
	displayUser(user)
	displayAddress(user.Address)
	zeroValue()
	nestedStructWithSlices()
	structWithSlice()
	structWithMap()
	structWithSliceAndMap()
	employee1 := EmployeeStructWithSliceMap{
		Id:         101,
		Name:       "Bishan",
		Department: "Backend Development",
		Skills: []string{
			"Go",
			"SQL",
			"Git",
			"REST API",
		},
		Salary: map[int]float64{
			2024: 25000.00,
			2025: 35000.00,
			2026: 45000.00,
		},
	}

	displayEmployeeSliceMap(employee1)
	addSKill(employee1)
	fmt.Println("Without pointer in main function: ", employee1.Skills)

	addSkills(&employee1)
	fmt.Println("With Pointer: ", employee1.Skills)

	addSalary(employee1)
	fmt.Println(employee1.Salary)
}
