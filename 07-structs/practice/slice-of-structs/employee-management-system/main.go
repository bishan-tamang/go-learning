package main

import "fmt"

type Employee struct {
	ID         int
	Name       string
	Age        int
	Department string
	Salary     float64
}

// Display all employees.
func displayEmployees(employees []Employee) {
	fmt.Println("\n---- Display all employees ----")

	if len(employees) == 0 {
		fmt.Println("No employees found.")
		return
	}

	for _, employee := range employees {
		fmt.Println("ID: ", employee.ID)
		fmt.Println("Name: ", employee.Name)
		fmt.Println("Age: ", employee.Age)
		fmt.Println("Department: ", employee.Department)
		fmt.Println("Salary: ", employee.Salary, "\n")
	}
}

// Add a new employee.
func addEmployee(employees []Employee, newEmployee Employee) []Employee {
	fmt.Println("\n---- Add a new employee ----")

	employees = append(employees, newEmployee)
	return employees
}

// Search for an employee using ID.
func findEmployee(employees []Employee, id int) {
	fmt.Println("\n---- Search for an employee using ID ----")

	for _, employee := range employees {
		if employee.ID == id {
			fmt.Println("\nEmpoyee Found!")
			fmt.Println("Name: ", employee.Name)
			fmt.Println("Age: ", employee.Age)
			fmt.Println("Department: ", employee.Department)
			fmt.Println("Salary: ", employee.Salary)
			return
		}
	}

	fmt.Println("Employee not found.")
}

// Update an employee's age.
func updateEmployeeAge(employee []Employee, id int, newAge int) {
	fmt.Println("\n---- Update an employee's age ----")

	for i := range employee {

		if employee[i].ID == id {
			employee[i].Age = newAge
			fmt.Println("Employee updated successfully.")
			return
		}
	}

	fmt.Println("Employee not found.")
}

// Remove an employee using ID.
func removeEmployee(employees []Employee, id int) []Employee {

	for i := range employees {
		if employees[i].ID == id {
			employees = append(employees[:i], employees[i+1:]...)
			return employees
		}
	}

	return employees
}

func main() {
	employees := []Employee{
		{
			ID:         101,
			Name:       "Ram",
			Age:        22,
			Department: "IT",
			Salary:     10000.99,
		},
		{
			ID:         102,
			Name:       "Hari",
			Age:        24,
			Department: "Digital Marketing",
			Salary:     1000.29,
		},
		{
			ID:         103,
			Name:       "Sham",
			Age:        18,
			Department: "Seles",
			Salary:     1922.00,
		},
	}

	// Display employee
	displayEmployees(employees)

	// Add employee
	newEmployee := Employee{
		ID:         104,
		Name:       "Bishan",
		Age:        22,
		Department: "IT",
		Salary:     10000.99,
	}

	employees = addEmployee(employees, newEmployee)
	fmt.Println("Employee added successfully.")

	// Search employee
	findEmployee(employees, 102)

	// Update employee age
	updateEmployeeAge(employees, 101, 25)

	// Remove an employee using ID
	employees = removeEmployee(employees, 103)

	// Display final employee list
	displayEmployees(employees)
}
