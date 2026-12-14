package teacher

import "fmt"

type Teacher struct {
	ID         int
	Name       string
	Subject    string
	BaseSalary float64
	Bonus      float64
}

func (s Teacher) GetInfo() string {
	return fmt.Sprintf("ID: %d | Name: %s | Subject: %s | Base salary: %.2f | Bonus: %.2f | Total: %.2f", s.ID, s.Name, s.Subject, s.BaseSalary, s.Bonus, s.CalculateSalary())
}

func (s Teacher) CalculateSalary() float64 {
	return s.BaseSalary + s.Bonus
}

func (s Teacher) GetId() int {
	return s.ID
}
