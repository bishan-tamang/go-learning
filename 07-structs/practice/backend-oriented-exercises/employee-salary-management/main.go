package main

import "fmt"

// Employee struct
type Employee struct {
	ID         int
	Name       string
	Department string
	Salary     float64
}

// Display employee information
func displayEmployeeInformation(employees []Employee) {
	fmt.Println("--- Employee Information ---")

	for _, employee := range employees {
		fmt.Printf("\nID: %d\n", employee.ID)
		fmt.Printf("Name: %s\n", employee.Name)
		fmt.Printf("Department: %s\n", employee.Department)
		fmt.Printf("Salary: %.2f\n", employee.Salary)
	}
}

// Increase employee salary
func increaseSalary(employee *Employee, amount float64) {
	employee.Salary += amount
}

// Calculate total salary
func calculateTotalSalary(employees []Employee) float64 {
	var totalSalary float64

	for _, employee := range employees {
		totalSalary += employee.Salary
	}

	return totalSalary
}

func main() {
	// Create three employees
	employees := []Employee{
		{
			ID:         1,
			Name:       "Bishan",
			Department: "IT",
			Salary:     1000,
		},
		{
			ID:         2,
			Name:       "Kailash",
			Department: "Business",
			Salary:     1000,
		},
		{
			ID:         3,
			Name:       "Sophia",
			Department: "Finance",
			Salary:     7000,
		},
	}

	// Display original employee information
	displayEmployeeInformation(employees)

	// Increase Bishan's salary by 500
	increaseSalary(&employees[0], 500)

	// Calculate total salary
	totalSalary := calculateTotalSalary(employees)

	// Display updated employee information
	fmt.Println("\n--- Updated Employee Information ---")
	displayEmployeeInformation(employees)

	fmt.Printf("\nTotal Salary: %.2f\n", totalSalary)
}
