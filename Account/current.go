package Account

import "fmt"

type Current struct{
    Balance int
}

func NewCurrent(initialDeposit int) IAccount {
	return &Current{
		Balance: initialDeposit,
	}
}

func (c *Current) DepositMoney(m int) error{
	c.Balance += m
	fmt.Printf("Money Deposited successfully\n")
	return nil

}
func (c *Current) WithdrawMoney(m int) error{
    if c.Balance < m{
		return fmt.Errorf("Insufficient Balance in current Account")
	 }
	 c.Balance -= m
    return nil
}
func (c *Current) DisplayBalance() int{
	return c.Balance
}
