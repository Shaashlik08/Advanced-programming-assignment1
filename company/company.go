package company

import "fmt"

type Employee interface {
	GetDetails() string
}

type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (e FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Full-time #%d %s, monthly salary: %.2f", e.ID, e.Name, e.MonthlySalary)
}

func (e PartTimeEmployee) GetDetails() string {
	pay := e.HourlyRate * e.HoursWorked
	return fmt.Sprintf("Part-time #%d %s, %.1f h x %.2f = %.2f", e.ID, e.Name, e.HoursWorked, e.HourlyRate, pay)
}

type Company struct {
	Employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{Employees: make(map[uint64]Employee)}
}

func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.Employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}
	c.Employees[id] = e
	return nil
}

func (c *Company) ListEmployees() {
	for _, e := range c.Employees {
		fmt.Println(e.GetDetails())
	}
}

func RunMenu() {
	c := NewCompany()

	fmt.Println("\n=== Company ===")
	c.AddEmployee(1, FullTimeEmployee{ID: 1, Name: "Alice", MonthlySalary: 3000})
	c.AddEmployee(2, PartTimeEmployee{ID: 2, Name: "Bob", HourlyRate: 12.5, HoursWorked: 80})

	err := c.AddEmployee(1, FullTimeEmployee{ID: 1, Name: "Carol", MonthlySalary: 2500})
	if err != nil {
		fmt.Println("Error:", err)
	}

	c.ListEmployees()
}
