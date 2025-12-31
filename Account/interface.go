package Account

type IAccount interface {
			DepositMoney(int) error
			WithdrawMoney(int) error
			DisplayBalance() int
		}