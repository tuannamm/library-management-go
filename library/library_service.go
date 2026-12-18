package library

import (
	"fmt"

	"namntt/library-management-go/model"
	"namntt/library-management-go/utils"
)

func AddBook(library *model.Library) error {
	title := utils.GetNonEmptyString("Ten sach: ")
	author := utils.GetNonEmptyString("Tac gia: ")
	book, err := library.AddBook(title, author)
	if err != nil {
		return err
	}
	fmt.Printf("Da them sach. Ma sach: %s\n", book.ID)
	return nil
}

func ListBooks(library *model.Library) error {
	if len(library.Books) == 0 {
		fmt.Println("Chua co sach.")
	}
	for _, b := range library.Books {
		status := "San sang"
		if b.Borrowed {
			status = "Da muon"
		}
		fmt.Printf("%s | %s | %s | %s\n", b.ID, b.Title, b.Author, status)
	}
	return nil
}

func AddBorrower(library *model.Library) error {
	name := utils.GetNonEmptyString("Ten nguoi muon: ")
	borrower, err := library.AddBorrower(name)
	if err != nil {
		return err
	}
	fmt.Printf("Da them nguoi muon. Ma nguoi muon: %s\n", borrower.ID)
	return nil
}

func ListBorrowers(library *model.Library) error {
	if len(library.Borrowers) == 0 {
		fmt.Println("Chua co nguoi muon.")
	}
	for _, b := range library.Borrowers {
		fmt.Printf("%s | %s\n", b.ID, b.Name)
	}
	return nil
}

func BorrowBook(library *model.Library) error {
	bookID := utils.GetNonEmptyString("Ma sach: ")
	borrowerID := utils.GetNonEmptyString("Ma nguoi muon: ")
	if err := library.BorrowBook(bookID, borrowerID); err != nil {
		return err
	}
	fmt.Println("Da muon sach.")
	return nil
}

func ListBorrowHistory(library *model.Library) error {
	if len(library.Loans) == 0 {
		fmt.Println("Chua co lich su muon.")
	}
	for _, l := range library.Loans {
		status := "Dang muon"
		returnedAt := "Chua tra"
		if l.Returned {
			status = "Da tra"
			returnedAt = l.ReturnedAt.Format("02/01/2006 15:04:05")
		}
		fmt.Printf("Luot muon %s | Sach %s | Nguoi muon %s | %s | Ngay muon: %s | Ngay tra: %s\n", l.ID, l.BookID, l.BorrowerID, status, l.BorrowedAt.Format("02/01/2006 15:04:05"), returnedAt)
	}
	return nil
}

func ReturnBook(library *model.Library) error {
	id := utils.GetNonEmptyString("Ma sach: ")
	if err := library.ReturnBook(id); err != nil {
		return err
	}
	fmt.Println("Da tra sach.")
	return nil
}

func SearchBooks(library *model.Library) error {
	query := utils.GetNonEmptyString("Ten sach hoac tac gia: ")
	books := library.SearchBooks(query)
	if len(books) == 0 {
		fmt.Println("Khong tim thay sach.")
	}
	for _, b := range books {
		status := "San sang"
		if b.Borrowed {
			status = "Da muon"
		}
		fmt.Printf("%s | %s | %s | %s\n", b.ID, b.Title, b.Author, status)
	}
	return nil
}
