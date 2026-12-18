package main

import "fmt"

// 1. What is CRUD?
// CRUD represents four basic operations used in almost every application.

// Operation		Meaning								Go Operation
// C - Create		Add a new student					Create a struct
// R - Read			Display student infromation			Access struct fields
// U - Update 		Modify student infromation			Change struct fields
// D - Delect 		Remove a student					Remove a student from storage

// 2. Create a struct
// First, let's define our Student struct.
type Student struct {
	ID    int
	Name  string
	Age   int
	Grade string
}

// 3. CREATE - Add a Student
// Let's create a function that accepts student infromation and returns a student.
func createStudent(id int, name string, age int, grade string) Student {
	return Student{
		ID:    id,
		Name:  name,
		Age:   age,
		Grade: grade,
	}
}

// 4. READ - Display student infromation
// Let's create a function to display student detials.
func readStudent(student Student) {
	fmt.Printf("ID: %d\n", student.ID)
	fmt.Printf("Name: %s\n", student.Name)
	fmt.Printf("Age: %d\n", student.Age)
	fmt.Printf("Grade: %s\n", student.Grade)

	// Output:
	// ID: 1
	// Name: Ram
	// Age: 20
	// Grade: A

	// Notice:
	// func readStudent(student Student)

	// We pass a Student struct to the function:
	// Inside the function, we access its filed using the dot (.) operator.

	// For example
	// student.Name
	// student.Age
}

// 5. UPDATE - Modify Student Infromation
// Now let's update the student's infromation.
func updateStudent(student Student, age int, grade string) Student {
	student.Age = age
	student.Grade = grade

	return student

	// Output:
	// ID: 1
	// Name: Ram
	// Age: 21
	// Grade: A+

	// Important concept:
	// Look at this line:
	// student = updateStudent(student, 21, "A+")

	// Why do we assign the returned value back to student?
	// Beacuse Go passess a copy of a struct when you pass it by value.
	// Inside updateStudent(), we modify that copy and return it.
	// Therefore, we must assign the returned struct back to our original variable.
}

// 6. DELETE - Delect a Student
// When working with a single struct varible, Go doen't have a special delete operation for removing that variable.

func main() {
	student := createStudent(1, "Ram", 20, "A")

	fmt.Println("Student create successfully.")
	fmt.Println(student, "\n")
	// Output: {1 Ram 20 A}

	// Understand the flow:
	// 1. We call createStudent().
	// 2. We pass four arguments.
	// 3. The function creates a Student struct.
	// 4. return student sends the struct back.
	// 5. We store the returned struct in the student variable.

	// Important: This function creates, a student value, but doesn't automatically save it in a collection.

	student = updateStudent(student, 21, "A+")

	readStudent(student)
}
