package main

import "fmt"

// CRUD Operatin in Go - Map of sturcts
// Now let's learn how to perform CRUD opeartion using a map of structs.

// You've already learned:
// 1. CRUD with a single struct.
// 2. CRUD with a slice of structs.

// Now we'll learn how to store and manage multiple structs using a map.
// We'll continue using our Student Management System.

// 1. Understand Map of Structs
// First, let's define our Student struct.
type Student struct {
	ID    int
	Name  string
	Age   int
	Grade string
}

// 2. CREATE - Add a new student
// To add a new student to a map, we use the assignment operator.

// Let's create a function.
func createStudent(students map[int]Student, newStudent Student) {
	students[newStudent.ID] = newStudent
}

// Let's understand it:
// Function parameters:
// students map[int]Student
// Receives the existing map.

// newStudent Student
// Receives one new Student struct.

// Most important line:
// students[newStudent.ID] = newStudent

// Suppose we call:
// newStudent := Student{
//     ID: 4,
//     Name: "Bishan",
//     Age: 22,
//     Grade: "A",
// }

// createStudent(students, newStudent)

// What happens?
// 1. newStudent.ID gives us 4.
// 2. students[4] identifies the map entry with key 4.
// 3. = newStudent stores the entire Student struct as its value.

// Our map now contains four students.
// After Create
// 1. Ram		Added
// 2. Hari		Added
// 3. Sita		Added
// 4. Bishan	Added

// Important difference: Slice vs Map
// Slice of Structs									Map of Structs
// append(students, newStudent)						students[newStudent.ID] = newStudent
// Returns updated slice							No return needed to update entries
// Uses indexes										Uses key

// Why don't we need to return the map?
// Because maps refer to shared underlying map data. When you pass a map to a function, changes to its entries are visible to the caller.

// 3. READ - Dispaly all Students
// To display all students, we use range.
func readStudents(students map[int]Student) {
	for id, student := range students {
		fmt.Println("ID: ", id)
		fmt.Println("Name: ", student.Name)
		fmt.Println("Age: ", student.Age)
		fmt.Println("Grade: ", student.Grade)
		fmt.Println("-----------------------")
	}

	// Understand the loop
	// for id, id student := range students

	// Part				Meaning
	// students			Our map
	// id 				Current map key
	// student 			Current student struct
	// range			Iterates through map entries

	// Notice something:
	// student.Name
	// student.Age
	// student.Grade

	// We access the struct fields using the dot operator, just like before.

	// Read a particular student
	// What if we only want to display Hari?
	student := students[2]
	fmt.Println(student.Name)

	// Output:
	// Hari

	// We can also check whether the student exists:
	if student, exists := students[2]; exists {
		fmt.Println(student)
	} else {
		fmt.Println("Student not found")
	}

	// Remember this pattern:
	// value, exists := map[key]

	// . value receives the struct
	// . exists tells us whether the key exists.
}

// 4. UPDATE - Modify an existing student
// This is one of the most important concepts in map of structs.
// Suppose we want to update Hari's age from 21 to 22 and grade from B to A+.

// You might try this:
// students[2].Age = 22

// Incorrect
// This will produce a compiler error.

// Why?
// Because a map lookup returns a copy of the struct value. You cannot directly modify a field of that returned value.

// Correct approach
// First, retrive the struct from the map.
// student := students[2]

// Now modify the local struct:
// student.Age = 22
// student.Grade = "A+"

// Finally, put the updated struct back intot the map.
// student[2] = student

// This is the complete process:
// Step-by-step UPDATE
// 1. Retrieve
// 	student := students[2]
// 2. Modify
// 	student.Age = 22
// 	student.Grade = "A+"
// 3. Store back
//	students[2] = student

// Create the update function
func updateStudent(students map[int]Student, id int, age int, grade string) {
	student, exists := students[id]

	if !exists {
		fmt.Println("Student not found")
		return
	}

	student.Age = age
	student.Grade = grade

	students[id] = student
}

// Remember this important rule:
// For a map of structs, retrieve → modify → store back.
// Unlike a slice of structs, you cannot directly modify a struct field through a map lookup.

// 5. DELETE - Remove a student
// Good news! Deleting from a map is easier then deleting from a slcie.
// We use Go's built-in delete() function.

// Syntax
// delete(mapName, key)

// For example:
// delete(students, 2)
// This removes the entry with the key 2.

// Create the delete function
func deleteStudent(students map[int]Student, id int) {
	if _, exists := students[id]; !exists {
		fmt.Println("Student not found")
		return
	}

	delete(students, id)

	fmt.Println("Student deleted successfully")
}

// Now Hari is removed.
// Understand the difference
// Slice of structs				Map of structs
// Uses append() and slicing	Uses delete()
// Must find the index			Must know the key
// Returns updated slice		No return needed
func main() {
	// Now create a map of structs:
	students := map[int]Student{
		1: {ID: 1, Name: "Ram", Age: 20, Grade: "A"},
		2: {ID: 2, Name: "Hari", Age: 21, Grade: "B"},
		3: {ID: 3, Name: "Sita", Age: 19, Grade: "A+"},
	}

	newStudent := Student{
		ID:    4,
		Name:  "Bishan",
		Age:   22,
		Grade: "A",
	}

	createStudent(students, newStudent)
	readStudents(students)
	updateStudent(students, 2, 22, "A+")
	deleteStudent(students, 2)
}
