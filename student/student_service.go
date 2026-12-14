package student

import (
	"fmt"

	"github.com/namntt/student-teacher-management/utils"
)

var studentList []Student

func addStudent() {
	var scores []float64
	var id int

	fmt.Println("\n=====Them sinh vien=====")
	for {
		id = utils.GetPositiveInt("- Nhap ID: ")
		if utils.CheckDuplicateID(id, studentList) {
			fmt.Println("ID da ton tai!")
			continue
		}
		break
	}

	name := utils.GetNonEmptyString("- Nhap ten: ")
	class := utils.GetNonEmptyString("- Nhap lop: ")
	totalPoint := utils.GetPositiveInt("- Nhap so luong diem: ")

	for i := 1; i <= totalPoint; i++ {
		score := utils.GetPositiveFloat(fmt.Sprintf("- Nhap diem %d: ", i))
		scores = append(scores, score)
	}

	newStudent := Student{
		ID:     id,
		Name:   name,
		Class:  class,
		Scores: scores,
	}

	studentList = append(studentList, newStudent)
}

func deleteStudent() {}

func editStudent() {}

func searchStudent() {}

func listStudent() {
	fmt.Println("\n=====Danh sach sinh vien=====")
	if len(studentList) == 0 {
		fmt.Println("Khong co sinh vien trong danh sach")
		return
	}
	for _, s := range studentList {
		fmt.Printf(s.GetInfo())
	}
}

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
