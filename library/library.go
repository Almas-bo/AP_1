package library

import "fmt"

// Book is one book in the library (L1).
type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}

// Library stores books in a map keyed by book ID (L2).
type Library struct {
	books map[string]Book
}

// NewLibrary creates an empty library with an initialized map (L2).
func NewLibrary() *Library {
	return &Library{books: make(map[string]Book)}
}

// AddBook adds a new book; the ID must be unique (L3).
func (l *Library) AddBook(b Book) error {
	if _, exists := l.books[b.ID]; exists {
		return fmt.Errorf("book with ID %s already exists", b.ID)
	}
	l.books[b.ID] = b
	return nil
}

// BorrowBook marks a book as borrowed (L4).
func (l *Library) BorrowBook(id string) error {
	book, exists := l.books[id]
	if !exists {
		return fmt.Errorf("book %s not found", id)
	}
	if book.IsBorrowed {
		return fmt.Errorf("book %s is already borrowed", id)
	}
	book.IsBorrowed = true
	l.books[id] = book // the map holds copies, so the changed copy is written back
	return nil
}

// ReturnBook marks a borrowed book as available again (L5).
func (l *Library) ReturnBook(id string) error {
	book, exists := l.books[id]
	if !exists {
		return fmt.Errorf("book %s not found", id)
	}
	if !book.IsBorrowed {
		return fmt.Errorf("book %s is not borrowed", id)
	}
	book.IsBorrowed = false
	l.books[id] = book
	return nil
}

// ListAvailableBooks returns only the books that are not borrowed (L6).
func (l *Library) ListAvailableBooks() []Book {
	var available []Book
	for _, book := range l.books {
		if !book.IsBorrowed {
			available = append(available, book)
		}
	}
	return available
}
