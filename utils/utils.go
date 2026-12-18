package utils

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"

	"github.com/google/uuid"
)

func GenerateID() (uuid.UUID, error) {
	return uuid.NewRandom()
}

type HasId interface {
	GetId() int
}

var inputReader = bufio.NewReader(os.Stdin)

func ReadInput(prompt string) string {
	fmt.Print(prompt)
	input, _ := inputReader.ReadString('\n')
	return strings.TrimSpace(input)
}

func GetPositiveFloat(prompt string) float64 {
	for {
		input := ReadInput(prompt)
		value, err := strconv.ParseFloat(input, 64)
		if err == nil && value > 0 {
			return value
		}

		fmt.Println("Gia tri khong hop le! Hay nhap so thuc duong")
	}
}

func GetPositiveInt(prompt string) int {
	for {
		input := ReadInput(prompt)
		value, err := strconv.Atoi(input)
		if err == nil && value > 0 {
			return value
		}

		fmt.Println("Gia tri khong hop le! Hay nhap so nguyen duong")
	}
}

func GetNonEmptyString(prompt string) string {
	for {
		input := ReadInput(prompt)
		if input != "" {
			return input
		}
		fmt.Println("Gia tri khong hop le!")
	}
}

func GetOptionalString(prompt string, oldValue string) string {
	input := ReadInput(prompt)
	if input == "" {
		return oldValue
	}
	return input
}

func GetOptionalFloat(prompt string, oldValue float64) float64 {
	input := ReadInput(prompt)
	value, err := strconv.ParseFloat(input, 64)
	if err == nil && value > 0 {
		return value
	}
	if input == "" {
		return oldValue
	}
	return value
}

func CheckDuplicateID[T HasId](id int, list []T) bool {
	for _, item := range list {
		if id == item.GetId() {
			return true
		}
	}
	return false
}

func ClearScreen() {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("cmd", "/c", "cls")
	default:
		cmd = exec.Command("clear")
	}

	cmd.Stdout = os.Stdout
	if err := cmd.Run(); err != nil {
		fmt.Println(("Error cleaning"))
	}
}
