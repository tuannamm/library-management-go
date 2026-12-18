package main

import (
	"fmt"
	"namntt/library-management-go/library"
	"namntt/library-management-go/model"
	"namntt/library-management-go/utils"
)

func main() {
	libraryData := model.NewLibrary()
	for {
		utils.ClearScreen()

		fmt.Println("1. Them sach")
		fmt.Println("2. Xem danh sach sach")
		fmt.Println("3. Them nguoi muon")
		fmt.Println("4. Xem danh sach nguoi muon")
		fmt.Println("5. Muon sach")
		fmt.Println("6. Xem lich su muon")
		fmt.Println("7. Tra sach")
		fmt.Println("8. Tim kiem sach")
		fmt.Println("9. Thoat")
		choice := utils.GetPositiveInt("👉 Chon chuc nang: ")

		var err error
		switch choice {
		case 1:
			fmt.Println("-=-=-=-=- Them Sach -=-=-=-=-")
			err = library.AddBook(libraryData)
		case 2:
			fmt.Println("-=-=-=-=- Xem Danh Sach Sach -=-=-=-=-")
			err = library.ListBooks(libraryData)
		case 3:
			fmt.Println("-=-=-=-=- Them Nguoi Muon Sach -=-=-=-=-")
			err = library.AddBorrower(libraryData)
		case 4:
			fmt.Println("-=-=-=-=- Xem Danh Sach Nguoi Muon -=-=-=-=-")
			err = library.ListBorrowers(libraryData)
		case 5:
			fmt.Println("-=-=-=-=- Muon Sach -=-=-=-=-")
			err = library.BorrowBook(libraryData)
		case 6:
			fmt.Println("-=-=-=-=- Xem Lich Su Muon Sach -=-=-=-=-")
			err = library.ListBorrowHistory(libraryData)
		case 7:
			fmt.Println("-=-=-=-=- Tra Sach -=-=-=-=-")
			err = library.ReturnBook(libraryData)
		case 8:
			fmt.Println("-=-=-=-=- Tim Kiem Sach -=-=-=-=-")
			err = library.SearchBooks(libraryData)
		case 9:
			fmt.Println("Tam biet!")
			return
		default:
			fmt.Println("❌ Lua chon khong hop le!")
		}
		if err != nil {
			fmt.Println("Loi:", err)
		}
		utils.ReadInput("\nNhan Enter de tiep tuc")
	}
}
