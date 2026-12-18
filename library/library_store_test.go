package library

import (
	"testing"

	"namntt/library-management-go/model"
)

func TestBorrowAndReturn(t *testing.T) {
	library := model.NewLibrary()
	book, err := library.AddBook("Go", "Author")
	if err != nil {
		t.Fatal(err)
	}
	borrower, err := library.AddBorrower("An")
	if err != nil {
		t.Fatal(err)
	}
	if err := library.BorrowBook(book.ID, "missing"); err == nil {
		t.Fatal("expected missing borrower error")
	}
	if library.Books[book.ID].Borrowed || len(library.Loans) != 0 {
		t.Fatal("failed borrow changed library")
	}
	if err := library.BorrowBook(book.ID, borrower.ID); err != nil {
		t.Fatal(err)
	}
	if err := library.BorrowBook(book.ID, borrower.ID); err == nil {
		t.Fatal("expected already borrowed error")
	}
	if err := library.ReturnBook(book.ID); err != nil {
		t.Fatal(err)
	}
	if library.Books[book.ID].Borrowed {
		t.Fatal("returned book remains borrowed")
	}
	if err := library.ReturnBook(book.ID); err == nil {
		t.Fatal("expected already returned error")
	}
	if len(library.SearchBooks("AUTHOR")) != 1 {
		t.Fatal("case-insensitive search failed")
	}
}
