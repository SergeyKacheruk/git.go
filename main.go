package main

import "fmt"

type Person struct {
	name   string
	age    int
	job    string
	salary float64
}

func main() {
	sergey67 := Person{
		name:   "Gleb",
		age:    26,
		job:    "Охраник",
		salary: 80000,
	}
	sergey68 := Person{
		name:   "Vika",
		age:    20,
		job:    "Инспектор",
		salary: 90560.5,
	}
	fmt.Printf("name: %v\n age: %v\n job: %v\n salary: %v\n", sergey67.name, sergey67.age, sergey67.job, sergey67.salary)
	fmt.Printf("name: %v\n age: %v\n job: %v\n salary: %v\n", sergey68.name, sergey68.age, sergey68.job, sergey68.salary)

}
