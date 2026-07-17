package shortcode

import (
	"crypto/rand"
	"math/big"

	"github.com/Dolce-Vitah/OzonTech_URL_Shortener/internal/domain"
)

const (
	// Length задает точную длину короткого кода.
	Length = 10

	// Alphabet содержит все символы, разрешенные в коротком коде.
	Alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_"
)

// Generator генерирует случайные короткие коды из разрешенного алфавита.
type Generator struct{}

// NewGenerator создает генератор случайных коротких кодов.
func NewGenerator() Generator {
	return Generator{}
}

// Generate возвращает код длиной ровно Length символов из Alphabet.
func (Generator) Generate() (string, error) {
	code := make([]byte, Length)
	max := big.NewInt(int64(len(Alphabet)))

	for i := range code {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		code[i] = Alphabet[n.Int64()]
	}

	return string(code), nil
}

// Validate проверяет, что code имеет нужную длину и состоит только из разрешенных символов.
func Validate(code string) error {
	if len(code) != Length {
		return domain.ErrInvalidCode
	}

	for _, ch := range code {
		if !isAllowed(ch) {
			return domain.ErrInvalidCode
		}
	}

	return nil
}

func isAllowed(ch rune) bool {
	return (ch >= 'a' && ch <= 'z') ||
		(ch >= 'A' && ch <= 'Z') ||
		(ch >= '0' && ch <= '9') ||
		ch == '_'
}
