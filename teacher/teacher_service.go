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

func deleteTeacher() {
	fmt.Println("\n=====Xoa giao vien=====")
	id := utils.GetPositiveInt("Nhap id sinh vien can xoa: ")
	for i, teacher := range teacherList {
		if id == teacher.ID {
			teacherList = append(teacherList[:i], teacherList[i+1:]...)
		}
	}
}

func editTeacher() {
	var id int
	var updatedTeacher Teacher
	fmt.Println("\n=====Chinh sua giao vien=====")

	id = utils.GetPositiveInt("- Nhap ID giao vien can sua: ")
	if utils.CheckDuplicateID(id, teacherList) {
		for index, teacher := range teacherList {
			if teacher.GetId() == id {
				fmt.Println("Nhap thong tin can sua (Nhan enter de giu gia tri hien tai)")
				name := utils.GetOptionalString(fmt.Sprintf("- Nhap ten (%s): ", teacher.Name), teacher.Name)
				subject := utils.GetOptionalString(fmt.Sprintf("- Nhap mon (%s): ", teacher.Subject), teacher.Subject)
				salary := utils.GetOptionalFloat(fmt.Sprintf("- Nhap luong co ban (%.2f): ", teacher.BaseSalary), teacher.BaseSalary)
				bonus := utils.GetOptionalFloat(fmt.Sprintf("- Nhap bonus (%.2f): ", teacher.Bonus), teacher.Bonus)

				updatedTeacher = Teacher{
					ID:         id,
					Name:       name,
					Subject:    subject,
					BaseSalary: salary,
					Bonus:      bonus,
				}

				teacherList[index] = updatedTeacher

			}
		}
	} else {
		fmt.Println("Khong tim thay giao vien!")
	}
}

func searchTeacher() {
	fmt.Println("\n=====Tim kiem giao vien=====")
	if len(teacherList) == 0 {
		fmt.Println("Khong co giao vien trong danh sach")
		return
	}
	id := utils.GetPositiveInt("- Nhap ID: ")
	for _, student := range teacherList {
		if student.GetId() == id {
			fmt.Println(student.GetInfo())
		}
	}
}

func listTeacher() {
	fmt.Println("\n=====Danh sach giao vien=====")
	if len(teacherList) == 0 {
		fmt.Println("Khong co giao vien trong danh sach")
		return
	}
	for _, s := range teacherList {
		fmt.Printf(s.GetInfo())
	}
}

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
