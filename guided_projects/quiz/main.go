package main

import "fmt"

func doubleValue(n *int) {
	*n = *n * 2
}

func main() {
	number := 10

	doubleValue(&number)

	fmt.Println(number)
}
