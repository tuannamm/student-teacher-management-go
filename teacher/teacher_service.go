package teacher

import (
	"fmt"

	"github.com/namntt/student-teacher-management/utils"
)

var teacherList []Teacher

func addTeacher() {
	var id int
	fmt.Println("\n=====Them giao vien=====")

	for {
		id = utils.GetPositiveInt("- Nhap ID: ")
		if utils.CheckDuplicateID(id, teacherList) {
			fmt.Println("ID da ton tai!")
			continue
		}
		break
	}
	name := utils.GetNonEmptyString("- Nhap ten: ")
	subject := utils.GetNonEmptyString("- Nhap mon day: ")
	baseSalary := utils.GetPositiveFloat("- Nhap luong co ban: ")
	bonus := utils.GetPositiveFloat("- Nhap thuong: ")

	newTeacher := Teacher{
		ID:         id,
		Name:       name,
		Subject:    subject,
		BaseSalary: baseSalary,
		Bonus:      bonus,
	}

	teacherList = append(teacherList, newTeacher)
}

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
