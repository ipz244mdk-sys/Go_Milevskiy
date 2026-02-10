package main

import "fmt"
import class "Lab6/class"
import mfunc "Lab6/mainfunctions"

func main() {
	banks := make([]*class.Bank, 10)
	banksAmount := 0
	idClient := 1
	action := -1
	check := false
	for !check {
		fmt.Println("\nChoose your action: ")
		fmt.Println("0 - exit")
		fmt.Println("1 - create bank")
		fmt.Println("2 - add client for deposit")
		fmt.Println("3 - add client for credit")
		fmt.Println("4 - client info by surname")
		fmt.Println("5 - client info by id")
		if action != -1 {
			fmt.Println(banks[0])
		}
		fmt.Scanf("%d\n", &action)
		switch action {
		case 1:
			{
				banks[banksAmount] = mfunc.AddBank()
				banksAmount++
				fmt.Scanf("\n")
			}
		case 2:
			{
				err := mfunc.AddDepositClient(banks, banksAmount, idClient)
				if err == nil {
					idClient++
					fmt.Println("Client added")
				} else {
					fmt.Println(err)
				}
				fmt.Scanf("\n")
			}
		case 3:
			{
				err := mfunc.AddCreditClient(banks, banksAmount, idClient)
				if err == nil {
					idClient++
					fmt.Println("Client added")
				} else {
					fmt.Println(err)
				}
				fmt.Scanf("\n")
			}
		case 4:
			{
				client, err := mfunc.FindClientBySurname(banks, banksAmount)
				if err == nil {
					mfunc.PrintClientInfo(client)
				} else {
					fmt.Println(err)
				}
				fmt.Scanf("\n")
			}
		case 5:
			{
				client, err := mfunc.FindClientById(banks, banksAmount)
				if err == nil {
					mfunc.PrintClientInfo(client)
				} else {
					fmt.Println(err)
				}
				fmt.Scanf("\n")
			}
		case 0:
			{
				check = true
				fmt.Println("Ending work...")
			}
		default:
			{
				fmt.Println("invalid action")
			}
		}
	}
}
