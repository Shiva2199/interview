package main

import (
	"fmt"
	acc "interview/Account"
)

func main(){
	 var myAccount acc.IAccount = acc.NewSavings(100)
	 err := myAccount.WithdrawMoney(50)
	 if err != nil {
		fmt.Println(err)
	 }
	 err = myAccount.DepositMoney(150)
	 if err != nil {
		fmt.Println(err)
	 }
    fmt.Printf("Savings Balance: %d\n", myAccount.DisplayBalance())

   var myCurrentAccount acc.IAccount = acc.NewCurrent(0)
   err = myCurrentAccount.WithdrawMoney(50)
   if err != nil {
	fmt.Println(err)
   }
   err = myCurrentAccount.DepositMoney(150)
   if err != nil {
	fmt.Println(err)
   }
   fmt.Printf("Current Balance: %d\n", myCurrentAccount.DisplayBalance())
}