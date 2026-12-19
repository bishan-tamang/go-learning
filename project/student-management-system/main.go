package main

import "fmt"

type Student struct {
	ID      int
	Name    string
	Class   string
	Section string
	RollNo  int
}

// Search student by ID
func findStudentByID(students []Student, id int) (Student, bool) {
	for _, student := range students {
		if student.ID == id {
			return student, true
		}
	}

	return Student{}, false
}

// CREATE - Add a new student
func createStudent(students []Student, newStudent Student) ([]Student, bool) {
	_, found := findStudentByID(students, newStudent.ID)

	if found {
		return students, false
	}

	students = append(students, newStudent)
	return students, true
}

// READ - Display all students
func displayAllStudents(students []Student) {
	fmt.Println("\n----- Display All Students -----")

	for _, student := range students {
		fmt.Printf("\nID: %d\n", student.ID)
		fmt.Printf("Name: %s\n", student.Name)
		fmt.Printf("Class: %s\n", student.Class)
		fmt.Printf("Section: %s\n", student.Section)
		fmt.Printf("Roll No: %d\n", student.RollNo)
	}
}

// UPDATE - Update student information
func updateStudent(students []Student, id int, name string, class string, section string, rollNo int) ([]Student, bool) {
	for i := range students {
		if students[i].ID == id {
			students[i].Name = name
			students[i].Class = class
			students[i].Section = section
			students[i].RollNo = rollNo

			return students, true
		}
	}

	return students, false
}

// DELETE - Remove a student
func deleteStudent(students []Student, id int) ([]Student, bool) {
	for i := range students {
		if students[i].ID == id {
			students = append(students[:i], students[i+1:]...)
			return students, true
		}
	}

	return students, false
}

func main() {
	students := []Student{
		{ID: 1, Name: "Bishan", Class: "7", Section: "A", RollNo: 5},
		{ID: 3, Name: "Ram", Class: "8", Section: "B", RollNo: 6},
	}

	// CREATE
	newStudent := Student{
		ID: 2, Name: "Kailash", Class: "7", Section: "A", RollNo: 2,
	}

	var success bool

	students, success = createStudent(students, newStudent)

	if success {
		fmt.Println("Student created successfully.")
	} else {
		fmt.Println("Student ID already exists.")
	}

	// READ
	displayAllStudents(students)

	// SEARCH
	student, found := findStudentByID(students, 2)

	if found {
		fmt.Println("\nStudent found:", student.Name)
	} else {
		fmt.Println("\nStudent not found.")
	}

	// UPDATE
	students, success = updateStudent(students, 2, "Mamita", "9", "B", 1)

	if success {
		fmt.Println("\nStudent updated successfully.")
	} else {
		fmt.Println("\nStudent not found.")
	}

	// DELETE
	students, success = deleteStudent(students, 3)

	if success {
		fmt.Println("\nStudent deleted successfully.")
	} else {
		fmt.Println("\nStudent not found.")
	}

	// READ AFTER UPDATE AND DELETE
	displayAllStudents(students)
}
