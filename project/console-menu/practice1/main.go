package main

import "fmt"

type Student struct {
	ID    int
	Name  string
	Age   int
	Grade string
}

// Display menu.
func showMenu() {
	fmt.Println("\n================================")
	fmt.Println("     STUDENT MANAGEMENT SYSTEM")
	fmt.Println("================================")
	fmt.Println("1. Create Student")
	fmt.Println("2. Read Students")
	fmt.Println("3. Update Student")
	fmt.Println("4. Delete Student")
	fmt.Println("5. Exit")
	fmt.Println("================================")
}

// Create a new student.
func createStudent(students []Student) []Student {
	var student Student

	fmt.Println("\n---- Create Student ----")

	fmt.Print("Enter ID: ")
	if _, err := fmt.Scan(&student.ID); err != nil || student.ID <= 0 {
		fmt.Println("Invalid ID. Please enter a positive number.")
		return students
	}

	// Prevent duplicate IDs.
	for _, s := range students {
		if s.ID == student.ID {
			fmt.Println("Student ID already exists.")
			return students
		}
	}

	fmt.Print("Enter Name: ")
	if _, err := fmt.Scan(&student.Name); err != nil {
		fmt.Println("Invalid name. Please try again.")
		return students
	}

	if student.Name == "" {
		fmt.Println("Name cannot be empty.")
		return students
	}

	fmt.Print("Enter Age: ")
	if _, err := fmt.Scan(&student.Age); err != nil || student.Age < 0 || student.Age > 120 {
		fmt.Println("Invalid age. Enter an age between 0 and 120.")
		return students
	}

	fmt.Print("Enter Grade: ")
	if _, err := fmt.Scan(&student.Grade); err != nil {
		fmt.Println("Invalid grade. Please try again.")
		return students
	}

	if student.Grade == "" {
		fmt.Println("Grade cannot be empty.")
		return students
	}

	students = append(students, student)

	fmt.Println("Student created successfully.")

	return students
}

// Read all students.
func readStudent(students []Student) {
	fmt.Println("\n---- Student List ----")

	if len(students) == 0 {
		fmt.Println("No students found.")
		return
	}

	for _, student := range students {
		fmt.Println("------------------------------")
		fmt.Printf("ID: %d\n", student.ID)
		fmt.Printf("Name: %s\n", student.Name)
		fmt.Printf("Age: %d\n", student.Age)
		fmt.Printf("Grade: %s\n", student.Grade)
	}

	fmt.Println("------------------------------")
	fmt.Println("Total Students:", len(students))
}

// Update student information.
func updateStudent(students []Student) []Student {
	var id int

	fmt.Println("\n---- Update Student ----")

	fmt.Print("Enter Student ID: ")
	if _, err := fmt.Scan(&id); err != nil || id <= 0 {
		fmt.Println("Invalid ID. Please try again.")
		return students
	}

	for i := range students {
		if students[i].ID == id {

			fmt.Println("Student found!")

			fmt.Print("Enter New Name: ")
			if _, err := fmt.Scan(&students[i].Name); err != nil || students[i].Name == "" {
				fmt.Println("Invalid name.")
				return students
			}

			fmt.Print("Enter New Age: ")
			if _, err := fmt.Scan(&students[i].Age); err != nil || students[i].Age < 0 || students[i].Age > 120 {
				fmt.Println("Invalid age.")
				return students
			}

			fmt.Print("Enter New Grade: ")
			if _, err := fmt.Scan(&students[i].Grade); err != nil || students[i].Grade == "" {
				fmt.Println("Invalid grade.")
				return students
			}

			fmt.Println("Student updated successfully.")
			return students
		}
	}

	fmt.Println("Student not found.")
	return students
}

// Delete student.
func deleteStudent(students []Student) []Student {
	var id int

	fmt.Println("\n---- Delete Student ----")

	fmt.Print("Enter Student ID: ")
	if _, err := fmt.Scan(&id); err != nil || id <= 0 {
		fmt.Println("Invalid ID. Please try again.")
		return students
	}

	for i := range students {
		if students[i].ID == id {
			students = append(students[:i], students[i+1:]...)

			fmt.Println("Student deleted successfully.")
			return students
		}
	}

	fmt.Println("Student not found.")

	return students
}

// Application menu.
func menu() {
	students := []Student{
		{
			ID:    1,
			Name:  "Bishan",
			Age:   22,
			Grade: "A",
		},
	}

	for {
		showMenu()

		var choice int

		fmt.Print("Enter your choice: ")

		if _, err := fmt.Scan(&choice); err != nil {
			fmt.Println("Invalid choice. Please enter a number.")
			return
		}

		switch choice {
		case 1:
			students = createStudent(students)

		case 2:
			readStudent(students)

		case 3:
			students = updateStudent(students)

		case 4:
			students = deleteStudent(students)

		case 5:
			fmt.Println("Exiting Student Management System...")
			return

		default:
			fmt.Println("Invalid choice. Please try again.")
		}
	}
}

func main() {
	menu()
}
