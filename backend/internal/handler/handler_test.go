package handler

import "testing"

func TestValidProduct(t *testing.T) {
	tests := []struct {
		name  string
		input productInput
		want  bool
	}{
		{"valid", productInput{Title: "Phone", Price: 100, CategoryID: 1}, true},
		{"title too short", productInput{Title: "A", Price: 100, CategoryID: 1}, false},
		{"negative price", productInput{Title: "Phone", Price: -1, CategoryID: 1}, false},
		{"missing category", productInput{Title: "Phone", Price: 100}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validProduct(tt.input); got != tt.want {
				t.Fatalf("validProduct()=%v, want %v", got, tt.want)
			}
		})
	}
}
