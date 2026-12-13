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

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Print("\033[H\033[2J")

	ask := func(prompt string) string {
		fmt.Print(prompt)

		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				log.Fatalf("Erro: ler entrada: %v", err)
			}

			log.Fatal("Erro: a entrada foi encerrada antes de concluir as perguntas")
		}

		return strings.TrimSpace(scanner.Text())
	}

	fmt.Println("--> GERAR SENHA ALEATÓRIA")
	fmt.Println()

	length, err := strconv.Atoi(ask("Comprimento da senha: "))

	if err != nil {
		log.Fatal("Erro: digite um número inteiro para o comprimento da senha")
	}

	fmt.Println()

	opts := models.Options{Length: length}

	questions := []struct {
		text   string
		target *bool
	}{
		{"Incluir letras maiúsculas?", &opts.Uppercase},
		{"Incluir letras minúsculas?", &opts.Lowercase},
		{"Incluir dígitos?", &opts.Digits},
		{"Incluir símbolos?", &opts.Symbols},
	}

	for _, question := range questions {
		for {
			answer := strings.ToLower(ask(question.text + " [s/n]: "))

			if answer == "s" || answer == "n" {
				*question.target = answer == "s"
				break
			}

			fmt.Println("Digite 's' ou 'n'.")
		}
	}

	fmt.Println()

	password, err := password.Generate(opts)

	if err != nil {
		log.Fatalf("Erro: %v", err)
	}

	if _, err := fmt.Fprintln(os.Stdout, "Senha:", password); err != nil {
		log.Fatalf("Erro: escrever senha: %v", err)
	}
}
