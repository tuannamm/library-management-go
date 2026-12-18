package model

import "time"

type Library struct {
	Books     map[string]Book
	Borrowers map[string]Borrower
	Loans     map[string]Loan
}

func NewLibrary() *Library {
	return &Library{
		Books:     make(map[string]Book),
		Borrowers: make(map[string]Borrower),
		Loans:     make(map[string]Loan),
	}
}

type Book struct {
	ID       string
	Title    string
	Author   string
	Borrowed bool
}

type Borrower struct {
	ID   string
	Name string
}

type Loan struct {
	ID         string
	BookID     string
	BorrowerID string
	Returned   bool
	BorrowedAt time.Time
	ReturnedAt time.Time
}
