package tabletest

import (
	"strings"
	"testing"
	"time"
)

func TestParseDuration(t *testing.T) {
	t.Parallel()

	type tc struct {
		name   string
		in     string
		want   time.Duration
		errSub string
	}

	tests := []tc{
		{name: "trista...", in: "300ms", want: 300 * time.Millisecond},
		{name: "zero", in: "0", want: 0},
		{name: "minute and half", in: "1m30s", want: time.Minute + 30*time.Second},

		{in: "10us", want: 10 * time.Microsecond},
		{in: "2h", want: 2 * time.Hour},
		{in: "1.25s", want: time.Second + 250*time.Millisecond},
		{in: "", errSub: "invalid duration"},

		{in: "-.s", errSub: "invalid duration"},
		{in: "10", errSub: "missing unit"},
		{in: "-1.5h", want: -(time.Hour + 30*time.Minute)},
		{in: "1x", errSub: "unknown unit"},
		{name: "overflow int parse", in: "9223372036854775808ns", errSub: "invalid duration"},
		{name: "one dot unit", in: "1.s", want: time.Second},
		{name: "less_than_one_ns", in: "0.4ns", want: 0},
		{name: "plus only", in: "+", errSub: "invalid duration"},
		{name: "letter start", in: "s", errSub: "invalid duration"},
		{name: "minus only", in: "-", errSub: "invalid duration"},
		{name: "fraction no int", in: ".5s", want: 500 * time.Millisecond},
		{name: "micro U+00B5", in: "10µs", want: 10 * time.Microsecond},
		{name: "negative composite", in: "-2h30m", want: -(2*time.Hour + 30*time.Minute)},
		{name: "minus zero", in: "-0", want: 0},
		{name: "plus sign ms", in: "+10ms", want: 10 * time.Millisecond},
		{name: "zero with unit", in: "0s", want: 0},
		{name: "missing unit after dot", in: "1.", errSub: "missing unit"},
		{name: "overflow multiply hour", in: "2562048h", errSub: "invalid duration"},
		{name: "overflow on sum", in: "9223372036854775806ns2ns", errSub: "invalid duration"},
		{name: "ns simple", in: "42ns", want: 42 * time.Nanosecond},
		{name: "micro Greek mu", in: "10μs", want: 10 * time.Microsecond},
		{name: "plus zero", in: "+0", want: 0},
		{name: "fraction long overflow", in: "0.123456789012345678901234567890ns", want: 0},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := ParseDuration(tt.in)

			if tt.errSub != "" {
				if err == nil || !strings.Contains(err.Error(), tt.errSub) {
					t.Fatalf(
						"ParseDuration(%q) error = %v, want contains %q",
						tt.in,
						err,
						tt.errSub,
					)
				}

				return
			}

			if err != nil {
				t.Fatalf("ParseDuration(%q) unexpected error: %v", tt.in, err)
			}

			if got != tt.want {
				t.Fatalf("ParseDuration(%q) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}
