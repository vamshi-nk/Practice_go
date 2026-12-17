package main

import "fmt"

type PaymentMethod interface {
	Pay(amount float64) string
}

type UPI struct{}
type Card struct{}

func (u UPI) Pay(amount float64) string {
	return fmt.Sprintf("Paid %.2f using UPI", amount)
}

func (c Card) Pay(amount float64) string {
	return fmt.Sprintf("Paid %.2f using Card", amount)
}

func checkout(p PaymentMethod, amount float64) {
	fmt.Println(p.Pay(amount))
}
