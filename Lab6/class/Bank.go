package class

import "errors"

type Bank struct {
	name          string
	bankMoney     float64
	deposit       int
	credit        int
	clientsAmount int
	clients       []*Client
}

func NewBank(name string, bankMoney float64, deposit, credit int, clients []*Client) (*Bank, error) {
	bank := new(Bank)
	errorString := ""
	bank.name = name
	if MoneyValidator(bankMoney) {
		bank.bankMoney = bankMoney
	} else {
		errorString += "invalid money amount; "
	}
	if AmountValidator(deposit) {
		bank.deposit = deposit
	} else {
		errorString += "invalid deposit amount; "
	}
	if AmountValidator(credit) {
		bank.credit = credit
	} else {
		errorString += "invalid credit amount; "
	}
	bank.clients = clients

	if errorString == "" {
		return bank, nil
	} else {
		return new(Bank), errors.New(errorString)
	}
}

func (bank *Bank) SetName(name string) {
	bank.name = name
}
func (bank *Bank) Name() string {
	return bank.name
}

func (bank *Bank) SetBankMoney(money float64) error {
	if MoneyValidator(money) {
		bank.bankMoney = money
		return nil
	} else {
		return errors.New("invalid money amount; ")
	}
}
func (bank *Bank) BankMoney() float64 {
	return bank.bankMoney
}

func (bank *Bank) SetDeposit(deposit int) error {
	if AmountValidator(deposit) {
		bank.deposit = deposit
		return nil
	} else {
		return errors.New("invalid deposit amount; ")
	}
}
func (bank *Bank) Deposit() int {
	return bank.deposit
}

func (bank *Bank) SetCredit(credit int) error {
	if AmountValidator(credit) {
		bank.credit = credit
		return nil
	} else {
		return errors.New("invalid credit amount; ")
	}
}
func (bank *Bank) Credit() int {
	return bank.credit
}

func (bank *Bank) SetClientsAmount(clientsAmount int) error {
	if AmountValidator(clientsAmount) {
		bank.clientsAmount = clientsAmount
		return nil
	} else {
		return errors.New("invalid clients amount; ")
	}
}
func (bank *Bank) ClientsAmount() int {
	return bank.clientsAmount
}

func (bank *Bank) SetClients(clients []*Client) {
	bank.clients = clients
}
func (bank *Bank) Clients() []*Client {
	return bank.clients
}
