package company

import (
	"fmt"
	"sort"
)

// Employee is implemented by every kind of employee (C1).
type Employee interface {
	GetDetails() string
}

// FullTimeEmployee is paid a fixed monthly salary (C2).
type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

// GetDetails describes a full-time employee.
func (f FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Full-time | ID: %d | Name: %s | Monthly salary: %.2f", f.ID, f.Name, f.MonthlySalary)
}

// PartTimeEmployee is paid per hour worked (C2).
type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

// GetDetails describes a part-time employee, including the pay for the hours worked.
func (p PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Part-time | ID: %d | Name: %s | Rate: %.2f/h | Hours: %.1f | Pay: %.2f",
		p.ID, p.Name, p.HourlyRate, p.HoursWorked, p.HourlyRate*p.HoursWorked)
}

// Company stores employees of any kind in one map keyed by ID (C3).
type Company struct {
	employees map[uint64]Employee
}

// NewCompany creates a company with an initialized map (C3).
func NewCompany() *Company {
	return &Company{employees: make(map[uint64]Employee)}
}

// AddEmployee adds an employee; the ID must be unique (C4).
func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}
	c.employees[id] = e
	return nil
}

// ListEmployees prints the details of every employee, sorted by ID (C5).
// Each value is an Employee interface, so e.GetDetails() calls the method
// of whatever concrete type is stored in it.
func (c *Company) ListEmployees() {
	if len(c.employees) == 0 {
		fmt.Println("No employees.")
		return
	}

	ids := make([]uint64, 0, len(c.employees))
	for id := range c.employees {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })

	for _, id := range ids {
		e := c.employees[id]
		fmt.Println(e.GetDetails())
	}
}
