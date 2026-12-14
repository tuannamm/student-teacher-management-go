package teacher

import (
	"fmt"

	"github.com/namntt/student-teacher-management/utils"
)

func addTeacher() {}

func deleteTeacher() {}

func editTeacher() {}

func searchTeacher() {}

func listTeacher() {}

func TeacherMenu() {
	for {
		fmt.Println("\n==== QUAN LY GIAO VIEN ====")
		fmt.Println("1. Them giao vien")
		fmt.Println("2. Xoa giao vien")
		fmt.Println("3. Sua giao vien")
		fmt.Println("4. Danh sach giao vien")
		fmt.Println("5. Tim kiem giao vien")
		fmt.Println("6. Quay lai")

		choice := utils.GetPositiveInt("Chon chuc nang: ")

		switch choice {
		case 1:
			addTeacher()
		case 2:
			deleteTeacher()
		case 3:
			editTeacher()
		case 4:
			listTeacher()
		case 5:
			searchTeacher()
		case 6:
			return
		default:
			fmt.Println("Khong hop le")
		}
	}
}
