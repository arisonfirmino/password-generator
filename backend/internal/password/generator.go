package password

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"strings"

	"password-generator/models"
)

func Generate(opts models.Options) (string, error) {
	uppercase := "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	lowercase := "abcdefghijklmnopqrstuvwxyz"
	digits := "0123456789"
	symbols := "!\"#$%&'()*+,-./:;<=>?@[\\]^_`{|}~"

	if opts.Length < 4 || opts.Length > 128 {
		return "", errors.New("o comprimento da senha deve estar entre 4 e 128 caracteres")
	}

	var sets []string

	if opts.Uppercase {
		sets = append(sets, uppercase)
	}

	if opts.Lowercase {
		sets = append(sets, lowercase)
	}

	if opts.Digits {
		sets = append(sets, digits)
	}

	if opts.Symbols {
		sets = append(sets, symbols)
	}

	if len(sets) == 0 {
		return "", errors.New("selecione pelo menos um tipo de caractere: maiúsculas, minúsculas, números ou símbolos")
	}

	pool := strings.Join(sets, "") // todos os caracteres permitidos juntos

	// devolve um inteiro uniforme em [0, n), sem viés de módulo
	randInt := func(n int) (int, error) {
		v, err := rand.Int(rand.Reader, big.NewInt(int64(n)))

		if err != nil {
			return 0, fmt.Errorf("ler fonte de aleatoriedade: %w", err)
		}

		return int(v.Int64()), nil
	}

	password := make([]byte, 0, opts.Length)

	// garante ao menos um caractere de cada tipo selecionado
	for _, set := range sets {
		i, err := randInt(len(set))

		if err != nil {
			return "", err
		}

		password = append(password, set[i])
	}

	// completa o restante com caracteres sorteados do pool
	for len(password) < opts.Length {
		i, err := randInt(len(pool))

		if err != nil {
			return "", err
		}

		password = append(password, pool[i])
	}

	// embaralha para que os caracteres obrigatórios não fiquem sempre nas primeiras posições
	for i := len(password) - 1; i > 0; i-- {
		j, err := randInt(i + 1)

		if err != nil {
			return "", err
		}

		password[i], password[j] = password[j], password[i]
	}

	return string(password), nil
}
