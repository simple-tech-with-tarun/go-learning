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

	for i := 1; i <= 10; i++ {
		if i == 5 {
			continue
		}

		if i == 9 {
			break
		}
		fmt.Println(i)
	}

	resources := []string{"VM", "Key Vault", "Storage"}

	for index, resource := range resources {
		fmt.Println(index, resource)
	}
	for _, resource := range resources {
		fmt.Println(resource)
	}
	resources = append(resources, "App Service")

	fmt.Println(resources)

	fmt.Println("Length", len(resources))
	fmt.Println("Capacity", cap(resources))

	resources = append(resources, "AKS", "Monitor")
	fmt.Println(resources)
	fmt.Println("Length", len(resources))
	fmt.Println("Capacity", cap(resources))

	resources_array := [3]string{"VM", "Key Vault", "Storage"}
	fmt.Println(resources_array)

	original := [5]string{"VM", "Storage", "Postgre", "", ""}

	slice1 := original[:3]
	slice2 := slice1[:]

	slice2 = append(slice2, "Monitor")
	slice2[0] = "Key Vault"

	fmt.Println(original)
	fmt.Println(slice1)
	fmt.Println(slice2)
	demonstrateMap()
}
