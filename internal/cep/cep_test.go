package cep

import "testing"

func TestValid(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		value string
		want  bool
	}{
		{name: "valid", value: "29902555", want: true},
		{name: "too short", value: "2990255", want: false},
		{name: "too long", value: "299025555", want: false},
		{name: "with hyphen", value: "29902-55", want: false},
		{name: "letters", value: "abcdefgh", want: false},
		{name: "empty", value: "", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := Valid(tt.value); got != tt.want {
				t.Fatalf("Valid(%q) = %v, want %v", tt.value, got, tt.want)
			}
		})
	}
}
