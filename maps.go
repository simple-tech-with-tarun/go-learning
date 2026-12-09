package main

import (
	"fmt"
	"sort"
)

func demonstrateMap() {
	resourceTypes := map[string]string{
		"vm-prod-01":      "Virtual Machine",
		"kv-prod-01":      "Key Vault",
		"storage-prod-01": "Storage Account",
	}
	resourceTypes["vm-prod-01"] = "Azure Virtual Machine"
	resourceTypes["aks-prod-01"] = "AKS Cluster"
	delete(resourceTypes, "storage-prod-01")

	fmt.Println(resourceTypes)

	environments := map[string]string{
		"dev":  "Development",
		"prod": "Production",
		"test": "Testing",
	}
	fmt.Println(environments["prod"])

	fmt.Println(resourceTypes["unknown-resource"])

	resourceType, exists := resourceTypes["unknown-resource"]
	fmt.Println(resourceType)
	fmt.Println(exists)

	resourceTypesInt := map[string]int{
		"vm-prod-1": 3,
	}
	fmt.Println(resourceTypesInt["aks-prod-01"])

	for resourceID, resourceType := range resourceTypes {
		fmt.Println(resourceID, resourceType)
	}

	for resourceID := range resourceTypes {
		fmt.Println(resourceID)
	}
	for _, resourceType := range resourceTypes {
		fmt.Println(resourceType)
	}

	var resourceIDs []string

	for resoueceID := range resourceTypes {
		resourceIDs = append(resourceIDs, resoueceID)
	}

	sort.Strings(resourceIDs)

	for _, resourceID := range resourceIDs {
		fmt.Println(resourceID, resourceTypes[resourceID])
	}
}
