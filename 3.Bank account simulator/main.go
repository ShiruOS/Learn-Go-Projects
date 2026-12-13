package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type Account struct{
	Name string
	Last string
	pswd string
	balance float64
	trasactions []string
}

var ErrInsufficientFunds = errors.New("Insufficient funds in your account ")

func (acc * Account) Deposit(amount float64){
	acc.balance+=amount
	V:="+"+strconv.FormatFloat(amount,byte(amount),2,64)
	acc.trasactions= append(acc.trasactions,V)
}

func (acc * Account) Withdraw(amount float64)error{
	if amount>acc.balance{
		return ErrInsufficientFunds
	}

	acc.balance-=amount
	V:="-"+strconv.FormatFloat(amount,byte(amount),2,64)
	acc.trasactions= append(acc.trasactions,V)

	return nil
}


func main(){
	for {

	}
}
func InputString() string{
	var entry string
	fmt.Scan(&entry)
	return strings.TrimSpace(entry)
}
func CreateAccount(A* []Account){
	var acc Account
	fmt.Print("Enter your first name: ")
	acc.Name=InputString()
	fmt.Print("Enter your last name: ")
	acc.Last=InputString()
	fmt.Print("Enter your password")
	acc.pswd=InputString()
}
