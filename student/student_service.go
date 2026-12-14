package student

import (
	"fmt"

	"github.com/namntt/student-teacher-management/utils"
)

func addStudent() {}

func deleteStudent() {}

func editStudent() {}

func searchStudent() {}

func listStudent() {}

func StudentMenu() {
	for {
		fmt.Println("\n==== QUAN LY SINH VIEN ====")
		fmt.Println("1. Them sinh vien")
		fmt.Println("2. Xoa sinh vien")
		fmt.Println("3. Sua sinh vien")
		fmt.Println("4. Danh sach sinh vien")
		fmt.Println("5. Tim kiem sinh vien")
		fmt.Println("6. Quay lai")

		choice := utils.GetPositiveInt("Chon chuc nang: ")

		switch choice {
		case 1:
			addStudent()
		case 2:
			deleteStudent()
		case 3:
			editStudent()
		case 4:
			listStudent()
		case 5:
			searchStudent()
		case 6:
			return
		default:
			fmt.Println("Khong hop le")
		}
	}
}
