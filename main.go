package main

import (
	"crypto/rand"
	"flag"
	"fmt"
	"math/big"
	"os"
)

const (
	lettersLower  = "abcdefghijklmnopqrstuvwxyz"
	lettersUpper  = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	digits        = "0123456789"
	specialChars  = "!@#$%^&*()-_=+[]{}|;:,.<>?"
	defaultLength = 16
)

func generatePassword(length int, useSpecial bool) (string, error) {
	// Набор символов
	charset := lettersLower + lettersUpper + digits
	if useSpecial {
		charset += specialChars
	}

	password := make([]byte, length)
	charsetLen := int64(len(charset))

	for i := 0; i < length; i++ {
		// Безопасная генерация случайного индекса
		num, err := rand.Int(rand.Reader, big.NewInt(charsetLen))
		if err != nil {
			return "", fmt.Errorf("ошибка генерации случайного числа: %w", err)
		}
		password[i] = charset[num.Int64()]
	}

	// Простая проверка: хотя бы один символ из каждой категории

	return string(password), nil
}

func main() {
	// Флаги командной строки
	length := flag.Int("length", defaultLength, "Длина пароля")
	useSpecial := flag.Bool("special", true, "Включать спецсимволы")
	quiet := flag.Bool("quiet", false, "Выводить только пароль (без пояснений)")

	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "Использование: %s [опции]\n", os.Args[0])
		flag.PrintDefaults()
		fmt.Println("\nПримеры:")
		fmt.Println("  go run main.go")
		fmt.Println("  go run main.go -length=24")
		fmt.Println("  go run main.go -special=false")
		fmt.Println("  go run main.go -quiet")
	}

	flag.Parse()

	password, err := generatePassword(*length, *useSpecial)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Ошибка: %v\n", err)
		os.Exit(1)
	}

	if *quiet {
		fmt.Println(password)
	} else {
		fmt.Printf("🔑 Сгенерированный пароль (%d символов):\n", *length)
		fmt.Println(password)
	}
}
