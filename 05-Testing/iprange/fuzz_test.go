package iprange

import (
	"bytes"
	"net"
	"testing"
)

func ipLE(a, b net.IP) bool {
	aa, bb := a.To4(), b.To4()
	return aa != nil && bb != nil && bytes.Compare(aa, bb) <= 0
}

func FuzzParseList(f *testing.F) {
	for _, s := range []string{
		"10.0.0.1",
		"10.0.0.0/24",
		"10.0.0.1-10.0.0.10",
		"10.0.0.1-10",
		"192.168.1.*",
		"0.0.0.0-255.255.255.255",
		"", " ", "\t",
		"999.999.999.999",
		"10.0.0.-1",
		"a.b.c.d",
		"10..0.1",
		"10.0.0.0/33",
		"10.0.0.0/-1",
		"--",
		"192.168.1.10-5",
		"256.0.0.1",
		"10.0.0.1/",
	} {
		f.Add(s)
	}

	f.Fuzz(func(t *testing.T, s string) {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("ParseList panicked on %q: %v", s, r)
			}
		}()

		ranges, err := ParseList(s)
		if err != nil {
			return
		}

		for i, r := range ranges {
			if r.Min == nil || r.Max == nil || r.Min.To4() == nil || r.Max.To4() == nil {
				t.Fatalf("non-IPv4 or nil in result for %q at #%d: %v - %v", s, i, r.Min, r.Max)
			}

			if !ipLE(r.Min, r.Max) {
				t.Fatalf("min>max for %q at #%d: %v > %v", s, i, r.Min, r.Max)
			}
		}
	})
}
