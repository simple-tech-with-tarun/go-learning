package resource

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
