package main

import "fmt"

func main() {
	balls := 80

	switch {

	case balls >= 90:
		fmt.Println("Оценка 5")

	case balls >= 80:
		fmt.Println("Оценка 4")

	case balls >= 70:
		fmt.Println("Оценка 3")

	case balls >= 60:
		fmt.Println("Оценка 2")

	default:
		fmt.Println("Оценка 1")

	}

}
