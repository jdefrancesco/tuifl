package app

import "testing"

func TestRenderVelCell(t *testing.T) {
	cases := []struct {
		name string
		vel  float64
		want string
	}{
		{"off", 0, " . "},
		{"nearOff", 0.01, " 1 "},
		{"mid", 0.5, " 5 "},
		{"upper", 0.9, " 9 "},
		{"fullNear", 0.95, " X "},
		{"full", 1.0, " X "},
		{"negative", -1, " . "},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := RenderVelCell(tc.vel); got != tc.want {
				t.Fatalf("RenderVelCell(%v) = %q, want %q", tc.vel, got, tc.want)
			}
		})
	}
}
