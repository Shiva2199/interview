package Account

import "fmt"

type Savings struct{
     Balance int
}

func NewSavings(initialDeposit int) IAccount {
	return &Savings{
		Balance: initialDeposit,
	}
}

func (s *Savings) DepositMoney(m int) error{
	s.Balance += m
	fmt.Printf("Money Deposited successfully\n")
	return nil

}
func (s *Savings) WithdrawMoney(m int) error{
	 if s.Balance < m{
		return fmt.Errorf("Insufficient Balance in Savings Account")
	 }
	 s.Balance -= m
    return nil
}
func (s *Savings) DisplayBalance() int{
	return s.Balance
}