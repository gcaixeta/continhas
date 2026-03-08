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
func generateDivision(usedDivisors map[int]bool) (int, int) {
	divisor := 10

	for divisor == 10 || usedDivisors[divisor] {
		divisor = rand.Intn(13-6+1) + 6
	}

	usedDivisors[divisor] = true

	quotient := randomNumberWithDigits(2)
	dividend := divisor * quotient

	// garante que o dividendo tenha no máximo 3 dígitos
	for dividend > 999 {
		quotient = randomNumberWithDigits(1)
		dividend = divisor * quotient
	}

	return dividend, divisor
}

func main() {
	rand.Seed(time.Now().UnixNano())

	nMulti := 5
	nDivisoes := 5

	usedDivisors := make(map[int]bool)

	fmt.Println("=== Multiplicações ===")
	for range nMulti {
		a, b := generateMultiplication(4, 2)
		fmt.Printf("%d x %d = ______\n", a, b)
	}

	fmt.Println("\n=== Divisões (sem resto) ===")
	for range nDivisoes {
		dividend, divisor := generateDivision(usedDivisors)
		fmt.Printf("%d ÷ %d = ______\n", dividend, divisor)
	}
}

