package handler

import (
	"net/http"
	"testing"
)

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

func TestDetectContentTypeRejectsExtensionSpoofing(t *testing.T) {
	// A plain-text payload must not be accepted as an image just because the
	// uploaded filename ends in .jpg.
	got := http.DetectContentType([]byte("this is not a jpeg image"))
	if got == "image/jpeg" || got == "image/png" || got == "image/webp" {
		t.Fatalf("plain text was detected as an image: %q", got)
	}
}

func TestAllowedImageSignatures(t *testing.T) {
	tests := []struct {
		name string
		data []byte
		want string
	}{
		{"jpeg", []byte{0xff, 0xd8, 0xff, 0xe0, 0x00, 0x10, 'J', 'F', 'I', 'F', 0x00, 0x01}, "image/jpeg"},
		{"png", []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}, "image/png"},
		{"webp", []byte{'R', 'I', 'F', 'F', 0x24, 0, 0, 0, 'W', 'E', 'B', 'P', 'V', 'P', '8', ' '}, "image/webp"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := http.DetectContentType(tt.data); got != tt.want {
				t.Fatalf("DetectContentType()=%q, want %q", got, tt.want)
			}
		})
	}
}
