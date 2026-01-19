package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"
)


type Command func(args []string)

var commandsMap map[string]Command
var envPath string

func cEcho(args []string){
	fmt.Println(strings.Join(args, " "))
}

func cExit(args []string){
	os.Exit(0)
}

func cType(args []string){
	arg0 := args[0]

	if _, ok := commandsMap[arg0]; ok{
		fmt.Println(arg0 + " is a shell builtin")
	}else{
		path, err := exec.LookPath(arg0)

		if err != nil {
			fmt.Println(arg0 + ": not found")
		} else {
			fmt.Println(arg0 + " is " + path)
		}
	}
}

func cPwd(args []string){
	dir, err := os.Getwd()

	if err != nil{
		fmt.Println("Error retrieving working directory")
	}

	fmt.Println(dir)
}

func cCd(args []string){
	dir := args[0]

	if len(args) == 0{
		fmt.Println("Received 0 arguments (expected 1)")
	}

	if dir == "~"{
		home, err := os.UserHomeDir()
		if err != nil{
			fmt.Println("Could not retrieve User's home directory")
			return
		}
		chDirErr := os.Chdir(home)
		if chDirErr != nil{
			fmt.Println("Could not acces User's home directory")
		}
		return
	}

	err := os.Chdir(dir)

	if err != nil{
		fmt.Println("cd: " + dir + ": No such file or directory")
	}
}

func init(){
	envPath = os.Getenv("PATH")
	commandsMap = make(map[string]Command)
	commandsMap["echo"] = cEcho
	commandsMap["exit"] = cExit
	commandsMap["type"] = cType
	commandsMap["pwd"] = cPwd
	commandsMap["cd"] = cCd
}

func parseCommand(input string) []string{
	var tokens []string;
	var builder strings.Builder;

	var inSingleQuote bool = false
	var inDoubleQuotes bool = false

	for _, char := range input{
		if char == '"'{
			inDoubleQuotes = !inDoubleQuotes
			continue
		}
		if char == '\'' && !inDoubleQuotes{
			inSingleQuote = !inSingleQuote
			continue
		}

		if char == ' ' || char == '\t'{ //this is how we end a token
			if inSingleQuote || inDoubleQuotes{
				builder.WriteRune(char) 
			}else{
				if builder.Len() > 0{
					tokens = append(tokens, builder.String())
				}
				builder.Reset()
			}
		}else{
			builder.WriteRune(char)
		}
	}
	if builder.Len() > 0 {
		tokens = append(tokens, builder.String())
	}

	return tokens
}

func main() {
	for true{
		fmt.Print("$ ")
		entireCommand, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error reading input:", err)
			os.Exit(1)
		}
		entireCommand = strings.TrimSpace(entireCommand)

		var entireCommandAsArray []string = parseCommand(entireCommand)
		var actualCommand string = entireCommandAsArray[0]

		var args []string
		
		if len(entireCommandAsArray[1:]) >= 1{
			args = entireCommandAsArray[1:]
		}

		if value, ok:= commandsMap[actualCommand]; ok{
			value(args)
		}else{
				binaryPath := actualCommand
				
				cmd := exec.Command(binaryPath, args...)
				cmd.Stdin = os.Stdin
				cmd.Stdout = os.Stdout
				cmd.Stderr = os.Stderr

				if err := cmd.Run(); err != nil{
					fmt.Println(actualCommand + ": command not found")
				}
		}
	}
}
