package main

import "fmt"

// Level 3: Frequency counting and grouping
// Goal: Master one of the most important real-world uses of maps.

// Exercise 11: Word Frequency Counter
func wordFrequencyCounter() {
	words := []string{
		"go", "java", "go", "python",
		"java", "go", "python", "go",
	}

	// Create an empty map.
	counts := make(map[string]int)

	// Count how many times each word appears.
	for _, word := range words {
		counts[word]++
	}

	fmt.Println("\n--- Word Frequency Counter ---")

	// Display each word and its frequency.
	for word, frequency := range counts {
		fmt.Printf("Word: %s, Frequency: %d\n", word, frequency)
	}
}

// Exercise 12: Character Frequency Counter
func characterFrequencyCounter() {
	word := "programming"

	// Create an empty map.
	counts := make(map[rune]int)

	// Count how many times each character appears.
	for _, char := range word {
		counts[char]++
	}

	fmt.Println("\n--- Character Frequency Counter ---")

	// Display each character and its frequency.
	for char, frequency := range counts {
		fmt.Printf("%c: %d\n", char, frequency)
	}
}

// Exercise 13: Product Category Counter
func productCategoryCounter() {
	categories := []string{
		"Electronics",
		"Books",
		"Electronics",
		"Clothing",
		"Books",
		"Electronics",
		"Clothing",
	}

	// Create an empty map.
	counts := make(map[string]int)

	// Count products belonging to each category.
	for _, category := range categories {
		counts[category]++
	}

	fmt.Println("\n--- Product Category Counter ---")

	// Display category names and their counts.
	for category, count := range counts {
		fmt.Printf("%s: %d\n", category, count)
	}
}

// Exercise 14: Most Frequently Appearing Word
func mostFrequentWord() {
	words := []string{
		"go", "java", "go", "python",
		"go", "java", "go", "python",
	}

	// Create an empty map.
	counts := make(map[string]int)

	// Count the frequency of every word.
	for _, word := range words {
		counts[word]++
	}

	// Handle an empty map.
	if len(counts) == 0 {
		fmt.Println("No words available.")
		return
	}

	var highestFrequency int

	// Find the highest frequency.
	for _, frequency := range counts {
		if frequency > highestFrequency {
			highestFrequency = frequency
		}
	}

	fmt.Println("\n--- Most Frequently Appearing Word ---")

	// Display all words with the highest frequency.
	for word, frequency := range counts {
		if frequency == highestFrequency {
			fmt.Printf("Word: %s, Frequency: %d\n", word, frequency)
		}
	}
}

// Exercise 15: Least Frequently Appearing Product
func leastFrequentProduct() {
	products := []string{
		"Laptop", "Mouse",
		"Laptop", "Keyboard",
		"Mouse", "Monitor",
	}

	// Create an empty map.
	counts := make(map[string]int)

	// Count each product's frequency.
	for _, product := range products {
		counts[product]++
	}

	// Handle an empty map.
	if len(counts) == 0 {
		fmt.Println("No products available.")
		return
	}

	var leastFrequency int
	isFirst := true

	// Find the lowest frequency.
	for _, frequency := range counts {
		if isFirst || frequency < leastFrequency {
			leastFrequency = frequency
			isFirst = false
		}
	}

	fmt.Println("\n--- Least Frequently Appearing Product ---")

	// Display all products with the lowest frequency.
	for product, frequency := range counts {
		if frequency == leastFrequency {
			fmt.Printf("Product: %s, Frequency: %d\n", product, frequency)
		}
	}
}

func main() {
	wordFrequencyCounter()
	characterFrequencyCounter()
	productCategoryCounter()
	mostFrequentWord()
	leastFrequentProduct()
}
