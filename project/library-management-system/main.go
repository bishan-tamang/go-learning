package main

import "fmt"

type Book struct {
	ID          int
	Title       string
	Author      string
	Category    string
	ISBN        string
	IsAvailable bool
}

// CREATE - Add a new book
func addBook(books []Book, newBook Book) ([]Book, bool) {
	fmt.Println("----- Add Book -----")

	// Validate new book information
	if newBook.ID <= 0 || newBook.Title == "" ||
		newBook.Author == "" || newBook.Category == "" ||
		newBook.ISBN == "" {
		return books, false
	}

	// Check duplicate Book ID
	for _, book := range books {
		if book.ID == newBook.ID {
			return books, false
		}
	}

	return append(books, newBook), true
}

// READ - Display available books
func displayBook(books []Book) {
	fmt.Println("\n----- Display Available Books -----")

	found := false

	for _, book := range books {
		if book.IsAvailable {
			fmt.Printf("\nID: %d\n", book.ID)
			fmt.Printf("Title: %s\n", book.Title)
			fmt.Printf("Author: %s\n", book.Author)
			fmt.Printf("Category: %s\n", book.Category)
			fmt.Printf("ISBN: %s\n", book.ISBN)
			fmt.Printf("Is Available: %v\n", book.IsAvailable)

			found = true
		}
	}

	if !found {
		fmt.Println("No available books found.")
	}
}

// SEARCH - Find book by ID
func findBookByID(books []Book, id int) (Book, bool) {
	for _, book := range books {
		if book.ID == id {
			return book, true
		}
	}

	return Book{}, false
}

// UPDATE - Update book information
func updateBook(books []Book, id int, author string, isAvailable bool) ([]Book, bool) {
	fmt.Println("\n----- Update Book Information -----")

	for i := range books {
		if books[i].ID == id {
			if author == "" {
				return books, false
			}

			books[i].Author = author
			books[i].IsAvailable = isAvailable

			return books, true
		}
	}

	return books, false
}

// DELETE - Delete a book
func deleteBook(books []Book, id int) ([]Book, bool) {
	fmt.Println("\n----- Delete Book -----")

	for i := range books {
		if books[i].ID == id {
			return append(books[:i], books[i+1:]...), true
		}
	}

	return books, false
}

// BORROW - Borrow an available book
func borrowBook(books []Book, id int) ([]Book, bool) {
	fmt.Println("\n----- Borrow Book -----")

	for i := range books {
		if books[i].ID == id {
			if !books[i].IsAvailable {
				return books, false
			}

			books[i].IsAvailable = false
			return books, true
		}
	}

	return books, false
}

// RETURN - Return a borrowed book
func returnBook(books []Book, id int) ([]Book, bool) {
	fmt.Println("\n----- Return Book -----")

	for i := range books {
		if books[i].ID == id {
			if books[i].IsAvailable {
				return books, false
			}

			books[i].IsAvailable = true
			return books, true
		}
	}

	return books, false
}

// TRACK - Display available and borrowed books
func trackBook(books []Book) {
	fmt.Println("\n----- Track Books -----")

	availableCount := 0
	borrowedCount := 0

	for _, book := range books {
		if book.IsAvailable {
			fmt.Printf("Available: ID: %d | Title: %s\n",
				book.ID, book.Title)
			availableCount++
		} else {
			fmt.Printf("Borrowed: ID: %d | Title: %s\n",
				book.ID, book.Title)
			borrowedCount++
		}
	}

	fmt.Printf("\nTotal Available Books: %d\n", availableCount)
	fmt.Printf("Total Borrowed Books: %d\n", borrowedCount)
}

func main() {
	books := []Book{
		{
			ID:          101,
			Title:       "Go",
			Author:      "Robert",
			Category:    "Programming",
			ISBN:        "9780134190440",
			IsAvailable: true,
		},
		{
			ID:          102,
			Title:       "Clean Code",
			Author:      "Martin",
			Category:    "Software Engineering",
			ISBN:        "9780132350884",
			IsAvailable: false,
		},
		{
			ID:          103,
			Title:       "Atomic Habits",
			Author:      "James",
			Category:    "Self-Help",
			ISBN:        "9780735211292",
			IsAvailable: true,
		},
	}

	// CREATE
	newBook := Book{
		ID:          104,
		Title:       "Introduction to Algorithms",
		Author:      "Thomas",
		Category:    "Computer Science",
		ISBN:        "9780262046305",
		IsAvailable: true,
	}

	var success bool

	books, success = addBook(books, newBook)

	if success {
		fmt.Println("Book added successfully.")
	} else {
		fmt.Println("Invalid book information or duplicate ID.")
	}

	// READ
	displayBook(books)

	// SEARCH
	book, found := findBookByID(books, 102)

	if found {
		fmt.Println("\n----- Book Found -----")
		fmt.Printf("ID: %d\n", book.ID)
		fmt.Printf("Title: %s\n", book.Title)
		fmt.Printf("Author: %s\n", book.Author)
		fmt.Printf("Category: %s\n", book.Category)
		fmt.Printf("ISBN: %s\n", book.ISBN)
		fmt.Printf("Is Available: %v\n", book.IsAvailable)
	} else {
		fmt.Println("\nBook not found.")
	}

	// UPDATE
	books, success = updateBook(books, 103, "Bishan", true)

	if success {
		fmt.Println("Book updated successfully.")
	} else {
		fmt.Println("Book not found or invalid information.")
	}

	// BORROW
	books, success = borrowBook(books, 101)

	if success {
		fmt.Println("Book borrowed successfully.")
	} else {
		fmt.Println("Book not found or already borrowed.")
	}

	// RETURN
	books, success = returnBook(books, 102)

	if success {
		fmt.Println("Book returned successfully.")
	} else {
		fmt.Println("Book not found or already available.")
	}

	// DELETE
	books, success = deleteBook(books, 103)

	if success {
		fmt.Println("Book deleted successfully.")
	} else {
		fmt.Println("Book not found.")
	}

	// TRACK
	trackBook(books)
}
