package app

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/val-async/golang-cli-app/internal/repository"
)

var reader = bufio.NewReader(os.Stdin)

func App(todoRepo *repository.TodoRepository) {

	// todoRepo := initDB()

	fmt.Println(">>> hello, welcome to golang todo manager <<<")
	showcommands()
	for {

		num := getCommand()

		switch num {
		case 1:
			fmt.Println("++ add new todo: ")
			todo := readInput()
			err := todoRepo.Add(todo)
			if err != nil {
				fmt.Println(err)
			}
			divider()
		case 2:
			todoRepo.GetAll()
			divider()
		case 4:
			fmt.Print("input id: ")
			num = getCommand()
			todoRepo.ToggleCompletion(num)
			divider()
		case 9:
			fmt.Print("input id: ")
			num = getCommand()
			todoRepo.Remove(num)
			divider()
		case 5:
			showcommands()
		case 0:
			fmt.Println("++> exiting program...")
			return
		default:
			fmt.Println("xx+> pls input a valid number")
			continue
		}
	}
}

func showcommands() {
	// return "commands \n 1 to add new task \n 2 to view all, \n 3 to delele  \n 0 to exit`"
	fmt.Println("commands \n 1 to add new task \n 2 to view all,\n 4 mark finished \n 9 to delete \n 5 to show commands again \n 0 to exit`")
}

func divider() {
	fmt.Println("------------------ 5 to view commands ------")
	fmt.Println("++>> awaiting command .. 1:add, 2:view, 4:mark finished, 0: EXIT")
}

func getCommand() int {
	cleanedInput := readInput()
	num, err := strconv.Atoi(cleanedInput)
	if err != nil {
		fmt.Println("Uknown type, input a valid number", err)
		return 0
	}
	return num
}

func readInput() string {
	input, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		fmt.Println("error reading input")
	}
	if err == io.EOF {
		os.Exit(0)
	}
	cleanedInput := strings.TrimSpace(input)
	return cleanedInput
}
