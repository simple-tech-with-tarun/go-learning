package main

import (
	"fmt"
	"strconv"
)

func erro() {
	number, err := strconv.Atoi("hello")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Number:", number)
}

func validateReplicas(vmname string, replicas int) (int, error) {
	if replicas <= 0 {
		return 0, fmt.Errorf("VM %s has invalid replica count: %d", vmname, replicas)
	}
	return replicas, nil
}

func validateCPU(vmname string, usage float32) (float32, error) {
	if usage < 0 || usage > 100 {
		return 0, fmt.Errorf("VM %s has invalid CPU usage: %.2f", vmname, usage)
	}
	return usage, nil
}
