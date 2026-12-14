package main

import "testing"

func TestValidateReplicas(t *testing.T) {
	replicas, err := validateReplicas("vm-prod-5", 100)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if replicas != 100 {
		t.Errorf("Expected 100 replicas, got: %d", replicas)
	}
}

func TestValidateReplicasTable(t *testing.T) {
	tests := []struct {
		name       string
		replicas   int
		want       int
		wantErr    bool
		wantErrMsg string
	}{
		{"valid replicas", 3, 3, false, ""},
		{"zero replicas", 0, 0, true, "VM vm-prod-10 has invalid replica count: 0"},
		{"negative replicas", -5, 0, true, "VM vm-prod-10 has invalid replica count: -5"},
		{"large replica count", 100, 100, false, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := validateReplicas("vm-prod-10", tt.replicas)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Expected error: %t, got error: %v", tt.wantErr, err)
			}
			if err != nil && err.Error() != tt.wantErrMsg {
				t.Errorf("Expected error message %q, got %q", tt.wantErrMsg, err.Error())
			}
			if got != tt.want {
				t.Errorf("Expected %d, got %d", tt.want, got)
			}
		})
	}
}

func TestValidateCPUTable(t *testing.T) {
	tests := []struct {
		name       string
		usage      float32
		want       float32
		wantErr    bool
		wantErrMsg string
	}{
		{"valid CPU usage", 75.5, 75.5, false, ""},
		{"zero CPU usage", 0, 0, false, ""},
		{"maximum CPU usage", 100, 100, false, ""},
		{"negative CPU usage", -10, 0, true, "VM vm-prod-10 has invalid CPU usage: -10.00"},
		{"CPU usage above 100", 120, 0, true, "VM vm-prod-10 has invalid CPU usage: 120.00"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := validateCPU("vm-prod-10", tt.usage)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Expected error: %t got error: %v", tt.wantErr, err)
			}
			if err != nil && err.Error() != tt.wantErrMsg {
				t.Errorf("Expected error message %q, got %q", tt.wantErrMsg, err.Error())
			}
			if got != tt.want {
				t.Errorf("Expected %.2f, got %.2f", tt.want, got)
			}
		})
	}
}
