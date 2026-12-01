package main

import (
	"fmt"
	"strings"
)

// Level 1 Beginner – Basic frequency counting
// Question 1: Count word frequencies

func countWordFrequencies() {
	words := []string{
		"go", "java", "go", "python",
		"go", "java", "c", "python",
	}

	// Create an empty map called counts.
	counts := make(map[string]int)

	// Count how many times each word appears.
	for _, word := range words {
		counts[word] = counts[word] + 1
	}

	// Print the resulting map.
	for word, frequency := range counts {
		fmt.Printf("%s: %d\n", word, frequency)
	}
}

// Question 2: Count number frequencies
func countNumberFrequencies() {
	numbers := []int{
		1, 2, 3, 2, 1, 4, 2, 3, 1, 5,
	}

	// Create a map[int]int.
	counts := make(map[int]int)

	// Count the occurrences of each number.
	for _, number := range numbers {
		counts[number] = counts[number] + 1
	}

	// Print each number and its frequency.
	for number, frequency := range counts {
		fmt.Printf("%d: %d\n", number, frequency)
	}
}

// Question 3: Count character frequencies
func countCharacterFrequencies() {
	text := "programming"

	// Create a map[rune]int.
	counts := make(map[rune]int)

	// Loop through each character.
	for _, char := range text {
		counts[char] = counts[char] + 1
	}

	// Print each character and its frequency.
	for char, frequency := range counts {
		fmt.Printf("%c: %d\n", char, frequency)
	}
}

// Level 2 Intermediate – Frequency analysis
// Question 4: Find the most frequent word
func mostFrequentWord() {
	words := []string{
		"apple", "banana", "apple",
		"orange", "banana", "apple",
		"mango", "banana",
	}

	// Create an empty map
	counts := make(map[string]int)

	// Count the frequency of every word.
	for _, word := range words {
		counts[word] = counts[word] + 1
	}

	// Find the word that appears most frequently.
	isFirst := true
	var mostFrequentWord string
	var mostFrequentCount int
	for word, frequency := range counts {
		if isFirst {
			mostFrequentWord = word
			mostFrequentCount = frequency
			isFirst = false
		}

		// Find most frequently word
		if frequency > mostFrequentCount {
			mostFrequentCount = frequency
			mostFrequentWord = word
		}
	}

	// Print the word and its frequency.
	fmt.Printf("Most frequent word: %s\n", mostFrequentWord)
	fmt.Printf("Frequency: %d\n", mostFrequentCount)
}

// Question 5: Find the least frequent number
func leastFrequentNumber() {
	numbers := []int{
		10, 20, 30, 10, 20, 10, 40, 50,
	}

	// Create an empty map
	counts := make(map[int]int)

	// Count each number.
	for _, number := range numbers {
		counts[number] = counts[number] + 1
	}

	// Find the number with the lowest frequency.
	isFirst := true
	var lowestFrequencyNumber int
	var lowestFrequency int

	for number, frequency := range counts {
		if isFirst {
			lowestFrequencyNumber = number
			lowestFrequency = frequency
			isFirst = false
		}

		// Find lowest frequency number
		if frequency < lowestFrequency {
			lowestFrequencyNumber = number
			lowestFrequency = frequency
		}
	}

	// Print the number and its frequency.
	fmt.Printf("Least frequent number: %d\n", lowestFrequencyNumber)
	fmt.Printf("Frequency: %d\n", lowestFrequency)
}

// Question 6: Count even and odd numbers
func countEvenOdd() {
	numbers := []int{
		1, 2, 3, 4, 5, 2, 4, 6, 7, 8,
	}

	evenCount := 0
	oddCount := 0

	for _, number := range numbers {
		if number%2 == 0 {
			evenCount++
		} else {
			oddCount++
		}
	}

	fmt.Printf("Even numbers: %d\n", evenCount)
	fmt.Printf("Odd numbers: %d\n", oddCount)
}

// Level 3 Practical – Real-world frequency projects
// Question 7: Word Frequency Analyzer
func wordFrequencyAnalyzer() {
	sentence := "Go is simple, GO is powerful! And go is popular."

	// Convert the entire sentence to lowercase.
	sentence = strings.ToLower(sentence)

	// Convert the sentence into individual words
	words := strings.Fields(sentence)

	// Create an empyt map to store word frequencies.
	counts := make(map[string]int)

	// Count each word
	for _, word := range words {
		// Remove punctuation from the beginning and end.
		word = strings.Trim(word, ".,!?;:\"'()")

		// skip empty words.
		if word == "" {
			continue
		}

		counts[word] = counts[word] + 1
	}

	// Display each word and its frequency.
	fmt.Println("Word Frequency:")

	for word, frequency := range counts {
		fmt.Printf("%s: %d\n", word, frequency)
	}
}

// Understand the logic
// 1. Split the sentence into words
// words := strings.Fields(sentence)

// strings.Fields() split a string whenever there is whitespace and returns a slice of words.
// Result:
// []string{
//     "go", "is", "simple", "and",
//     "go", "is", "powerful", "and",
//     "go", "is", "popular",
// }

// Important concepts to remember
// . strings.Fields() - splits a sentence into words.
// . strings.ToLower() - Convert the entire sentence to lowercase.
// . strings.Trim() - // Remove punctuation from the beginning and end.

// Question 8: Student Vote Counter
func studentVoteCounter() {
	votes := []string{
		"Ram", "Hari", "Ram", "Sita",
		"Hari", "Ram", "Sita", "Hari",
	}

	// Create an empty map.
	counts := make(map[string]int)

	// Count votes for each candidate.
	for _, vote := range votes {
		counts[vote]++
	}

	// Find the candidate with the highest votes.
	isFirst := true
	var highestVoteName string
	var highestVoteCount int

	for name, vote := range counts {
		// Print all candidates and their votes.
		fmt.Printf("%s: %d\n", name, vote)

		if isFirst {
			highestVoteName = name
			highestVoteCount = vote
			isFirst = false
		}

		// Find the candidate with the highest votes.
		if vote > highestVoteCount {
			highestVoteName = name
			highestVoteCount = vote
		}
	}

	// Print the winner.
	fmt.Printf("Winner: %s\n", highestVoteName)
	fmt.Printf("Votes: %d\n", highestVoteCount)
}

// Question 9: Product Sales Frequency
func productSalesFrequency() {
	sales := []string{
		"Laptop", "Laptop",
		"Mouse", "Mouse",
		"Keyboard", "Keyboard",
		"Monitor",
	}

	// Create an empty map.
	counts := make(map[string]int)

	// Count how many times each product was sold.
	for _, product := range sales {
		counts[product]++
	}

	// Find the best-selling and lowest-selling counts.
	isFirst := true

	var bestSelling string
	var bestSellingCount int

	var lowestSellingCount int

	for product, count := range counts {
		if isFirst {
			bestSelling = product
			bestSellingCount = count
			lowestSellingCount = count
			isFirst = false
		}

		// Find the best-selling product.
		if count > bestSellingCount {
			bestSelling = product
			bestSellingCount = count
		}

		// Find the lowest sales count.
		if count < lowestSellingCount {
			lowestSellingCount = count
		}
	}

	// Display the best-selling product.
	fmt.Printf("Best-selling product: %s (%d sales)\n",
		bestSelling, bestSellingCount)

	// Display all products tied for the lowest sales.
	fmt.Printf("Lowest-selling products (%d sales):\n", lowestSellingCount)

	for product, count := range counts {
		if count == lowestSellingCount {
			fmt.Println(product)
		}
	}
}

// Question 10: Duplicate Finder
func duplicateFinder() {
	numbers := []int{
		1, 2, 3, 4, 2, 5, 3, 6, 1, 7, 8, 2,
	}

	// Create an empty map
	counts := make(map[int]int)

	// Count the frequency of each number.
	for _, number := range numbers {
		counts[number] = counts[number] + 1
	}

	totalDuplicate := 0

	// Find numbers that appear more than once.
	for number, frequency := range counts {
		// Print only duplicate numbers and their frequencies.
		if frequency > 1 {
			fmt.Printf("%d: %d\n", number, frequency)

			// Count how many distinct numbers are duplicated.
			totalDuplicate++
		}
	}

	fmt.Printf("Total dupliacte numbers: %d\n", totalDuplicate)
}

func main() {
	countWordFrequencies()
	countNumberFrequencies()
	countCharacterFrequencies()
	mostFrequentWord()
	leastFrequentNumber()
	countEvenOdd()
	wordFrequencyAnalyzer()
	studentVoteCounter()
	productSalesFrequency()
	duplicateFinder()
}
