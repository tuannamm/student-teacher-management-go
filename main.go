package main

import (
	"fmt"

	"github.com/namntt/student-teacher-management/utils"
)

func main() {
	for {
		utils.ClearScreen()
		fmt.Println("CHUONG TRINH QUAN LY")
		fmt.Println("1. Quan ly sinh vien")
		fmt.Println("2. Quan ly giang vien")
		fmt.Println("3. Thoat")

		choice := utils.GetPositiveInt("Chon chuc nang: ")

		switch choice {
		case 1:
			fmt.Println("1. Quan ly sinh vien")
		case 2:
			fmt.Println("1. Quan ly giang vien")
		case 3:
			return
		default:
			fmt.Println("Khong hop le")
		}

		utils.ReadInput(("\n Nhan enter de tiep tuc"))
	}

}
