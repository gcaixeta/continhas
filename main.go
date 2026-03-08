package main

import (
	"fmt"
	"math/rand"
	"time"
)

// Gera um número com exatamente "digits" dígitos
func randomNumberWithDigits(digits int) int {
	min := 1
	for i := 1; i < digits; i++ {
		min *= 10
	}
	max := min*10 - 1
	return rand.Intn(max-min+1) + min
}

// Gera uma multiplicação com número específico de dígitos
func generateMultiplication(d1, d2 int) (int, int) {
	n1 := randomNumberWithDigits(d1)
	n2 := randomNumberWithDigits(d2)
	return n1, n2
}

// Gera uma divisão sem resto
// Dividendo até 3 dígitos
// Divisor até 2 dígitos
func generateDivision() (int, int) {
	divisor := rand.Intn(13-6+1) + 6
	quotient := randomNumberWithDigits(2) // 1 ou 2 dígitos
	dividend := divisor * quotient

	// garante que o dividendo tenha no máximo 3 dígitos
	for dividend > 999 {
		divisor = randomNumberWithDigits(2)
		quotient = randomNumberWithDigits(1)
		dividend = divisor * quotient
	}

	return dividend, divisor
}

func main() {
	rand.Seed(time.Now().UnixNano())

	fmt.Println("=== Multiplicações ===")
	for i := 0; i < 5; i++ {
		a, b := generateMultiplication(4, 2)
		fmt.Printf("%d x %d = ______\n", a, b)
	}

	fmt.Println("\n=== Divisões (sem resto) ===")
	for i := 0; i < 5; i++ {
		dividend, divisor := generateDivision()
		fmt.Printf("%d ÷ %d = ______\n", dividend, divisor)
	}
}
