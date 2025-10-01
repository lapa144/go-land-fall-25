//go:build !solution

package otp

import (
	"io"
)

type streamReader struct {
	r    io.Reader
	prng io.Reader
}

func (s *streamReader) Read(p []byte) (int, error) {
	n, err := s.r.Read(p)
	if n > 0 {
		tempBuffer := make([]byte, n)
		if _, e := io.ReadFull(s.prng, tempBuffer); e != nil {
			return 0, e
		}

		for i := 0; i < n; i++ {
			p[i] ^= tempBuffer[i]
		}
	}

	return n, err
}

type streamWriter struct {
	w    io.Writer
	prng io.Reader
}

func (s *streamWriter) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}

	tempBuffer := make([]byte, len(p))
	if _, err := io.ReadFull(s.prng, tempBuffer); err != nil {
		return 0, err
	}

	out := make([]byte, len(tempBuffer))
	for i := 0; i < len(tempBuffer); i++ {
		out[i] = tempBuffer[i] ^ p[i]
	}

	written := 0
	for written < len(p) {
		n, err := s.w.Write(out[written:])

		written += n
		if err != nil {
			return written, err
		}
	}

	return written, nil
}

func NewReader(r io.Reader, prng io.Reader) io.Reader {
	return &streamReader{r: r, prng: prng}
}

func NewWriter(w io.Writer, prng io.Reader) io.Writer {
	return &streamWriter{w: w, prng: prng}
}
