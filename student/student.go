package student

import "fmt"

type Student struct {
	ID     int
	Name   string
	Class  string
	Scores []float64
}

func (s Student) GetInfo() string {
	return fmt.Sprintf("ID: %d | Name: %s | Class: %s | Diem TB: %.2f\n", s.ID, s.Name, s.Class, s.CalculateAverageScore())
}

func (s Student) CalculateAverageScore() float64 {
	total := 0.0
	for _, score := range s.Scores {
		total += score
	}

	return total / float64(len(s.Scores))
}

func (s Student) GetId() int {
	return s.ID
}

func (s Student) UpdateInfo(info *Student) {

}
