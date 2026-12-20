package company

import "fmt"

// RunDemo adds sample employees, shows a duplicate-ID error and lists everyone.
func RunDemo() {
	c := NewCompany()

	fmt.Println()
	fmt.Println("=== Company ===")

	samples := []Employee{
		FullTimeEmployee{ID: 1, Name: "Aida", MonthlySalary: 450000},
		PartTimeEmployee{ID: 2, Name: "Timur", HourlyRate: 2500, HoursWorked: 80},
		FullTimeEmployee{ID: 3, Name: "Dana", MonthlySalary: 520000},
	}
	for i, e := range samples {
		if err := c.AddEmployee(uint64(i+1), e); err != nil {
			fmt.Println("Error:", err)
		}
	}

	// Adding an existing ID must fail (C4).
	if err := c.AddEmployee(1, PartTimeEmployee{ID: 1, Name: "Copy", HourlyRate: 1000, HoursWorked: 10}); err != nil {
		fmt.Println("Error:", err)
	}

	c.ListEmployees()
}
