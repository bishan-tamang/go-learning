package main

import (
	"encoding/json"
	"fmt"
)

// Exercise 4: JSON input
// Create a Student struct with JSON tags. Receive JSON data using json.Unmarshal() and print the student's information.
type Student struct {
	ID    int     `json:"id"`
	Name  string  `json:"name"`
	Marks float64 `json:"marks"`
}

// Exercise 5: Multiple tags
// Create an Order struct with:
// - OrderID int
// - CustomerName string
// - TotalPrice float64

// Add both json and db tags to every field.
type Order struct {
	OrderID      int     `json:"orderid" db:"order_id"`
	CustomerName string  `json:"customername" db:"customer_name"`
	TotalPrice   float64 `json:"totalprice" db:"total_price"`
}

func main() {
	jsonDatas := []byte(`{"id":1, "name":"bishan", "marks":85}`)

	var student Student

	err := json.Unmarshal(jsonDatas, &student)
	if err != nil {
		fmt.Println("Error: ", err)
		return
	}

	fmt.Printf("ID: %d\n", student.ID)
	fmt.Printf("Name: %s\n", student.Name)
	fmt.Printf("Marks: %.2f\n", student.Marks)

	order := Order{
		OrderID:      101,
		CustomerName: "Bishan",
		TotalPrice:   49.99,
	}

	jsonData, err := json.Marshal(order)
	if err != nil {
		fmt.Println("Error: ", err)
		return
	}

	fmt.Println("\njson.Marshal:", string(jsonData))

	var receivedOrder Order

	if err := json.Unmarshal(jsonData, &receivedOrder); err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("\n----- json.Unmarshal -----")
	fmt.Printf("OrderID: %d\n", receivedOrder.OrderID)
	fmt.Printf("CustomerName: %s\n", receivedOrder.CustomerName)
	fmt.Printf("Total Price: %.2f\n", receivedOrder.TotalPrice)
}
