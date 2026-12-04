package main

import "fmt"

// Level 4: Maps with functions and copying

// Exercise 16: Update Student Scores
func updateStudentScores(scores map[string]int, name string, score int) {
	scores[name] = score
}

// Exercise 17: Calculate Total Marks
func calculateTotalMarks(marks map[string]int) int {
	total := 0

	for _, mark := range marks {
		total += mark
	}

	return total
}

// Exercise 18: Copy a Map
func copyStudentMarks() {
	// Create an original student marks map.
	originalMarks := map[string]int{
		"Ram":  95,
		"Hari": 88,
		"Sita": 55,
		"Gita": 75,
	}

	// Create an independent copy.
	copiedMarks := make(map[string]int)

	// Copy all entries using range.
	for name, mark := range originalMarks {
		copiedMarks[name] = mark
	}

	// Change a value in the copied map.
	copiedMarks["Sita"] = 99

	fmt.Println("\n--- Copy a Map ---")
	fmt.Println("Original Student Marks:", originalMarks)
	fmt.Println("Copied Student Marks:", copiedMarks)
}

// Exercise 19: Find Duplicate Values
func duplicateMarks() {
	marks := map[string]int{
		"Ram":    80,
		"Hari":   90,
		"Sita":   80,
		"Bishan": 70,
		"Mamita": 90,
	}

	// Create an empty map to count marks.
	counts := make(map[int]int)

	// Count how many times each mark appears.
	for _, mark := range marks {
		counts[mark]++
	}

	fmt.Println("\n--- Find Duplicate Values ---")

	total := 0
	foundDuplicate := false

	// Display duplicated marks.
	for mark, frequency := range counts {
		if frequency > 1 {
			fmt.Printf("Mark: %d, Students: %d\n", mark, frequency)

			total += frequency
			foundDuplicate = true
		}
	}

	// Display the result.
	if foundDuplicate {
		fmt.Println("Total students with duplicate marks:", total)
	} else {
		fmt.Println("No duplicate marks found.")
	}
}

// Exercise 20: Merge Two Maps
func mergeMaps() {
	map1 := map[string]int{
		"Laptop": 10,
		"Mouse":  20,
	}

	map2 := map[string]int{
		"Laptop":   50,
		"Keyboard": 15,
		"Monitor":  12,
	}

	// Create a third map.
	map3 := make(map[string]int)

	// Copy entries from the first map.
	for product, quantity := range map1 {
		map3[product] = quantity
	}

	// Copy entries from the second map.
	// If a key already exists, the second value overwrites it.
	for product, quantity := range map2 {
		map3[product] = quantity
	}

	// Display the merged map.
	fmt.Println("Merged Map:", map3)
}

func main() {
	// Exercise 16: Update Student Scores
	scores := map[string]int{
		"Ram":  95,
		"Hari": 88,
		"Sita": 55,
		"Gita": 75,
	}

	// Update an existing student's score.
	updateStudentScores(scores, "Sita", 89)

	// Add a new student.
	updateStudentScores(scores, "Sophia", 99)

	fmt.Println("--- Update Student Scores ---")
	fmt.Println("Updated map:", scores)

	// Exercise 17: Calculate Total Marks
	marks := map[string]int{
		"Ram":  95,
		"Hari": 88,
		"Sita": 55,
		"Gita": 75,
	}

	fmt.Println("\n--- Calculate Total Marks ---")
	totalMarks := calculateTotalMarks(marks)
	fmt.Printf("Total Marks: %d\n", totalMarks)

	// Exercise 18: Copy a Map
	copyStudentMarks()

	// Exercise 19: Find Duplicate Values
	duplicateMarks()

	// // Exercise 20: Merge Two Maps
	mergeMaps()
}
