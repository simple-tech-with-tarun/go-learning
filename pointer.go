package main

import "fmt"

func pointer() {
	replicaCount := 5
	replicaPointer := &replicaCount

	fmt.Println(replicaCount)
	fmt.Println(replicaPointer)
	fmt.Println(*replicaPointer)

	*replicaPointer = 10

	fmt.Println(replicaCount)
	fmt.Println(replicaPointer)
	fmt.Println(*replicaPointer)

	vm := VirtualMachine{
		Name:         "vm-prod-01",
		CPUUsage:     75.5,
		ReplicaCount: 2,
		Running:      true,
	}
	fmt.Println(vm)
	vmPointer := &vm
	vmPointer.ReplicaCount = 200

	fmt.Println(vm)
	structpointer()

}

func structpointer() {
	vm := VirtualMachine{
		Name:         "vm-prod-02",
		CPUUsage:     85,
		ReplicaCount: 6,
		Running:      true,
	}
	fmt.Println(vm)
	vmPointer := &vm
	vmPointer.Running = false

	fmt.Println(vm)

	vm1 := VirtualMachine{
		Name:         "vm-prod-03",
		ReplicaCount: 2,
	}
	fmt.Println(vm1.Name)
	fmt.Println(vm1.ReplicaCount)

	updateVM(vm1)
	fmt.Println(vm1.Name)
	fmt.Println(vm1.ReplicaCount)

	updateVMByPointer(&vm1)
	fmt.Println(vm1.Name)
	fmt.Println(vm1.ReplicaCount)

	vm.printDetails()

	fmt.Println("Before:", vm.CPUUsage)
	vm.updateCPU()
	fmt.Println("After:", vm.CPUUsage)

	displayResources(vm)

	storage := storageAccount{
		Name:     "stprodstorage01",
		Location: "Central India",
	}

	displayResources(storage)
	defer1()
	defer2()
}

func updateVM(vm1 VirtualMachine) {
	vm1.ReplicaCount = 500
}
func updateVMByPointer(vm1 *VirtualMachine) {
	vm1.ReplicaCount = 500
}

func (vm VirtualMachine) printDetails() {
	fmt.Println("VM Name:", vm.Name)
	fmt.Println("CPU Usage:", vm.CPUUsage)
	fmt.Println("Replica Count:", vm.ReplicaCount)
	fmt.Println("Running:", vm.Running)
}
func (vm *VirtualMachine) updateCPU() {
	vm.CPUUsage = 10
	vm.printDetails()
}

type Resource interface {
	printDetails()
}

func displayResources(resource Resource) {
	resource.printDetails()
}

type storageAccount struct {
	Name     string
	Location string
}

func (s storageAccount) printDetails() {
	fmt.Println("Storage Account:", s.Name)
	fmt.Println("Location:", s.Location)
}
