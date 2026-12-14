package resource

// Exported variable
var DefaultLocation = "Central India"

// Unexported variable
var defaultProvider = "Microsoft Azure"

// Exported function accessing an unexported variable
func GetDefaultProvider() string {
	return defaultProvider
}

// Exported struct with exported and unexported fields
type VirtualMachine struct {
	Name     string
	Location string
	status   string
}

func GetResourceType(resourceName string) string {
	switch resourceName {
	case "vm":
		return "Azure Virtual Machine"
	case "storage":
		return "Azure Storage Account"
	case "aks":
		return "Azure Kubernetes Service"
	default:
		return "Unknown Resource"
	}
}

// Exported function returning a VirtualMachine
func NewVirtualMachine(name string, location string) VirtualMachine {
	return VirtualMachine{
		Name:     name,
		Location: location,
		status:   "Running",
	}
}

// Exported method accessing an unexported struct field
func (vm VirtualMachine) GetStatus() string {
	return vm.status
}
