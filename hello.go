package main

import "fmt"

func main() {
	// arithmetic operators
	a := 10
	b := 3

	fmt.Println("Addition", a+b)
	fmt.Println("Subtraction", a-b)
	fmt.Println("Multiplication", a*b)
	fmt.Println("Division", a/b)
	fmt.Println("Remainder", a%b)

	// Assignment operators
	replicaCount := 100
	replicaCount -= 5
	fmt.Println("Replica Count", replicaCount)

	// Comparison operator
	fmt.Println("Is Replica count 100", replicaCount == 100)
	fmt.Println("Is Replica count less than 100", replicaCount < 100)

	// Logical operators
	deploymentReady := true
	healthCheckPassed := false

	fmt.Println("Deployment approved", deploymentReady && healthCheckPassed)
	fmt.Println("Deployment can proceed", deploymentReady || healthCheckPassed)
	fmt.Println("Deployment not ready", !deploymentReady)

	// Control flow
	cpuUsage := 85

	if cpuUsage >= 90 {
		fmt.Println("Critical CPU usage")
	} else if cpuUsage >= 75 {
		fmt.Println("High CPU usage")
	} else {
		fmt.Println("Normal CPU usage")
	}

}
