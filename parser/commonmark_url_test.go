package parser

import "testing"

func TestCommonMarkURLPercent(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"foo%2F", "foo%2F"},
		{"foo%2f", "foo%2f"},
		{"foo%<20b", "foo%25%3C20b"},
		{"%zz", "%25zz"},
		{"%2", "%252"},
		{"%", "%25"},
		{"a%G1b%1Gb", "a%25G1b%251Gb"},
		{"%20%", "%20%25"},
	}
	for _, tt := range tests {
		if got := string(commonMarkURL([]byte(tt.in))); got != tt.want {
			t.Errorf("commonMarkURL(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
