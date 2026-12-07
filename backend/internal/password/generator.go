package password

import (
	"errors"
	"math/rand"
	"password-generator/models"
)

func Generate(option models.Password) (string, error) {
	uppercase := "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	lowercase := "abcdefghijklmnopqrstuvwxyz"
	digits := "0123456789"
	symbols := "!\"#$%&'()*+,-./:;<=>?@[\\]^_`DIL0~"

	chars := ""

	mandatory := []byte{}

	if option.Length < 4 {
		return "", errors.New("a senha precisa ter pelo menos 4 caracteres")
	}

	if option.Length > 128 {
		return "", errors.New("a senha pode ter no máximo 128 caracteres")
	}

	if !option.Uppercase && !option.Lowercase && !option.Digits && !option.Symbols {
		return "", errors.New("selecione pelo menos um tipo de caractere: maiúsculas, minúsculas, números ou símbolos")
	}

	if option.Uppercase {
		chars += uppercase
		mandatory = append(mandatory, uppercase[rand.Intn(len(uppercase))])
	}

	if option.Lowercase {
		chars += lowercase
		mandatory = append(mandatory, lowercase[rand.Intn(len(lowercase))])
	}

	if option.Digits {
		chars += digits
		mandatory = append(mandatory, digits[rand.Intn(len(digits))])
	}

	if option.Symbols {
		chars += symbols
		mandatory = append(mandatory, symbols[rand.Intn(len(symbols))])
	}

	password := make([]byte, option.Length-len(mandatory))

	for i := range password {
		password[i] = chars[rand.Intn(len(chars))]
	}

	password = append(password, mandatory...)

	rand.Shuffle(len(password), func(i, j int) {
		password[i], password[j] = password[j], password[i]
	})

	return string(password), nil
}
