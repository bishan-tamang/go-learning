package main

import "fmt"

func addStudent(students map[string]int) {
	var student string
	var mark int

	fmt.Print("Enter a student: ")
	if _, err := fmt.Scan(&student); err != nil {
		fmt.Println("Invalid input! Please try again.")
		return
	}

	if _, exist := students[student]; exist {
		fmt.Println("Student already exists!")
		return
	}

	fmt.Print("Enter a mark: ")
	if _, err := fmt.Scan(&mark); err != nil {
		fmt.Println("Invalid input! Please try again.")
		return
	}

	if mark < 0 || mark > 100 {
		fmt.Println("Mark should be between 0 and 100.")
		return
	}

	students[student] = mark
	fmt.Println("Student added successfully!")
}

func updateStudentMark(students map[string]int) {
	if len(students) == 0 {
		fmt.Println("Student is empty.")
		return
	}

	var student string
	var mark int

	fmt.Print("Enter a student name to update mark: ")
	if _, err := fmt.Scan(&student); err != nil {
		fmt.Println("Invalid input! Please try again.")
		return
	}

	if _, exist := students[student]; !exist {
		fmt.Println("Student not found!")
		return
	}

	fmt.Print("Enter new mark: ")
	if _, err := fmt.Scan(&mark); err != nil {
		fmt.Println("Invalid input! Please try again.")
		return
	}

	if mark < 0 || mark > 100 {
		fmt.Println("Mark should be between 0 and 100.")
		return
	}

	students[student] = mark
	fmt.Println("Student mark updated successfully!")
}

func deleteStudent(students map[string]int) {
	if len(students) == 0 {
		fmt.Println("Student is empty.")
		return
	}

	var student string

	fmt.Print("Enter a student to delete: ")
	if _, err := fmt.Scan(&student); err != nil {
		fmt.Println("Invalid input! Please try again.")
		return
	}

	if _, exist := students[student]; exist {
		delete(students, student)
		fmt.Println("Student deleted successfully!")
	} else {
		fmt.Println("Student not found!")
	}
}

func searchStudent(students map[string]int) {
	if len(students) == 0 {
		fmt.Println("Student is empty.")
		return
	}

	var student string

	fmt.Print("Enter a student to search: ")
	if _, err := fmt.Scan(&student); err != nil {
		fmt.Println("Invalid input! Please try again.")
		return
	}

	if mark, exist := students[student]; exist {
		fmt.Printf("%s : %d\n", student, mark)
	} else {
		fmt.Println("Student not found!")
	}
}

func displayStudent(students map[string]int) {
	if len(students) == 0 {
		fmt.Println("Student is empty.")
		return
	}

	fmt.Println("\n--- All Students ---")

	for student, mark := range students {
		fmt.Printf("%s : %d\n", student, mark)
	}
}

func calculateAverage(students map[string]int) {
	if len(students) == 0 {
		fmt.Println("Student is empty.")
		return
	}

	totalMark := 0

	for _, mark := range students {
		totalMark += mark
	}

	averageMark := float64(totalMark) / float64(len(students))

	fmt.Printf("Average Mark: %.2f\n", averageMark)
}

func highestLowestMark(students map[string]int) {
	if len(students) == 0 {
		fmt.Println("Student is empty.")
		return
	}

	isFirst := true

	var highestMark int
	var lowestMark int

	for _, mark := range students {
		if isFirst {
			highestMark = mark
			lowestMark = mark
			isFirst = false
		}

		if mark > highestMark {
			highestMark = mark
		}

		if mark < lowestMark {
			lowestMark = mark
		}
	}

	fmt.Printf("Highest Mark: %d\n", highestMark)
	fmt.Printf("Lowest Mark: %d\n", lowestMark)
}

func passFailResult(students map[string]int) {
	if len(students) == 0 {
		fmt.Println("Student is empty.")
		return
	}

	fmt.Println("\n--- Pass/Fail Results ---")

	for student, mark := range students {
		if mark >= 40 {
			fmt.Printf("%s: Pass\n", student)
		} else {
			fmt.Printf("%s: Fail\n", student)
		}
	}
}

func studentGradeManagement() {
	students := map[string]int{
		"Ram":  95,
		"Hari": 65,
		"Sita": 78,
		"Gita": 85,
	}

	addStudent(students)
	updateStudentMark(students)
	deleteStudent(students)
	searchStudent(students)
	displayStudent(students)
	calculateAverage(students)
	highestLowestMark(students)
	passFailResult(students)
}

func main() {
	studentGradeManagement()
}
