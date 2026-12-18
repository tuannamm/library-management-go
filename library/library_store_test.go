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
	var loanID string
	for id, loan := range library.Loans {
		loanID = id
		if loan.BorrowedAt.IsZero() || !loan.ReturnedAt.IsZero() {
			t.Fatal("borrow must record a borrow time without a return time")
		}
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
	loan := library.Loans[loanID]
	if !loan.Returned || loan.ReturnedAt.IsZero() || loan.ReturnedAt.Before(loan.BorrowedAt) {
		t.Fatal("return must record a return time after the borrow time")
	}
	if err := library.ReturnBook(book.ID); err == nil {
		t.Fatal("expected already returned error")
	}
	if len(library.SearchBooks("AUTHOR")) != 1 {
		t.Fatal("case-insensitive search failed")
	}
}

func TestSearchBooks(t *testing.T) {
	library := model.NewLibrary()
	first, err := library.AddBook("The Go Language", "Alan Donovan")
	if err != nil {
		t.Fatal(err)
	}
	second, err := library.AddBook("Learning Go", "Jon Bodner")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		query string
		want  []string
	}{
		{"  LANGUAGE  ", []string{first.ID}},
		{"  dOnOvAn  ", []string{first.ID}},
		{"go", []string{first.ID, second.ID}},
		{"missing", nil},
		{"   ", nil},
	} {
		t.Run(tc.query, func(t *testing.T) {
			found := library.SearchBooks(tc.query)
			if len(found) != len(tc.want) {
				t.Fatalf("got %d results, want %d", len(found), len(tc.want))
			}
			for _, book := range found {
				matched := false
				for _, id := range tc.want {
					matched = matched || book.ID == id
				}
				if !matched {
					t.Errorf("unexpected book %s", book.ID)
				}
			}
		})
	}
}
