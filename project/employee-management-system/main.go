package main

import "fmt"

type Employee struct {
	ID         int
	Name       string
	Department string
	Salary     float64
}

// CREATE - Add a new employee
func addEmployee(employees []Employee, newEmployee Employee) ([]Employee, bool) {
	fmt.Println("----- Add Employee -----")

	// Validate employee information
	if newEmployee.ID <= 0 || newEmployee.Name == "" ||
		newEmployee.Department == "" || newEmployee.Salary < 0 {
		return employees, false
	}

	// Check duplicate employee ID
	for _, employee := range employees {
		if employee.ID == newEmployee.ID {
			return employees, false
		}
	}

	return append(employees, newEmployee), true
}

// READ - Display all employees
func displayEmployee(employees []Employee) {
	fmt.Println("\n----- Display Employee Information -----")

	if len(employees) == 0 {
		fmt.Println("No employee found.")
		return
	}

	for _, employee := range employees {
		fmt.Printf("\nID: %d\n", employee.ID)
		fmt.Printf("Name: %s\n", employee.Name)
		fmt.Printf("Department: %s\n", employee.Department)
		fmt.Printf("Salary: %.2f\n", employee.Salary)
	}
}

// SEARCH - Find employee by ID
func findEmployeeByID(employees []Employee, id int) (Employee, bool) {
	fmt.Println("\n----- Search Employee By ID -----")

	for _, employee := range employees {
		if employee.ID == id {
			return employee, true
		}
	}

	return Employee{}, false
}

// UPDATE - Update employee department and salary
func updateEmployee(employees []Employee, id int, department string, salary float64) ([]Employee, bool) {
	fmt.Println("\n----- Update Employee Information -----")

	for i := range employees {
		if employees[i].ID == id {
			if department == "" || salary < 0 {
				return employees, false
			}

			employees[i].Department = department
			employees[i].Salary = salary

			return employees, true
		}
	}

	return employees, false
}

// DELETE - Remove an employee
func deleteEmployee(employees []Employee, id int) ([]Employee, bool) {
	fmt.Println("\n----- Delete Employee -----")

	for i := range employees {
		if employees[i].ID == id {
			return append(employees[:i], employees[i+1:]...), true
		}
	}

	return employees, false
}

// Find highest-paid employee
func highestPaidEmployee(employees []Employee) {
	fmt.Println("\n----- Highest Paid Employee -----")

	if len(employees) == 0 {
		fmt.Println("No employees available.")
		return
	}

	highestPaid := employees[0]

	for _, employee := range employees {
		if employee.Salary > highestPaid.Salary {
			highestPaid = employee
		}
	}

	fmt.Printf("ID: %d\n", highestPaid.ID)
	fmt.Printf("Name: %s\n", highestPaid.Name)
	fmt.Printf("Department: %s\n", highestPaid.Department)
	fmt.Printf("Salary: %.2f\n", highestPaid.Salary)
}

func main() {
	employees := []Employee{
		{ID: 101, Name: "Ram", Department: "IT", Salary: 50000.00},
		{ID: 102, Name: "Hari", Department: "Finance", Salary: 24999.99},
	}

	// CREATE
	newEmployee := Employee{
		ID:         103,
		Name:       "Shame",
		Department: "Digital Marketing",
		Salary:     30000.00,
	}

	var success bool

	employees, success = addEmployee(employees, newEmployee)

	if success {
		fmt.Println("Employee created successfully.")
	} else {
		fmt.Println("Invalid employee information or duplicate ID.")
	}

	// READ
	displayEmployee(employees)

	// SEARCH
	employee, found := findEmployeeByID(employees, 102)

	if found {
		fmt.Printf("Employee found: %s\n", employee.Name)
	} else {
		fmt.Println("Employee not found.")
	}

	// UPDATE
	employees, success = updateEmployee(employees, 102, "IT", 60000.00)

	if success {
		fmt.Println("Employee updated successfully.")
	} else {
		fmt.Println("Employee not found or invalid information.")
	}

	// DELETE
	employees, success = deleteEmployee(employees, 103)

	if success {
		fmt.Println("Employee deleted successfully.")
	} else {
		fmt.Println("Employee not found.")
	}

	// READ AFTER UPDATE AND DELETE
	displayEmployee(employees)

	// HIGHEST PAID EMPLOYEE
	highestPaidEmployee(employees)
}
