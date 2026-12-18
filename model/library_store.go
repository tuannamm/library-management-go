package model

import (
	"fmt"
	"strings"
	"time"

	"namntt/library-management-go/utils"
)

func (library *Library) AddBook(title, author string) (Book, error) {
	id, err := utils.GenerateID()
	if err != nil {
		return Book{}, fmt.Errorf("khong the tao ma sach: %w", err)
	}
	book := Book{ID: id.String(), Title: title, Author: author}
	library.Books[book.ID] = book
	return book, nil
}

func (library *Library) AddBorrower(name string) (Borrower, error) {
	id, err := utils.GenerateID()
	if err != nil {
		return Borrower{}, fmt.Errorf("khong the tao ma nguoi muon: %w", err)
	}
	borrower := Borrower{ID: id.String(), Name: name}
	library.Borrowers[borrower.ID] = borrower
	return borrower, nil
}

func (library *Library) BorrowBook(bookID, borrowerID string) error {
	book, ok := library.Books[bookID]
	if !ok {
		return fmt.Errorf("khong tim thay sach %s", bookID)
	}
	if book.Borrowed {
		return fmt.Errorf("sach %s da duoc muon", bookID)
	}
	if _, ok := library.Borrowers[borrowerID]; !ok {
		return fmt.Errorf("khong tim thay nguoi muon %s", borrowerID)
	}
	id, err := utils.GenerateID()
	if err != nil {
		return fmt.Errorf("khong the tao ma luot muon: %w", err)
	}
	book.Borrowed = true
	library.Books[bookID] = book
	library.Loans[id.String()] = Loan{ID: id.String(), BookID: bookID, BorrowerID: borrowerID, BorrowedAt: time.Now()}
	return nil
}

func (library *Library) ReturnBook(id string) error {
	for loanID, loan := range library.Loans {
		if loan.BookID == id && !loan.Returned {
			loan.Returned = true
			loan.ReturnedAt = time.Now()
			library.Loans[loanID] = loan
			book := library.Books[id]
			book.Borrowed = false
			library.Books[id] = book
			return nil
		}
	}
	return fmt.Errorf("sach %s khong dang duoc muon", id)
}

func (library *Library) SearchBooks(query string) []Book {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return nil
	}
	var found []Book
	for _, book := range library.Books {
		if strings.Contains(strings.ToLower(book.Title), query) || strings.Contains(strings.ToLower(book.Author), query) {
			found = append(found, book)
		}
	}
	return found
}
