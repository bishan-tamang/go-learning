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
	for _, employee := range employees {
		if employee.ID == id {
			return employee, true
		}
	}

	return Employee{}, false
}

// UPDATE - Update employee department and salary
func updateEmployee(employees []Employee, id int, department string, salary float64) ([]Employee, bool) {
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
	for i := range employees {
		if employees[i].ID == id {
			return append(employees[:i], employees[i+1:]...), true
		}
	}

	return employees, false
}

// Find highest-paid employee
func highestPaidEmployee(employees []Employee) (Employee, bool) {
	if len(employees) == 0 {
		return Employee{}, false
	}

	highestPaid := employees[0]

	for _, employee := range employees {
		if employee.Salary > highestPaid.Salary {
			highestPaid = employee
		}
	}

	return highestPaid, true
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
		fmt.Println("\n----- Employee Found -----")
		fmt.Printf("ID: %d\n", employee.ID)
		fmt.Printf("Name: %s\n", employee.Name)
		fmt.Printf("Department: %s\n", employee.Department)
		fmt.Printf("Salary: %.2f\n", employee.Salary)
	} else {
		fmt.Println("Employee not found.")
	}

	// UPDATE
	employees, success = updateEmployee(employees, 102, "IT", 60000.00)

	if success {
		fmt.Println("\nEmployee updated successfully.")
	} else {
		fmt.Println("\nEmployee not found or invalid information.")
	}

	// DELETE
	employees, success = deleteEmployee(employees, 103)

	if success {
		fmt.Println("\nEmployee deleted successfully.")
	} else {
		fmt.Println("\nEmployee not found.")
	}

	// READ AFTER UPDATE AND DELETE
	displayEmployee(employees)

	// HIGHEST PAID EMPLOYEE
	employee, found = highestPaidEmployee(employees)

	if found {
		fmt.Println("\n----- Highest Paid Employee -----")
		fmt.Printf("ID: %d\n", employee.ID)
		fmt.Printf("Name: %s\n", employee.Name)
		fmt.Printf("Department: %s\n", employee.Department)
		fmt.Printf("Salary: %.2f\n", employee.Salary)
	} else {
		fmt.Println("No employees available.")
	}
}
