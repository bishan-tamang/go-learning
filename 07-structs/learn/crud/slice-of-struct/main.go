package main

import "fmt"

// 1. First, understand the structure
// Let's define our Student struct:
type Student struct {
	ID    int
	Name  string
	Age   int
	Grade string
}

// 2. CREATE - Add a new student
// To add a new struct to a slice, we use append().
// First, understand the function:
func createStudent(students []Student, newStudent Student) []Student {
	students = append(students, newStudent)

	return students
}

// Let's understand each part.
// Function parameters:
// students []Student
// This receives the existing slice of students.

// newStudent Student
// This receives one new Student struct.

// Appending:
// students = append(students, newStudent)
// This adds the new student to the slice.

// Returning:
// return students
// This returns the updated slice.

// 3. READ - Display all students
// We have multiple students in our  slice. We need a loop to access each studnet.
// Let's create a function:
func readStudent(students []Student) {
	for _, student := range students {
		fmt.Printf("ID: %d\n", student.ID)
		fmt.Printf("Name: %s\n", student.Name)
		fmt.Printf("Age: %d\n", student.Age)
		fmt.Printf("Grade: %s\n", student.Grade)
		fmt.Println("----------------")
	}
}

// Output:
// ID: 1
// Name: Ram
// Age: 20
// Grade: B
// ----------------
// ID: 2
// Name: Hari
// Age: 21
// Grade: B+
// ----------------
// ID: 3
// Name: Shame
// Age: 22
// Grade: A
// ----------------
// ID: 4
// Name: Bishan
// Age: 22
// Grade: A+
// ----------------

// Understand the loop
// for _, student := range students

// Part					Meaning
// students 			Our slice
// _ 					Ignore the index
// student				Current Student struct
// range 				Iterates through the slice

// For example:
// First iteration: Student contains Ram.
// Second iteration: Student contains Hari.
// Third iteration: Student contains Shame.
// Fourth iteration: Student contains Bishan.

// Why don't we need an index here?
// Because we only want to read the information. We don't need to modify the original sturcts.

// 4. UPDATE - Modify an existing student
// This is an important operation.
// Suppose we want to update Hari's age from 20 to 21 and grade B to A.

// First, let's create the function:
func updateStudent(students []Student, id int, age int, grade string) []Student {

	for i := range students {
		if students[i].ID == id {
			students[i].Age = age
			students[i].Grade = grade

			return students
		}
	}

	return students
}

// Let's understand it step by step.
// Step 1: Receive the slie and infromation
// func updateStudent(students []Student, id int, age int, grade string) []Student

// Parameter					Meaning
// students []Student			Existing students
// id int						Student ID we want to find
// age int						New age
// grade string 				New grade

// Step 2: Loop through the slice
// for i := range students

// Here, i represents the index.
// For our example:
// Iteration		Index (i)		Student ID
// 1				0				1
// 2				1				2
// 3				2				3
// 4				3				4

// Step 3: Find the studnet
// if students[i].ID == id

// Suppose we call:
// The function searches for ID 2
// When it finds, it executes:
// students[i].Age = age
// students[i].Grade = grade

// This changes the existing struct at that index.

// Step 4: Return the slice
// return students

// Now let's discuss somthing important.

// Do we need a pointer(*) to update a struct inside a slice?
// No! You can update the original struct using its index.
// students[i].Age = 22

// Why?
// Because the slice refers to an underlying array shared by the slice copies. Both the original slice and the function parameter can access and modify
// the same elements.

// This is why we can modify the original struct without using a pointer to the struct.

// 5. DELETE - Remove a student from the slice
// This is the most important part to understand.

// Suppose our slice contains:
// Before deleting Hari
// Index 0				Index 1				Index 2				Index 3
// Ram					Hari				Shame				Bishan
// ID: 1				ID: 2				ID: 3				ID: 4

// We want to delete the student at index 1

// We use append() and slicing together.
// First, look the function
func deleteStudent(students []Student, id int) []Student {
	for i := range students {
		if students[i].ID == id {
			students = append(students[:i], students[i+1:]...)
			return students
		}
	}

	return students
}

// Let's understand the most imortant line:
// students = append(students[:i], students[i+1]...)

// Suppose i = 1.
// Step 1:
// students[:i]

// This means:
// students[:1]

// It takes elements before index 1.
// Result:
// [Ram]

// Step 2:
// students[i+1:]

// This means:
// students[2:]

// It takes elements starting from index 2 until the end.
// Result:
// [Shame, Bishan]

// Step 3: Combine them using append
// append(students[:1], students[2:]...)

// This combines:
// [Ram] + [Shame, Bishan]

// Final Result:
// [Ram Shame Bishan]

// After deleting Hari
// Index 0				Index 1				Index 2
// Ram					Shame				Bishan
// ID: 1				ID: 3				ID: 4

// Why do we use ...?
// Remember, students[i+1:] returns a slice.
// But append() expects individual elements after its first slice argument.
// The ... expands the second slice into individual elements.

// For example:
// append(slice1, slice2...)
// It appends all elements from slice2 to slice1.

// One important details: append() may reuse the underlying array. That's fine for this deletin pattern, but if you need to keep other copies of the
// Original slice unchanged, you should make a separate copy first.

// Call the delete function.
// students = deleteStudent(students, 2)

// Here:
// . students is the existing slice.
// . 2 is the ID we want to delete.
// . The function returns the updated slice.
// . We assign the returned slice back to students.

// Notice that we are deleting by ID, not directly by index. The function finds the correct index first.

// 6. CRUD Summary
// CRUD			Code										Purpose
// Create		append(students, student)					Add a struct
// READ			for _, s := range students					Display structs
// UPDATE		students[i].Age = 22						Modify a struct
// Delete		append(students[:i], students[i+1:]...)		Remove a struct

func main() {
	// Now create a slice of student structs:
	students := []Student{
		{
			ID:    1,
			Name:  "Ram",
			Age:   20,
			Grade: "B",
		},
		{
			ID:    2,
			Name:  "Hari",
			Age:   21,
			Grade: "B+",
		},
		{
			ID:    3,
			Name:  "Shame",
			Age:   22,
			Grade: "A",
		},
	}

	// What does this mean?
	// . studens is a slice.
	// . Student is the struct type.
	// . Each element in the slice is one Student struct.

	// Think of it like this:
	// students slice
	// Index 0					Student
	// ID: 1, Name: Ram
	// Age: 20, Grade: B

	// Index 1					Student
	// ID: 2, Name: Hari
	// Age: 21, Grade: B+

	// Index 2					Student
	// ID: 3, Name: Shame
	// Age: 22, Grade: A+

	// Remember:
	// . Index 0 contains Ram
	// . Index 1 contains Hari
	// . Index 2 contains SHame

	// Now let's implement CRUD.
	newStudent := Student{
		ID:    4,
		Name:  "Bishan",
		Age:   22,
		Grade: "A+",
	}

	students = createStudent(students, newStudent)

	// Output: [{1 Ram 20 B} {2 Hari 21 B+} {3 Shame 22 A} {4 Bishan 22 A+}]

	// Important Notice this:
	// students = createStudent(students, newStudent)

	// We assign the returned slice back to students because append() returns a slice, and that returned slice may have a different underlying array.

	fmt.Println("Before update and delete")
	readStudent(students)

	students = updateStudent(students, 1, 21, "A")
	students = deleteStudent(students, 2)

	fmt.Println("\nAfter update and delete")
	readStudent(students)

}
