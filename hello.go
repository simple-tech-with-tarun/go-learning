package main

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	azure "github.com/simple-tech-with-tarun/go-learning/resource"
)

type VirtualMachine struct {
	Name         string
	CPUUsage     float64
	ReplicaCount int
	Running      bool
}

type ResourceInfo struct {
	Name     string
	Location string
}

type VirtualMachine2 struct {
	ResourceInfo
	CPUUsage float64
	Running  bool
}

type JsonResourceInfo struct {
	Name     string `json:"name"`
	Location string `json:"location"`
}
type VirtualMJson struct {
	JsonResourceInfo
	CPUUsage float64 `json:"cpuusage"`
}

func main() {
	next := counter()

	fmt.Println("Next:", next())
	fmt.Println("Next:", next())
	fmt.Println("Next:", next())

	another := counter()

	fmt.Println("Another:", another())
	fmt.Println("Another:", another())
	fmt.Println("Next:", next())
	fmt.Println("Another:", another())
	deployWithTimeout()
	func() {
		fmt.Println("Anonymous function")
	}()

	variablefunc := func() {
		fmt.Println("Variable Anonymous Function")
	}
	variablefunc()
	exefunc(variablefunc)

	fmt.Println(azure.GetResourceType("vm"))
	fmt.Println(azure.GetResourceType("storage"))
	fmt.Println(azure.GetResourceType("aks"))
	fmt.Println(azure.GetResourceType("unknown"))

	// Exported and unexported package variables
	fmt.Println("Default Location:", azure.DefaultLocation)
	fmt.Println("Default Provider:", azure.GetDefaultProvider())

	// Exported struct and unexported field
	vm := azure.NewVirtualMachine("vm-prod-01", "Central India")

	fmt.Println("VM Name:", vm.Name)
	fmt.Println("VM Location:", vm.Location)
	fmt.Println("VM Status:", vm.GetStatus())

	// Unexported struct field is not read outside the package hence gives compilation error: undefined (cannot refer to unexported field status)

	// fmt.Println(vm.status)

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

	ctx := context.Background()
	deployResource(ctx)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	deployResource(ctx)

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

	vm1 := VirtualMachine{
		Name:         "vm-prod-01",
		CPUUsage:     75.5,
		ReplicaCount: 5,
		Running:      true,
	}

	fmt.Println("VM Name", vm1.Name)
	fmt.Println("CPU Usage", vm1.CPUUsage)
	fmt.Println("Replica Count", vm1.ReplicaCount)
	fmt.Println("Running", vm1.Running)

	// Update ReplicaCount
	vm1.ReplicaCount = 100

	fmt.Println("VM Name", vm1.Name)
	fmt.Println("CPU Usage", vm1.CPUUsage)
	fmt.Println("Replica Count", vm1.ReplicaCount)
	fmt.Println("Running", vm1.Running)

	// Update CPUUsage
	vm1.CPUUsage = 95.5

	fmt.Println("VM Name", vm1.Name)
	fmt.Println("CPU Usage", vm1.CPUUsage)
	fmt.Println("Replica Count", vm1.ReplicaCount)
	fmt.Println("Running", vm1.Running)

	vm2 := VirtualMachine{}
	fmt.Println("VM Name", vm2.Name)
	fmt.Println("CPU Usage", vm2.CPUUsage)
	fmt.Println("Replica Count", vm2.ReplicaCount)
	fmt.Println("Running", vm2.Running)

	vm2 = VirtualMachine{
		Name:         "vm-dev-01",
		CPUUsage:     30.5,
		ReplicaCount: 1,
		Running:      true,
	}

	fmt.Println("VM Name", vm2.Name)
	fmt.Println("CPU Usage", vm2.CPUUsage)
	fmt.Println("Replica Count", vm2.ReplicaCount)
	fmt.Println("Running", vm2.Running)

	vm2.CPUUsage = 10

	fmt.Println("VM Name", vm2.Name)
	fmt.Println("CPU Usage", vm2.CPUUsage)
	fmt.Println("Replica Count", vm2.ReplicaCount)
	fmt.Println("Running", vm2.Running)

	// struct with slice

	vms := []VirtualMachine{
		{
			Name:         "vm-prod-01",
			CPUUsage:     75.5,
			ReplicaCount: 2,
			Running:      true,
		},
		{
			Name:         "vm-prod-02",
			CPUUsage:     45.5,
			ReplicaCount: 1,
			Running:      true,
		},
		{
			Name:         "vm-dev-01",
			CPUUsage:     20.5,
			ReplicaCount: 1,
			Running:      false,
		},
	}
	fmt.Println(vms[0].Name)
	fmt.Println(vms[1].CPUUsage)
	fmt.Println("VM-0 Replica Count", vms[0].ReplicaCount)

	vms[0].ReplicaCount = 5
	fmt.Println("VM-0 Replica Count", vms[0].ReplicaCount)

	for index, vm := range vms {
		fmt.Println("VM Index:", index)
		fmt.Println("VM Name", vm.Name)
		fmt.Println("CPU Usage", vm.CPUUsage)
		fmt.Println("Replica Count", vm.ReplicaCount)
		fmt.Println("Running", vm.Running)
	}

	for index := range vms {
		vms[index].ReplicaCount = 5
	}
	for index, vm := range vms {
		fmt.Println("VM Index:", index)
		fmt.Println("VM Name", vm.Name)
		fmt.Println("CPU Usage", vm.CPUUsage)
		fmt.Println("Replica Count", vm.ReplicaCount)
		fmt.Println("Running", vm.Running)
	}

	for index, vm := range vms {
		vm.ReplicaCount = 10
		vms[index].CPUUsage = 100
	}
	for index, vm := range vms {
		fmt.Println("VM Index:", index)
		fmt.Println("VM Name", vm.Name)
		fmt.Println("CPU Usage", vm.CPUUsage)
		fmt.Println("Replica Count", vm.ReplicaCount)
		fmt.Println("Running", vm.Running)
	}
	pointer()
	erro()

	rep, err := validateReplicas("vm-prod-10", 10)
	if err != nil {
		fmt.Println("Validation failed:", err)
		return
	}
	fmt.Println("Validation Successful")
	fmt.Println("Replica Count", rep)

	cpu, err2 := validateCPU("vm-prod-10", 12)
	if err2 != nil {
		fmt.Println("Validation Failed", err2)
		return
	}
	fmt.Println("Validation Successful")
	fmt.Println("CPU Usage:", cpu)

	ctx1, cancel := context.WithCancel(context.Background())
	cancel()
	deployWithContext(ctx1)

	ctx2, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	deployWhileRunning(ctx2)

	vm5 := VirtualMachine2{
		ResourceInfo: ResourceInfo{
			Name:     "vm-prod-15",
			Location: "East US",
		},
		CPUUsage: 85.2,
		Running:  true,
	}

	fmt.Println(vm5.Name)
	fmt.Println(vm5.Location)
	fmt.Println(vm5.CPUUsage)
	fmt.Println(vm5.Running)

	jsonData, errJ := json.MarshalIndent(vm5, "", " ")
	if errJ != nil {
		fmt.Println("JSON Encoding failed:", errJ)
		return
	}
	fmt.Println(jsonData)
	fmt.Println(string(jsonData))

	vm6 := VirtualMJson{
		JsonResourceInfo: JsonResourceInfo{
			Name:     "vm-prod-j",
			Location: "Central J",
		},
		CPUUsage: 90.9,
	}
	fmt.Println(vm6.Name)
	fmt.Println(vm6.Location)
	fmt.Println(vm6.CPUUsage)

	jsonData2, errJ := json.MarshalIndent(vm6, "", "  ")

	if errJ != nil {
		fmt.Println("JSON Encoding failed:", errJ)
		return
	}
	fmt.Println(string(jsonData2))

	jsonInput := `{
	"name": "vm-prod-20",
    "location": "West Europe",
    "cpuusage": 65.5
	}`
	var vm7 VirtualMJson

	err7 := json.Unmarshal([]byte(jsonInput), &vm7)
	if err7 != nil {
		fmt.Println("JSON Decoding failed:", err7)
		return
	}
	fmt.Println(vm7.Name)
	fmt.Println(vm7.Location)
	fmt.Println(vm7.CPUUsage)
}
func exefunc(callback func()) {
	callback()
}

func counter() func() int {
	count := 0

	return func() int {
		count++
		return count
	}
}
