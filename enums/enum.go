package main

import (
	"fmt"
)

// Golang have no traditional enums like c++ or java
// golang uses constants to represent enums

// orderStatus is a custom type based on string.
// It represents the possible states of an order.
type orderStatus string

// These constants are the allowed order statuses.
// Because the first constant declares the type, the following constants
// also have the type orderStatus.
const (
	// The name is spelled "Recieved" here to match your original code.
	// Usually, it is spelled "Received".
	Recieved  orderStatus = "Recieved"
	Confirmed orderStatus = "Confirmed"
	Prepared  orderStatus = "Prepared"
	Delivered orderStatus = "Delivered"
)

// changeOrderStatus takes an orderStatus value and prints it.
// Using orderStatus instead of a plain string helps make the function's
// expected values clear.
func changeOrderStatus(status orderStatus) {
	fmt.Println("Changing order status to", status)
}

func main() {
	// Pass the Prepared constant to the function.
	changeOrderStatus(Prepared)

	// Pass the Delivered constant to the function.
	changeOrderStatus(Delivered)
}
