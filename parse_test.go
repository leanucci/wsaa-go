package wsaa

import "testing"

func TestParseEnvironmentTesting(t *testing.T) {
	got, err := ParseEnvironment("testing")
	if err != nil {
		t.Fatalf("ParseEnvironment(%q) error = %v, want nil", "testing", err)
	}
	if got != Testing {
		t.Errorf("ParseEnvironment(%q) = %v, want %v", "testing", got, Testing)
	}
}

func TestParseEnvironmentProduction(t *testing.T) {
	got, err := ParseEnvironment("production")
	if err != nil {
		t.Fatalf("ParseEnvironment(%q) error = %v, want nil", "production", err)
	}
	if got != Production {
		t.Errorf("ParseEnvironment(%q) = %v, want %v", "production", got, Production)
	}
}

func TestParseEnvironmentUnknown(t *testing.T) {
	if _, err := ParseEnvironment("other"); err == nil {
		t.Errorf("ParseEnvironment(%q) error = nil, want non-nil", "other")
	}
}

func TestParseEnvironmentInvalid(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "upper case", input: "TESTING"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := ParseEnvironment(tt.input); err == nil {
				t.Errorf("ParseEnvironment(%q) error = nil, want non-nil", tt.input)
			}
		})
	}
}
