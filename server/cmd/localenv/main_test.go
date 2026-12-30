package main

import "testing"

func TestVolumeName(t *testing.T) {
	// Each hash is the start of `printf %s <root> | shasum -a 256`.
	tests := []struct {
		root string
		want string
	}{
		{"/home/me/main", "paperdoll-main-8c3f-pg"},
		{"/home/you/main", "paperdoll-main-9a26-pg"},
		{"/home/me/My_App.v2-dev", "paperdoll-myappv2-dev-9d85-pg"},
	}
	for _, tt := range tests {
		if got := volumeName(tt.root); got != tt.want {
			t.Errorf("volumeName(%q) = %q, want %q", tt.root, got, tt.want)
		}
	}
}
