package main

import "fmt"

func main() {
	n := 75

	isGenerattor := make([]bool, n)
	for i := 1; i <= n; i++ {
		g := generate(i)
		if g <= n {
			isGenerattor[g] = true
		}
	}
	fmt.Println(isGenerattor[1])
}

func generate(n int) int {
	sum := 0
	for n > 0 {
		sum += n % 10
		n /= 10
	}

	return sum
}

// func checkIfGenerated(n int) bool {

// }
