package main

import (
	"fmt"

	"github.com/namntt/student-teacher-management/student"
	"github.com/namntt/student-teacher-management/teacher"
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
			student.StudentMenu()
		case 2:
			teacher.TeacherMenu()
		case 3:
			return
		default:
			fmt.Println("Khong hop le")
		}

		utils.ReadInput(("\n Nhan enter de tiep tuc"))
	}

}
