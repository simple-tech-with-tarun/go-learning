package main

import "testing"

func TestValidateReplicas(t *testing.T) {
	replicas, err := validateReplicas("vm-prod-5",100)
	if err != nil{
		t.Fatalf("Expected no error, got: %v", err)
	}

	if replicas != 100{
		t.Errorf("Expected 3 replicas, got: %d", replicas)
	}
}
