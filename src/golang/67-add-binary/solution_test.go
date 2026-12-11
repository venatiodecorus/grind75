package golang

import "testing"

func TestAddBinary(t *testing.T) {
	tests := []struct {
		name string
		a    string
		b    string
		want string
	}{
		{
			name: "Example 1: a = 11, b = 1",
			a:    "11",
			b:    "1",
			want: "100",
		},
		{
			name: "Example 2: a = 1010, b = 1011",
			a:    "1010",
			b:    "1011",
			want: "10101",
		},
		{
			name: "Example 3: a = 1110001, b = 110100100",
			a:    "1110001",
			b:    "110100100",
			want: "1000010101",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := addBinary(tt.a, tt.b)
			if got != tt.want {
				t.Errorf("addBinary(%q, %q) = %q; want %q", tt.a, tt.b, got, tt.want)
			}
		})
	}
}
