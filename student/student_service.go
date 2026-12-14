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

func deleteStudent() {
	fmt.Println("\n=====Xoa sinh vien=====")
	id := utils.GetPositiveInt("Nhap id sinh vien can xoa: ")
	for i, student := range studentList {
		if id == student.ID {
			studentList = append(studentList[:i], studentList[i+1:]...)
		}
	}

}

func editStudent() {
	var id int
	var updatedStudent Student
	fmt.Println("\n=====Chinh sua sinh vien=====")

	id = utils.GetPositiveInt("- Nhap ID hoc sinh can sua: ")
	if utils.CheckDuplicateID(id, studentList) {
		for index, student := range studentList {
			if student.GetId() == id {
				fmt.Println("Nhap thong tin can sua (Nhan enter de giu gia tri hien tai)")
				name := utils.GetOptionalString(fmt.Sprintf("- Nhap ten (%s): ", student.Name), student.Name)
				class := utils.GetOptionalString(fmt.Sprintf("- Nhap lop (%s): ", student.Class), student.Class)

				newScores := make([]float64, len(student.Scores))
				for index, score := range newScores {
					newScores[index] = utils.GetOptionalFloat(fmt.Sprintf("- Nhap diem %d (%.2f): ", index+1, student.Scores[index]), score)
				}

				updatedStudent = Student{
					ID:     id,
					Name:   name,
					Class:  class,
					Scores: newScores,
				}

				studentList[index] = updatedStudent

			}
		}
	}

}

func searchStudent() {
	fmt.Println("\n=====Tim kiem sinh vien=====")
	id := utils.GetPositiveInt("- Nhap ID: ")
	for _, student := range studentList {
		if student.GetId() == id {
			fmt.Println(student.GetInfo())
		}
	}

}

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
