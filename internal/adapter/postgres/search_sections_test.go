package postgres

import (
	"strconv"
	"strings"
	"testing"
)

func TestVectorLiteralFormat(t *testing.T) {
	tests := []struct {
		name   string
		vector []float32
		want   string
	}{
		{name: "empty vector", vector: nil, want: "[]"},
		{name: "single value", vector: []float32{0.5}, want: "[0.5]"},
		{name: "negative values", vector: []float32{-0.5, 0.25}, want: "[-0.5,0.25]"},
		{name: "zero", vector: []float32{0}, want: "[0]"},
		{name: "small value keeps every digit", vector: []float32{2.1209882e-05}, want: "[0.000021209882]"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := vectorLiteral(tt.vector); got != tt.want {
				t.Errorf("literal = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestVectorLiteralSurvivesRoundTrip(t *testing.T) {
	vector := []float32{
		0.006613842,
		-0.040904462,
		2.1209882e-05,
		0.23190278,
		-1.4901161e-08,
		0.1,
		-0.0000001,
		1,
		-1,
	}

	literal := vectorLiteral(vector)
	parts := strings.Split(strings.Trim(literal, "[]"), ",")

	if len(parts) != len(vector) {
		t.Fatalf("literal has %d values, want %d", len(parts), len(vector))
	}

	for i, part := range parts {
		parsed, err := strconv.ParseFloat(part, 32)
		if err != nil {
			t.Fatalf("value %d: %v", i, err)
		}

		if float32(parsed) != vector[i] {
			t.Errorf("value %d: %q parses back as %v, want %v", i, part, float32(parsed), vector[i])
		}
	}
}
