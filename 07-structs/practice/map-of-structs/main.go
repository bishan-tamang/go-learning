package main

import "fmt"

type Student struct {
	ID    int
	Name  string
	Marks float64
}

// Display all students.
func displayAllStudents(students map[int]Student) {
	fmt.Println("\n===== Display All Students =====")

	if len(students) == 0 {
		fmt.Println("No students found.")
		return
	}

	for id, student := range students {
		fmt.Printf("ID: %d | Name: %s | Marks: %.2f\n",
			id, student.Name, student.Marks)
	}
}

// Add a new student.
func addStudent(students map[int]Student, student Student) {
	if _, exists := students[student.ID]; exists {
		fmt.Println("Student ID already exists.")
		return
	}

	if student.Marks < 0 || student.Marks > 100 {
		fmt.Println("Marks must be between 0 and 100.")
		return
	}

	students[student.ID] = student
	fmt.Println("Student added successfully.")
}

// Find a student by ID.
func findStudent(students map[int]Student, id int) {
	student, exists := students[id]

	if !exists {
		fmt.Println("Student not found.")
		return
	}

	fmt.Printf("ID: %d | Name: %s | Marks: %.2f\n",
		student.ID, student.Name, student.Marks)
}

// Update student marks.
func updateStudentMarks(students map[int]Student, id int, newMark float64) {
	student, exists := students[id]

	if !exists {
		fmt.Println("Student not found.")
		return
	}

	if newMark < 0 || newMark > 100 {
		fmt.Println("Marks must be between 0 and 100.")
		return
	}

	student.Marks = newMark
	students[id] = student

	fmt.Println("Student marks updated successfully.")
}

// Delete a student.
func deleteStudent(students map[int]Student, id int) {
	if _, exists := students[id]; !exists {
		fmt.Println("Student not found.")
		return
	}

	delete(students, id)
	fmt.Println("Student deleted successfully.")
}

// Calculate average marks.
func calculateAverageMarks(students map[int]Student) float64 {
	if len(students) == 0 {
		return 0
	}

	total := 0.0

	for _, student := range students {
		total += student.Marks
	}

	return total / float64(len(students))
}

// Find the student with the highest mark.
func findHighestMark(students map[int]Student) {
	if len(students) == 0 {
		fmt.Println("No students found.")
		return
	}

	var highest Student
	isFirst := true

	for _, student := range students {
		if isFirst || student.Marks > highest.Marks {
			highest = student
			isFirst = false
		}
	}

	fmt.Println("\n===== Highest Mark Student =====")
	fmt.Printf("ID: %d | Name: %s | Marks: %.2f\n",
		highest.ID, highest.Name, highest.Marks)
}

// Find students by name.
func findStudentByName(students map[int]Student, studentName string) {
	fmt.Println("\n===== Search Student By Name =====")

	found := false

	for _, student := range students {
		if student.Name == studentName {
			fmt.Printf("ID: %d | Name: %s | Marks: %.2f\n",
				student.ID, student.Name, student.Marks)
			found = true
		}
	}

	if !found {
		fmt.Println("Student not found.")
	}
}

// Find all students with the highest marks.
func findAllHighestMarks(students map[int]Student) {
	fmt.Println("\n===== All Highest Mark Students =====")

	if len(students) == 0 {
		fmt.Println("No students found.")
		return
	}

	var highest Student
	isFirst := true

	// First loop: Find the highest mark.
	for _, student := range students {
		if isFirst || student.Marks > highest.Marks {
			highest = student
			isFirst = false
		}
	}

	// Second loop: Display all students with the highest mark.
	for _, student := range students {
		if student.Marks == highest.Marks {
			fmt.Printf("ID: %d | Name: %s | Marks: %.2f\n",
				student.ID, student.Name, student.Marks)
		}
	}
}

func main() {
	students := map[int]Student{
		101: {ID: 101, Name: "Bishan", Marks: 82.9},
		102: {ID: 102, Name: "Abi", Marks: 89.9},
		103: {ID: 103, Name: "Bishal", Marks: 98.8},
		104: {ID: 104, Name: "Bimal", Marks: 88.8},
		105: {ID: 105, Name: "Anubhab", Marks: 89.9},
		108: {ID: 108, Name: "Abi", Marks: 58.26},
	}

	// Display all students.
	displayAllStudents(students)

	// Add a student.
	addStudent(students, Student{
		ID:    106,
		Name:  "Saugat",
		Marks: 85.90,
	})

	// Find students.
	findStudent(students, 102)
	findStudent(students, 999)

	// Update marks.
	updateStudentMarks(students, 103, 52.00)

	// Delete a student.
	deleteStudent(students, 105)

	// Calculate average marks.
	fmt.Printf("\nAverage Marks: %.2f\n", calculateAverageMarks(students))

	// Find highest mark.
	findHighestMark(students)

	// Search by name.
	findStudentByName(students, "Abi")

	// Find all students with the highest marks.
	findAllHighestMarks(students)

	// Display updated student records.
	displayAllStudents(students)
}
