package main

import "testing"

func TestAppendOAuthKeyDefaults(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "bare oauth secret gets safe defaults",
			in:   "tskey-client-kExample-secret",
			want: "tskey-client-kExample-secret?ephemeral=false&preauthorized=true",
		},
		{
			name: "explicit params are preserved",
			in:   "tskey-client-kExample-secret?ephemeral=false&preauthorized=false",
			want: "tskey-client-kExample-secret?ephemeral=false&preauthorized=false",
		},
		{
			name: "regular auth key is untouched",
			in:   "tskey-auth-kExample-secret",
			want: "tskey-auth-kExample-secret",
		},
		{
			name: "empty key is untouched",
			in:   "",
			want: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := appendOAuthKeyDefaults(tt.in); got != tt.want {
				t.Errorf("appendOAuthKeyDefaults(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
