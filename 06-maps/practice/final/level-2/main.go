package main

import (
	"fmt"
	"sort"
)

// Level 2: Looping and sorting maps
// Goal: Learn to process map data using range, conditions, and sorting.

// Exercise 6: Display Student Marks
func dispalyStudentMarks() {
	marks := map[string]int{
		"Ram":    85,
		"Hari":   65,
		"Sita":   92,
		"Bihsna": 78,
	}

	fmt.Println("--- Display Student Marks ---")
	// Display every student's name and marks.
	for name, mark := range marks {
		fmt.Printf("Student name: %s, Mark: %d\n", name, mark)
	}

	// Display only student names.
	for name := range marks {
		fmt.Printf("Student name: %s\n", name)
	}

	// Display only marks.
	for _, mark := range marks {
		fmt.Printf("Mark: %d\n", mark)
	}
}

// Exercise 7: Pass or Fail Analyzer
func passFailAnalyzer() {
	marks := map[string]int{
		"Ram":    39,
		"Hari":   65,
		"Sita":   40,
		"Bihsna": 78,
	}

	// Marks greater than or equal to 40 → Pass and Marks below 40 → Fail.
	fmt.Println("\n--- Pass or Fail Analyzer ---")
	for name, mark := range marks {
		if mark >= 40 {
			fmt.Printf("%s is pass.\n", name)
		} else {
			fmt.Printf("%s is fail.\n", name)
		}
	}
}

// Exercise 8: Highest and Lowest Marks
func highestLowestMarks() {
	marks := map[string]int{
		"Ram":    85,
		"Hari":   65,
		"Sita":   92,
		"Bishan": 78,
	}

	// Find the highest mark.
	isFirst := true
	var highestMark int
	var lowestMark int

	fmt.Println("\n--- Highest and Lowest Marks ---")
	for name, mark := range marks {
		if isFirst {
			highestMark = mark
			lowestMark = mark
			isFirst = false
		}

		// Find the highest mark.
		if mark > highestMark {
			highestMark = mark
		}

		// Find the lowest mark.
		if mark < lowestMark {
			lowestMark = mark
		}

		// Display the student's name and mark.
		fmt.Printf("Student Name: %s, Mark: %d\n", name, mark)
	}

	// Display highest and lowest mark
	fmt.Printf("Highest Mark: %d\n", highestMark)
	fmt.Printf("Lowest Mark: %d\n", lowestMark)
}

// Exercise 9: Count Students
func countStudents() {
	// Create a map containing student names and marks.
	students := map[string]int{
		"Ram":    85,
		"Hari":   65,
		"Sita":   92,
		"Bishan": 78,
	}

	// Count the total number of students.
	total := len(students)

	// Display the total.
	fmt.Printf("\nTotal number of students: %d\n", total)
}

// Exercise 10: Sorted Student Report
func sortedStudentReport() {
	// Create a map containing student names and marks.
	students := map[string]int{
		"Ram":    85,
		"Hari":   65,
		"Sita":   92,
		"Bishan": 78,
	}

	// Collect all student names into a slice.
	studentsName := make([]string, 0, len(students))

	for name := range students {
		studentsName = append(studentsName, name)
	}

	// Sort names alphabetically using sort.Strings().
	sort.Strings(studentsName)

	fmt.Println("\n--- Sorted Student Report---")
	// Display names and marks in alphabetical order.
	for _, name := range studentsName {
		fmt.Printf("Student: %s, Mark: %d\n", name, students[name])
	}
}

func main() {
	dispalyStudentMarks()
	passFailAnalyzer()
	highestLowestMarks()
	countStudents()
	sortedStudentReport()
}
