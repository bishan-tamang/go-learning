package main

import (
	"fmt"
	"sort"
)

// 1. What is maps?
// A map is a built-in data structure that stores data in key-value pairs, allowing us to access, add, update, and delete values using their keys.
// Think of a map like a dictionary: you use a key to find its corresponding values.

// For example, imagine storing student information:
// Key			Value
// name			Bishan
// age 			22
// city			Lalitpur

// Here:
// . Key: used to identify the data
// . Vlaue: The actual data associated with that key.

// Here's the code:
func sampleMaps() {
	studentInformation := map[string]string{
		"Name": "Bishan",
		"Age":  "22",
		"City": "Lalitpur",
	}

	fmt.Println(studentInformation)
}

// Understandt this declaration:
// map(string)int

// . map - creates a map type.
// . string - the key type.
// . string - the value type.

// This map stores string keys and string values.

// Other common map types include:
func otherCommonMapTypes() {
	// string and float64
	price := map[string]float64{
		"laptop":   850.50,
		"Keyboard": 45.00,
	}

	// int and string
	userIds := map[int]string{
		101: "Bishan",
		102: "Mamita",
	}

	// string and boolean
	activeUser := map[string]bool{
		"Ram":  true,
		"Sita": false,
	}

	fmt.Println(price)
	fmt.Println(userIds)
	fmt.Println(activeUser)
}

// Real-world usage: map[string]User for looking up users by username, or map[string]int for counting occurrences.

// 2. Creating maps - the three patterns you need
// Pattern A: Create and initialize a map
// Use this when you already know the initial values.
func createAndInitializeAMap() {
	ages := map[string]int{
		"Ram":  22,
		"Hari": 23,
	}

	fmt.Println(ages)
}

// Pattern B: Create an empty map using make
// Use this when you'll add data later.
func usingMake() {
	ages := make(map[string]int)
	fmt.Println("Before adding keys and values:", ages)

	ages["Bishan"] = 22
	ages["Mamita"] = 21

	fmt.Println("After adding keys and values:", ages)
}

// // An empty map created with make is ready for assignments.

// Pattern C: Declare a nil map
func nilMaps() {
	var ages map[string]int

	fmt.Println(nil == ages) // Output: true
	fmt.Println(len(ages))   // Output: 0

	fmt.Println(ages)
}

// You can read from a nil map, but you cannot assign new entries to it.

// Let's try to assign nil map
func assignNillMap() {
	var ages map[string]int

	// ages["Ram"] = 22

	fmt.Println(ages)

	// Output: // PANIC: assignment to entry in nil map
}

// Remember this distinction:
// . nil map: can be read but cannot accept assignments.
// . Initialized empty map: can be read and modified.

// To fix it, initialize the map first using map literal or make.
// For most practical situations, use a map literal or make.

// 3. Add, update, read and delete - the four essential operations.
// There are the operations you'll used most ofthen.

// A. Add a new key-value pari
func addNewKeyValue() {
	// Using make
	ages := make(map[string]int)

	ages["Ram"] = 21
	ages["Hari"] = 22

	fmt.Println(ages)

	// If a key is not in the map, Go automatically adds it with the given value.

	// Using map literal
	userIds := map[int]string{
		101: "Bishan",
		102: "Mamita",
	}

	userIds[103] = "Sophia"

	fmt.Println(userIds)
}

// B. Update an existing value
func updateAnExistingValue() {
	prices := map[string]float64{
		"Laptop": 499.99,
		"PS5":    999.99,
	}

	fmt.Println("Before update an exixting value: ", prices)

	prices["PS5"] = 799.00
	fmt.Println("After update an existing vlaue: ", prices)

	prices["Mouse"] = 49.99 // Creates a new entry
	fmt.Println(prices)
}

// Remember:
// . If PS5 already exists, its value is replaced. If it doesn't exist, the assignment creates a new entry (one complete key-value pair).

// Remember:
// . Entry means One complete key-value pair in a map.

// C. Read/Access a value from map
func accessAValueFromMap() {
	// Studnet mark
	marks := map[string]int{
		"Bishan": 99,
		"Mamita": 98,
	}

	fmt.Println("The mark of Bishan is", marks["Bishan"]) // Output: 99

	// What if the key doen't exit?
	fmt.Println(marks["Sophia"]) // Output: 0
}

// Because the value type is int, So Go returns it zero vlaue, 0, when the key doen't exist. It doen't throw an error.
// This creates an important problem: how do you distinguish a missing key from a key whose value is actually 0?
// We'll solve that next.

// D. Delete an entry
func deleteAnEntry() {
	ages := map[string]int{
		"Mamita": 21,
		"Bishan": 22,
		"Hari":   23,
	}

	fmt.Println("Before delete an entry:", ages)

	delete(ages, "Hari")
	fmt.Println("Afte delete an entry:", ages)
	// If key exists, it's removed.

	delete(ages, "Sita")
	fmt.Println("Delete an non-existing entry:", ages)
	// If doesn't exist, delete does nothing.
}

// There four operations from the foundation of almost evey map-based program.

// 5. The comma-ok pattern - one of the most important Go pattern
// Suppose you have this map.
func commaOk() {
	stock := map[string]int{
		"Laptop": 10,
		"Mouse":  0,
	}

	// If you access a missing key, the result is 0.
	fmt.Println(stock["Keyboard"]) // Output: 0

	// But "Mouse" also has a stock value of 0.
	fmt.Println(stock["Mouse"]) // Output: 0
}

// Use the comma-ok pattern to check whether the key exits.
func commaOkPattern() {
	stock := map[string]int{
		"Laptop": 10,
		"Mouse":  0,
	}

	quantity, ok := stock["Mouse"]

	if ok {
		fmt.Println("Stock:", quantity)
	} else {
		fmt.Println("Product not found!")
	}

	// Output: Stock: 0
}

// Now try a missing product:
func missingProduct() {
	stock := map[string]int{
		"Laptop": 10,
		"Mouse":  0,
	}

	quantity, ok := stock["Keyboard"]

	if !ok {
		fmt.Println("Product not found")
	} else {
		fmt.Println("Stock:", quantity)
	}

	// Output: Product not found
}

// The key idea is:
// value, ok := myMap[key]
// . value contains the value stored in the map
// . ok tells you whether the key exist (true) or doen't exist (false).
// . If the key doesn't exist, value gets the zero value of its data type.
// . Even if the stored value is 0, false, or "", ok will still be true if the key exist.

// Remember: value tells you what is stored, and ok tells you whether the key exist.

// A real-world example: user lookup
func realWorldExample() {
	users := map[int]string{
		101: "Ram",
		102: "Sita",
	}

	id := 103

	name, ok := users[id]

	if !ok {
		fmt.Println("User not found")
		return
	}

	fmt.Println(name)
}

// 6. Looping through maps with range
// You can also range to process every entry in a map.
func loopingWithRange() {
	marks := map[string]int{
		"Ram":  85,
		"Sita": 92,
		"Hari": 78,
	}

	// Loop through range
	for studentName, mark := range marks {
		fmt.Println(studentName, mark)
	}
}

// This print each student name and mark, but the order is not guaranted.
// For example, you might see Ram first in one run and Hari in another. Don't rely on map iteration order.

// loop through only the keys
func loopThroughOnlyKeys() {
	marks := map[string]int{
		"Ram":  85,
		"Sita": 92,
		"Hari": 78,
	}

	// Loop through only the keys
	for name := range marks {
		fmt.Println("Only key:", name)
	}
}

// Loop through only the values
func loopThroughOnlyValues() {
	marks := map[string]int{
		"Ram":  85,
		"Sita": 92,
		"Hari": 78,
	}

	// Loop through only the values
	for _, mark := range marks {
		fmt.Println("Only value:", mark)
	}

	// The underscore _ ignores the key.
}

// When you need to sorted output
// If you need a consistent order, such an in reports or tests, collect the keys and sort them.
// In Go, you can not directly sort a map. Go maps do not maintain a guaranteed order.

// If you want sorted output from a a map, you should:
// 1. Collect the map keys into a slice.
// 2. Sort the slice
// 3. Loop through the sorted slice
// 4. Access the map values using those keys.

func sortedOutput() {
	marks := map[string]int{
		"Ram":  85,
		"Sita": 92,
		"Hari": 78,
	}

	names := make([]string, 0, len(marks))

	for name := range marks {
		names = append(names, name)
	}

	sort.Strings(names)

	for _, name := range names {
		fmt.Println(name, marks[name])
	}
}

// Now the output is correctly ordered alphabetically by name.

// Remember: Maps are excellent for lookup. Slice are useful when you need ordering. In Go, you'll often use them together.

// 7. The most practical map pattern: counting frequencies
// This is one of the best exercise for learning maps because it combines loops, conditions and map assignments.

// Suppose you want to count how many times each word appears.
func countingFrequencies() {
	words := []string{
		"go", "java", "go", "python", "go", "java",
	}

	counts := make(map[string]int)

	for _, word := range words {
		counts[word]++
	}

	fmt.Println(counts)
}

// The resulting counts are:
// map[go:3 java:2 python:1]

// The display order may different because map iteration order is unspecified.

// Why does counts[words]++ work?
// a. First, understand what counts is
// counts := make(map[string]int)

// This create an empty map.

// Understand its data types:
// map[string]int

// part			Meaning
// map			- Create a map
// string		- key date type
// int			- value date type

// For example, this map can store:
// Key(string)			Value(int)
// "go"					3
// "java"				2
// "python"				1

// b. Understant how to access a map values
// Suppose you have:
// counts := map[string]int{
// "go": 2,
// "java": 1,
// }

// You can access a value using its key:
// fmt.Println(counts["go"])
// Output: 2

// Because "go" is the key, and its corresponding value is 2.

// c. What happens when a key doen't exist?
// Suppose:
// counts := make(map[string]int)

// Your map is empty.

// Now execute:
// fmt.Println(counts["go"])
// Output: 0

// Why does Go return 0?
// Because the value type of you map is int.

// Go provides a zero value when you read a missing key.

// Data Type		Zero value
// int				0
// string			""
// bool 			false
// float64			0

// Important: Reading a missing key doesn't insert it into the map.

// d. Understant the ++ operator
// In Go:
// number := 5
// number++

// Now:
// fmt.Println(numbers)
// Output: 6

// ++ means increase the value by 1.
// It is equivalent to:
// number = number + 1

// e. Now combine both concepts
// Let's understand:
// counts[word]++

// This combines two concepts:
// . Accessing a map value.
// . Increasing a value by 1.

// It is eqivalent to:
// counts[word] = counts[word] + 1

// Let's assume:
// counts := make(map[string]int)
// word := "go"

// Now Go executes:
// counts[word]++

// Step by Step:
// Step		Go Operation			Result
// 1		word					"go"
// 2		counts[word]			count["go"]
// 3		check if "go" exist		No
// 4		Read missing key		0
// 5		Add 1					0 + 1
// 6		Assign the result		counts["go"] = 1

// Now your map contains:
// Key			Value
// "go"			1

// Important: The assignment creates the key in the map.

// f. What if the key already exists?
// Now, let's execute the same opeartion again.

// Initially:
// counts := map[string]int{
//     "go": 1,
// }

// Execute:
// counts["go"]++

// Go perfroms:
// counts["go"] = counts["go"] + 1

// Step			Operation			Result
// 1			Read counts["go"]	1
// 2			Add 1				1 + 1
// 3			Assign result		2

// Now:
// Key			Value
// "go"			2

// Notice that Go does not create another "go" key. It updates the existing key's value.

// This pattern is useful for:
// . Counting product categories.
// . Counting HTTP status codes.
// . Tracking votes.
// . Counting words in text.
// . Calculating how many orders belong to each customer.

// Another useful pattern: group items
// Suppose you have a list of product names, and want to count products by category.

func groupItems() {
	categories := []string{
		"Electronics", "Books", "Electronics",
		"Clothing", "Books", "Electronics",
	}

	counts := make(map[string]int)

	for _, product := range categories {
		counts[product]++
	}

	fmt.Println(counts)
}

// Once you understand frequency counting, you can solve many data-processing problems with maps.

// 8. Maps with functions
// Just like slices, maps can be passed to functions. The important difference is that a map value refers to shared underlaying map data, so changes
// to entire made through a function parameter are visible to the caller.

// Example: Update a user's score
func updateScore(score map[string]int, name string, socre int) {
	score[name] = socre
}

// The function can update exiting enteries and add new ones.

// What if you assign a new map inside the function?
// func replaceMap(m map[string]int) {
//     m = make(map[string]int)
//     m["Ram"] = 100
// }

// This does not replace the caller's map variable. The function's parameter now refers to a different map.
// For most everyday functions, simply pass a map to read or modify its entries. If you need to replace the caller's map, return the new map and assign it at
// the call site.
// func newScores() map[string]int {
// 	return map[string]int{"Ram": 100}
// }

// scores := newScores()

// Best practice: Be clear about wheather a function reads a map, modifies it, or returns a replacement. This makes your code easier to understand and maintain.

// 9. Maps are reference-like, not ordinary independent copies
// Consider this example:
func mapsAreReferenceLike() {
	original := map[string]int{
		"Ram": 70,
	}

	other := original

	other["Ram"] = 99

	fmt.Println(original["Ram"]) // Output: 99
}

// Why did original change?
// Assigning a map to another variable does not copy all its entires into an independent map. Both variables refers to the same underlaying map data.

// If you want an independent copy of a  map, follow these 3 simple steps.
func copiesEntries() {
	// Step 1: Create your original map
	original := map[string]int{
		"Ram":  70,
		"Sita": 90,
	}
	// This is original map.

	// Step 2: Create a new empty map using make()
	copied := make(map[string]int, len(original))
	// Understand this:
	// make() creates a new map.
	// map[string]int defines the map's key and value types.
	// len(original) gives the number of entires in the original map and provides a capacity hint.

	// Now you have two separate maps.

	// Step 3: Copy entires using for range
	for key, value := range original {
		copied[key] = value
	}

	// This loop takes every key and value from original and puts them into copied.

	// Change copied map
	copied["Ram"] = 99

	// Display the original and copied map after change copied map
	fmt.Println("Original:", original) // Output: Original: map[Ram:70 Sita:90]
	fmt.Println("Copied:", copied)     // Output: Copied: map[Ram:99 Sita:90]
}

// Remember these 3 steps
// 1. Create the original map.
// 2. Create a new empty map using make().
// 3. Use for range to copy every key and value

// 10. What can be a map key?
// Map keys must be a comparable type.

// Common valid key types include:
// . string
// . int, int64 and other numeric types
// . bool
// . Pointers
// . Arrays whose elements types are comparable
// . Structs whoses fields are all comparable

// For example:
// users := map[int]string{
// 	101: "Ram",
// 	102: "Sita",
// }

// You can also use a struct as a key:
// type Coordinate struct {
// 	x int
// 	y int
// }

//	locations := map[Coordinate]string{
//		{x: 10, y: 20}: "office",
//		{x: 30, y: 40}: "Home",
//	}

// However, slice, maps and functions cannot be map keys.
// This is invalid:
// Invalid: a slice is not comparable.
// data := map[[]int]stirng{}

// Practical rule: For most beginner and intermediate backend work, string and integer keys will cover the majority of your needs.

// 11. Nested maps - useful, but don't overuse them
// 11.1 What is nested map?
// A nested map is simply a mpa inside another map.

// First, remember a normal map:
func normalMap() {
	student := map[string]string{
		"name": "Ram",
		"city": "Kathmandu",
	}

	fmt.Println(student)

	// Here:
	// "name" is a key.
	// "Ram"is a value.
	// "city" is a key.
	// "Kathmandu" is a value.

	// Now imagine you want to store multiple students, with each student having their own information.
	// That's where nested maps become userful!.
}

// 11.2 Nested map syntax
// map[string]map[string]string

// Let's understand it:
// syntax				Meaning
// map					Create a map
// string				Outer map key type
// map[string]string	Inner map
// string				Inner map value type

// In simple words, this means a map whose values are also maps.

// For example:
func nestedMap() {
	students := map[string]map[string]string{
		"student1": {
			"name": "Ram",
			"city": "kathmandu",
		},
		"Student2": {
			"name": "Hari",
			"city": "Lalitpur",
		},
	}

	fmt.Println(students)

	// Output:
	// map[student1:map[city:Kathmandu name:Ram]
	// student2:map[city:Pokhara name:Hari]]
}

// Notice the structure:
// Outer map: students
// student1
// name					Ram
// city					Kathmandu

// student2
// name					Hari
// city					Lalitpur

// 11.3 Accessing nested map values
// How do you access Ram's city?
// fmt.Println(students["student1"]["city"])
// Output: Kathamandu

// How does this work?
// students["student1"]

// First, access the inner map belonging to student1.
// studnets["studnet1"]["city"]

// Then, access the city value from that inner map.
// Remember: Outer key first, inner key second.

// Nested maps are useful for grouped counts or simple lookups. For richer data structures, structs are often clearer.

// 12. Common mistakes and best practices
// Common mistke									Correct approach
// Assigning to a nil map							Initialize it with make or a map literal
// Assuming a missing key causes an error			Use the comma-ok pattern
// Confusing missing values with zero values		Check ok when existene matters
// Assuming map iteration is ordered				Sort keys if you need consistent output
// Expecting other := original to copied entries	Create a new map and copy entries
// Assigning into an uninitialized nested map		Initialize the inner map
// Using a slice as map key							Use a comparable type, such as string or integer
// Accessing a map concurrenlty without protection	Use synchronization or another concurreny-safe design

// A note on concurrency
/*
Regular Go maps are not safe for concurrent reads and writes without synchronization. If multiple goroutines access a map and at least one modifies
it, protect access with a sync.Mutex or sync.RWMutex, or choose a design that avoids shared mutable state. You don't need to master concurrency yet,
but remember this rule before building concurrent web services.
*/

// A note on performance
/*Maps provide convenient lookups without needing to scan every entry. They are excellent for finding a value by key or checking membership.
However, map iteration order is unspecified, and map operations should not be assumed to be universally faster than every alternative.
Choose the data structure that matches the job.
*/

func main() {
	sampleMaps()
	otherCommonMapTypes()
	createAndInitializeAMap()
	usingMake()
	nilMaps()
	assignNillMap()
	addNewKeyValue()
	updateAnExistingValue()
	accessAValueFromMap()
	deleteAnEntry()
	commaOk()
	commaOkPattern()
	missingProduct()
	realWorldExample()
	loopingWithRange()
	loopThroughOnlyKeys()
	loopThroughOnlyValues()
	sortedOutput()
	countingFrequencies()
	groupItems()
	socres := map[string]int{
		"Ram": 70,
	}

	updateScore(socres, "Ram", 95)
	updateScore(socres, "Sita", 88)
	mapsAreReferenceLike()
	copiesEntries()
	normalMap()
	nestedMap()
}
