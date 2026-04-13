package main

import "fmt"

func naikTurun(n int) {
	if n == 0 {
		return
	}

	fmt.Print(n, " ")

	naikTurun(n - 1)

	if n != 1 {
		fmt.Print(n, " ")
	}
}

func main() {
	var n int
	fmt.Print("masukkan nilai n: ")
	fmt.Scan(&n)

	naikTurun(n)
}
