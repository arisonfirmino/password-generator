package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"password-generator/internal/password"
	"password-generator/models"
)

func confirm(reader *bufio.Reader, question string) bool {
	for {
		fmt.Printf("%s [s/n]: ", question)

		answer, err := reader.ReadString('\n')
		if err != nil {
			log.Fatal(err)
		}

		switch strings.ToLower(strings.TrimSpace(answer)) {
		case "s":
			return true
		case "n":
			return false
		default:
			fmt.Println("Digite 's' ou 'n'.")
		}
	}
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("\033[H\033[2J")

	fmt.Println("--> GERAR SENHA ALEATÓRIA")

	fmt.Print("\nComprimento da senha (4 a 128): ")

	input, err := reader.ReadString('\n')

	length, err := strconv.Atoi(strings.TrimSpace(input))

	if err != nil {
		fmt.Println("\nErro: Digite um número inteiro para o comprimento.")
		return
	}

	if length < 4 || length > 128 {
		fmt.Println("\nErro: O comprimento precisa estar entre 4 e 128 caracteres.")
		return
	}

	fmt.Println()

	options := models.Password{
		Length:    length,
		Uppercase: confirm(reader, "Incluir letras maiúsculas?"),
		Lowercase: confirm(reader, "Incluir letras minúsculas?"),
		Digits:    confirm(reader, "Incluir números?"),
		Symbols:   confirm(reader, "Incluir símbolos?"),
	}

	result, err := password.Generate(options)

	if err != nil {
		fmt.Println("\nErro:", err)
		return
	}

	fmt.Println("\nSenha:", result)
}
