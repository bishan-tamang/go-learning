package main

import "fmt"

// Student struct.
type Student struct {
	ID      int
	Name    string
	Marks   []float64
	Average float64
}

// Calculate each student's average marks.
func calculateAverage(students []Student) []Student {
	for i := range students {
		total := 0.0

		for _, mark := range students[i].Marks {
			total += mark
		}

		if len(students[i].Marks) > 0 {
			students[i].Average = total / float64(len(students[i].Marks))
		}
	}

	return students
}

// Display all students and their averages.
func displayStudents(students []Student) {
	fmt.Println("\n----- Student Results -----")

	for _, student := range students {
		fmt.Printf("\nID: %d\n", student.ID)
		fmt.Printf("Name: %s\n", student.Name)
		fmt.Printf("Marks: %v\n", student.Marks)
		fmt.Printf("Average: %.2f\n", student.Average)
	}
}

// Find the student with the highest average.
func highestAverage(students []Student) (Student, bool) {
	if len(students) == 0 {
		return Student{}, false
	}

	highest := students[0]

	for _, student := range students {
		if student.Average > highest.Average {
			highest = student
		}
	}

	return highest, true
}

// Find the student with the lowest average.
func lowestAverage(students []Student) (Student, bool) {
	if len(students) == 0 {
		return Student{}, false
	}

	lowest := students[0]

	for _, student := range students {
		if student.Average < lowest.Average {
			lowest = student
		}
	}

	return lowest, true
}

// Display students who scored above 80.
func displayAbove80(students []Student) {
	fmt.Println("\n----- Students Who Scored Above 80 -----")

	for _, student := range students {
		found := false

		for _, mark := range student.Marks {
			if mark > 80 {
				if !found {
					fmt.Printf("\nName: %s\n", student.Name)
					fmt.Print("Marks above 80: ")
					found = true
				}

				fmt.Printf("%.2f ", mark)
			}
		}
	}

	fmt.Println()
}

// Update a student's mark and recalculate their average.
func updateStudentMark(students []Student, id int, markIndex int, newMark float64) bool {
	for i := range students {
		if students[i].ID == id {

			// Check whether the mark index is valid.
			if markIndex < 0 || markIndex >= len(students[i].Marks) {
				return false
			}

			// Update the selected mark.
			students[i].Marks[markIndex] = newMark

			// Recalculate the student's average.
			total := 0.0

			for _, mark := range students[i].Marks {
				total += mark
			}

			students[i].Average = total / float64(len(students[i].Marks))

			return true
		}
	}

	return false
}

func main() {
	students := []Student{
		{
			ID:    101,
			Name:  "Ram",
			Marks: []float64{95, 62, 56, 72, 70},
		},
		{
			ID:    102,
			Name:  "Hari",
			Marks: []float64{88, 79, 84, 91, 76},
		},
		{
			ID:    103,
			Name:  "Sham",
			Marks: []float64{64, 58, 71, 69, 63},
		},
	}

	// Calculate student averages.
	students = calculateAverage(students)

	// Display all students.
	displayStudents(students)

	// Find the highest average student.
	topStudent, found := highestAverage(students)

	if found {
		fmt.Println("\n----- Top Student -----")
		fmt.Printf("ID: %d\n", topStudent.ID)
		fmt.Printf("Name: %s\n", topStudent.Name)
		fmt.Printf("Average: %.2f\n", topStudent.Average)
	}

	// Find the lowest average student.
	bottomStudent, found := lowestAverage(students)

	if found {
		fmt.Println("\n----- Lowest Average Student -----")
		fmt.Printf("ID: %d\n", bottomStudent.ID)
		fmt.Printf("Name: %s\n", bottomStudent.Name)
		fmt.Printf("Average: %.2f\n", bottomStudent.Average)
	}

	// Display marks above 80.
	displayAbove80(students)

	// Update Ram's second mark (index 1) from 62 to 65.
	updated := updateStudentMark(students, 101, 1, 65)

	if updated {
		fmt.Println("\n----- Student Mark Updated Successfully -----")
	} else {
		fmt.Println("\nStudent not found or invalid mark index.")
	}

	// Display updated student results.
	displayStudents(students)
}
