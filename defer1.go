package main

import "fmt"

func defer1() {
	fmt.Println("Starting")
	defer fmt.Println("Cleaning-up")
	fmt.Println("Doing some work")

	count := 10
	defer fmt.Println("Count:", count)

	count = 20
	fmt.Println("Current count:", count)
}

func defer2() {

	count2 := 100

	defer func() {
		fmt.Println("Count:", count2)
	}()

	count2 = 20

	fmt.Println("Current count:", count2)
}
