package main

import "fmt"

type Address struct {
	Street  string
	City    string
	Country string
}

type User struct {
	ID      int
	Name    string
	Email   string
	Address Address
}

// Dispaly all information
func displayAllInformation(users User) {
	fmt.Println("----- Display all information -----")

	fmt.Printf("ID: %d\n", users.ID)
	fmt.Printf("Name: %s\n", users.Name)
	fmt.Printf("Email: %s\n", users.Email)

	fmt.Println("\n----- Address information -----")
	fmt.Printf("Street: %s\n", users.Address.Street)
	fmt.Printf("City: %s\n", users.Address.City)
	fmt.Printf("Country: %s\n", users.Address.Country)
}

// Update User Address
func updateUserAddress(users *Address) {
	fmt.Println("\n----- Update User Address -----")

	users.Street = "New Road"
	users.City = "Kathmandu"
}

type PersonalInfo struct {
	Name  string
	Age   int
	Email string
}

type JobInfo struct {
	Department string
	Position   string
	Salary     float64
}

type Employee struct {
	ID       int
	Personal PersonalInfo
	Address  Address
	Job      JobInfo
}

// Employee Information
func displayEmployeeInformation(employees []Employee) {
	fmt.Println("----- Employee Information -----")

	for _, employee := range employees {
		fmt.Printf("ID: %d\n", employee.ID)

		fmt.Println("\n----- Personal Info -----")
		fmt.Printf("Name: %s\n", employee.Personal.Name)
		fmt.Printf("Age: %d\n", employee.Personal.Age)
		fmt.Printf("Email: %s\n", employee.Personal.Email)

		fmt.Println("\n----- Address Info -----")
		fmt.Printf("Street: %s\n", employee.Address.Street)
		fmt.Printf("City: %s\n", employee.Address.City)
		fmt.Printf("Country: %s\n", employee.Address.Country)

		fmt.Println("\n-----Job Info -----")
		fmt.Printf("Department: %s\n", employee.Job.Department)
		fmt.Printf("Position: %s\n", employee.Job.Position)
		fmt.Printf("Salary: %.2f\n", employee.Job.Salary)
	}
}

// Display Address
func displayAddress(address Address) {
	fmt.Println("\n----- Address Infromation -----")
	fmt.Printf("Street: %s\n", address.Street)
	fmt.Printf("City: %s\n", address.City)
	fmt.Printf("Country: %s\n", address.Country)
}

// Display Employee
func dispalyEmployee(employee Employee) {
	fmt.Println("\n----- Employee Information-----")

	fmt.Printf("ID: %d\n", employee.ID)

	fmt.Println("\n----- Personal Information -----")
	fmt.Printf("Name: %s\n", employee.Personal.Name)
	fmt.Printf("Age: %d\n", employee.Personal.Age)
	fmt.Printf("Email: %s\n", employee.Personal.Email)

	// Reuse displayAddress function
	displayAddress(employee.Address)

	fmt.Println("\n----- Job Information -----")
	fmt.Printf("Department: %s\n", employee.Job.Department)
	fmt.Printf("Position: %s\n", employee.Job.Position)
	fmt.Printf("Salary: %.2f\n", employee.Job.Salary)
}

func main() {
	users := User{
		ID:    1,
		Name:  "Ram",
		Email: "ram@example.com",
		Address: Address{
			Street:  "Main Road",
			City:    "Lalitpur",
			Country: "Nepal",
		},
	}

	displayAllInformation(users)
	updateUserAddress(&users.Address)

	fmt.Println("\nAfter updating user address:")
	displayAllInformation(users)

	employees := []Employee{
		{
			ID: 1,
			Personal: PersonalInfo{
				Name:  "Ram",
				Age:   25,
				Email: "ram@example.com",
			},
			Address: Address{
				Street:  "Main Road",
				City:    "Lalitpur",
				Country: "Nepal",
			},
			Job: JobInfo{
				Department: "IT",
				Position:   "CIO",
				Salary:     99999.99,
			},
		},
		{
			ID: 2,
			Personal: PersonalInfo{
				Name:  "Hari",
				Age:   26,
				Email: "hari@example.com",
			},
			Address: Address{
				Street:  "New Road",
				City:    "Kathmandu",
				Country: "Nepal",
			},
			Job: JobInfo{
				Department: "Finance",
				Position:   "Senior Finance",
				Salary:     50000.00,
			},
		},
	}

	displayEmployeeInformation(employees)

	for _, employee := range employees {
		dispalyEmployee(employee)
	}
}
