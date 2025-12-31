Write the implemenation of IAccount interface for Savings and Current account. use proper error handling and logging
		type IAccount interface {
			DepositMoney(int) error
			WithdrawMoney(int) error
			DisplayBalance() int
		}