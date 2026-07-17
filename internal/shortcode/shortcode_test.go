package shortcode

import "testing"

func TestGenerateReturnsValidCode(t *testing.T) {
	generator := NewGenerator()

	code, err := generator.Generate()
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}

	if err := Validate(code); err != nil {
		t.Fatalf("generated invalid code %q: %v", code, err)
	}
}

func TestValidateRejectsInvalidCode(t *testing.T) {
	tests := []string{
		"",
		"abc",
		"12345678901",
		"aaaaaaaaa-",
	}

	for _, tc := range tests {
		if err := Validate(tc); err == nil {
			t.Fatalf("expected error for code %q", tc)
		}
	}
}
