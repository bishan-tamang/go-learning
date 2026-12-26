package main

import "fmt"

// 1. First, understand the difference
// Value receiver
// func (u User) updateName() {
// 	u.Name = "Hari"
// }

// pointer receiver
// func (u *User) updateName() {
// 	u.Name = "Hari"
// }

// The difference is:
// Value receiver											Pointer receiver
// (u User)													(u *User)
// Receives a copy of the struct							Receives a pointer to the original struct
// Changes to struct field don't affect the original		Can modify the original struct
// Useful for reading date									// Useful for modifying data

// Let's understand why.

// 2. Value receiver: How does it work?
// A value receiver receives a copy of the struct.

// Example:
type User struct {
	Name string
	Age  int
}

func (u User) updateName() {
	u.Name = "Hari"
	fmt.Printf("Inside method: %s\n", u.Name)
}

// Output:
// Inside method: Hari
// Outside method: Bishan

// Why?
// When you call:
// user1.updateName()

// Go passes a copy of user1 to the method.

// Step-by-step execution
// Original struct: user1
// Name: Bishan
// Age: 22

// Copied struct: u
// Name: Bishan
// Age: 22

// Modify u.Name
// Name: Hari
// Age: 22

//					Original user1.remains unchanged: Bishan

// Remember:
// Value receiver: Changes the copy, not the original struct.

// When should you use a value receiver?
// Use it when:
// . You only need to read struct fileds.
// . You want to calculate somethings.
// . You don't need to modify the original struct.

// Example:
func (u User) displayUser() {
	fmt.Println(u.Name)
}

func (u User) isAdult() bool {
	return u.Age >= 18
}

// These methods don't need to change the original struct.

// 3. Pointer receiver: How does it work?
// A pointer receiver receives a pointer to the original struct.

// Example:
func (u *User) updateAge() {
	u.Age = 21
	fmt.Printf("Inside method: %d\n", u.Age)
}

// Output:
// Inside method: 21
// Outside method: 21

// Why?
// Look at the receiver
// func (u *User) updateAge()

// The *User means u is a pointer to a User.
// When you call:
// user1.updateAge()

// Go automatically takes the address of user1 because it is addressable.

// You can also write:
// (&User1).updateAge

// Both calls work.

// Step-by-step execution

// Original struct: user1
// Name: Bishan
// Age: 22

// Pointer receiver: u
// u points to user1.

// Modify u.Age
// Name: Bishan
// Age: 21

// 					Original user1 is now updated: 21

// Remember:
// Pointer receiver = Can modify the original struct.

// When should you use a pointer receiver?
// Use it when:
// . You need to modify the original struct.
// . The struct is large and copying it would be undersirable.
// . You want consistent receiver behavior across methods of the type.

// Example:
// func (u *User) updateAge(age int) {
//     u.Age = age
// }

// func (u *User) updateName(name string) {
//     u.Name = name
// }

// 4. Important: Go automatically handles pointer method calls
// This is something that confused many beginners.
// Consider:
// func (u *User) updateName() {
//     u.Name = "Hari"
// }

// You might think you must always create a pointer:
// user1 := &User{
//     Name: "Bishan",
// }

// But that's not necessary.
// You can create a normal struct variable:
// user1 := User{
//     Name: "Bishan",
// }

// And call:
// user1.updateName()

// Go automatically takes the address of an addressable variable.
// The same applies in reverse for value receivers: if you have a pointer to a struct, you can generally call a value-receiver method through it.

// For example:
// func (u User) displayName() {
//     fmt.Println(u.Name)
// }

// user1 := &User{Name: "Bishan"}

// user1.displayName()

// This works too.

// Important limitation: This automatic behavior applies to method calls on addressable values.
// It doesn't mean Go can automatically take the address of every expression, such as a non-addressable temporary value.

// 5. Important: Pointer receivers and slice/maps inside structs
// You already learned that slices and maps behave differently from basic field when copied.

// Let's understand how that affects receivers.
// Consider:
type Employee struct {
	Name   string
	Skills []string
	Salary map[int]float64
}

// Example A: Value receiver modifying a map
func (e Employee) updateSalary() {
	e.Salary[2027] = 50000
}

// Will this update the original employee's map?
// Yes
// The struct is copied, but the copied map value still refers to the same underlying map.

// Exmaple B: Value receiver appending to a slice
func (e Employee) addSkill() {
	e.Skills = append(e.Skills, "Docker")
}

// Will this reliably update the original employees slice?
// No
// The slice header is copied. append() might allocate a new backing array, and the updated slice header only belongs to the copy.

// Even if there is spare capacity, relying on this behavior to update the original slice lenth is incorrect.

// Example C: Pointer receiver modifying a slice
func (e *Employee) addSkills() {
	e.Skills = append(e.Skills, "Docker")
}

// This updates the original employee's slice header and makes the new length visible to the original struct.

// Remember: Use pointer receivers when a method is intended to update the struct's fields, including its slice or map fields.

// 6. Can a pointer receives be used only for updating?
// No, This is important concept.

// A pointer receiver can also read data.
// func (u *User) displayUser() {
//     fmt.Println(u.Name)
// }

// This is perfectly valid.

// Similarly, a value receiver can modify its local copy.
//	func (u User) changeLocalCopy() {
//	    u.Name = "Hari"
//	}

// But the original remains unchanged.
// The important distinction is not what operations are allowed inside the method. It is whether modifications affect the original struct.

// 7. How to choose the correct receiver
// Here is a practical decesion guide.

// Choosing a receiver
// Do you need to modify the original struct?
// Yes, use a pointer receiver: (u *User)
// No, use a value receiver: (u User)

// Other considerations
// . Large structs: prefer pointer receivers to avoid copying the whole struct.
// . Small, immutable-like structs: value receivers can be appropriate.
// . Consistency: generally use one receiver style for a type, especially when some methods need pointers.

// 8. Common mistakes
// Mistake 																	Correct understanding
// Thinking *User creates a new struct										It is a pointer to a User
// Thinking value receivers cannot change anything							They can change their local copy
// Thinking pointer receivers must always be called with &					Go can take the address automatically for addressable variables
// Thinking copied maps are independent										Both copies refer to the same map
// Thinking a value receiver's append() always updates the original slice	It does not update the original slice header
// Using pointer receivers for every method without consideration			Choose deliberately and keep receiver styles consistent
func main() {
	user1 := User{
		Name: "Bishan",
		Age:  22,
	}

	user1.updateName()
	fmt.Printf("Outsdie method: %s\n", user1.Name)

	user1.displayUser()
	user1.isAdult()

	user1.updateAge()
	fmt.Println("Outside method:", user1.Age)

	employee1 := Employee{
		Name:   "Bishan",
		Skills: []string{"Go", "SQL"},
		Salary: map[int]float64{
			2026: 25000,
			2027: 45000,
		},
	}

	employee1.updateSalary()
	employee1.addSkill()
	employee1.addSkills()
}
