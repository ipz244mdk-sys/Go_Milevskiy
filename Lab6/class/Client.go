package class

import "errors"

type Client struct {
	name          string
	surname       string
	accountNumber int
	cDeposit      float64
	cCredit       float64
}

func NewClient(name, surname string, accountNumber int, cDeposit, cCredit float64) (*Client, error) {
	client := new(Client)
	errorString := ""
	client.name = name
	client.surname = surname
	if AmountValidator(accountNumber) {
		client.accountNumber = accountNumber
	} else {
		errorString += "invalid money amount; "
	}
	if MoneyValidator(cDeposit) {
		client.cDeposit = cDeposit
	} else {
		errorString += "invalid deposit amount; "
	}
	if MoneyValidator(cCredit) {
		client.cCredit = cCredit
	} else {
		errorString += "invalid credit amount; "
	}

	if errorString == "" {
		return client, nil
	} else {
		return new(Client), errors.New(errorString)
	}
}

func (client *Client) SetName(name string) {
	client.name = name
}
func (client *Client) Name() string {
	return client.name
}

func (client *Client) SetSurname(surname string) {
	client.surname = surname
}
func (client *Client) Surname() string {
	return client.surname
}

func (client *Client) SetAccountNumber(accNumber int) error {
	if AmountValidator(accNumber) {
		client.accountNumber = accNumber
		return nil
	} else {
		return errors.New("invalid account number; ")
	}
}
func (client *Client) AccountNumber() int {
	return client.accountNumber
}

func (client *Client) SetCDeposit(cDeposit float64) error {
	if MoneyValidator(cDeposit) {
		client.cDeposit = cDeposit
		return nil
	} else {
		return errors.New("invalid deposit money amount; ")
	}
}
func (client *Client) CDeposit() float64 {
	return client.cDeposit
}

func (client *Client) SetCCredit(cCredit float64) error {
	if MoneyValidator(cCredit) {
		client.cCredit = cCredit
		return nil
	} else {
		return errors.New("invalid credit money amount; ")
	}
}
func (client *Client) CCredit() float64 {
	return client.cCredit
}

func (client *Client) DepositMoneyChange(bank *Bank, money float64) {
	if money < 0 {
		if bank.BankMoney() < -money {
			return
		}
		client.cDeposit += money
		if client.cDeposit < 0 {
			money -= client.cDeposit
			client.cDeposit = 0
			bank.SetDeposit(bank.Deposit() - 1)
		}
		bank.SetBankMoney(bank.BankMoney() + money)
	} else {
		client.cDeposit += money
		bank.SetBankMoney(bank.BankMoney() + money)
	}
}

func (client *Client) CreditMoneyChange(bank *Bank, money float64) {
	if money > 0 {
		if bank.BankMoney() < money {
			return
		}
		client.cCredit += money
		bank.SetBankMoney(bank.BankMoney() - money)
	} else {
		client.cCredit += money
		if client.cCredit < 0 {
			money -= client.cCredit
			client.cCredit = 0
			bank.SetCredit(bank.Credit() - 1)
		}
		bank.SetBankMoney(bank.BankMoney() - money)
	}
}
