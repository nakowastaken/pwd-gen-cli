package main

import (
	"bufio"
	// using crypto/rand instead of math/rand
	"crypto/rand"
	"fmt"
	"math/big"
	"os"
	"strconv"
	"strings"
)

var (
	Charset                = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	DefaultLength          = 16
	DefaultPasswordsAmount = 1
	MinLength              = 4

	Reader = bufio.NewReader(os.Stdin)
)

func main() {
	// loop
	for {

		var text string

		// get passwords amount
		text = fmt.Sprintf("How many passwords do you want to generate? (default: %d, input '0' to exit) > ", DefaultPasswordsAmount)
		passwordsAmount, err := getValidIntInputWithDefault(text, DefaultPasswordsAmount)
		if err != nil {
			fmt.Println(err)
			return
		}
		if passwordsAmount == 0 {
			fmt.Println("Exiting...")
			os.Exit(0)
		}
		if passwordsAmount < 1 {
			fmt.Println(`Error: Amount input must be a positive Integer`)
			return
		}

		// get password length
		text = fmt.Sprintf("How long should the password(s) be? (min: %d, default: %d) > ", MinLength, DefaultLength)
		passwordLength, err := getValidIntInputWithDefault(text, DefaultLength)
		if err != nil {
			fmt.Println(err)
			return
		}
		if passwordLength < MinLength {
			fmt.Println(`Error: Length input must be greater than ` + strconv.Itoa((MinLength - 1)))
			return
		}

		// generate password(s)
		for range passwordsAmount {
			password := generateRandomPassword(passwordLength, Charset)
			fmt.Printf("%s\n", password)
		}
	}
}

// get clean string input from console
func getInput(promptText string) (string, error) {
	fmt.Print(promptText)
	dirtyInput, err := Reader.ReadString('\n')
	if err != nil {
		return "", err
	}

	// Did not work on Windows
	// return strings.ReplaceAll(dirtyInput, "\n", ""), nil

	return strings.TrimSpace(dirtyInput), nil
}

func getValidIntInputWithDefault(promptText string, defaultInt int) (int, error) {
	input, err := getInput(promptText)
	// on error, return error
	if err != nil {
		return defaultInt, err
	}
	// on empty input, return defaultInt
	if input == "" {
		return defaultInt, nil
	}
	// convert to int or return error
	int, err := strconv.Atoi(input)
	if err != nil {
		return defaultInt, err
	}
	return int, nil
}

// TODO - refactor
func generateRandomPassword(length int, charset string) string {
	var (
		// more perfomant than string concatenation
		passwdBuilder strings.Builder
		charsetLength = big.NewInt(int64(len(charset)))
	)

	for range length {
		randBigInt, error := rand.Int(rand.Reader, charsetLength)
		if error != nil {
			fmt.Println(error)
			return ""
		}
		randChar := charset[randBigInt.Int64()]
		passwdBuilder.WriteByte(randChar)
	}

	return passwdBuilder.String()
}
