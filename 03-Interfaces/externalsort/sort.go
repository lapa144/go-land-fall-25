//go:build !solution

package externalsort

import (
	"bufio"
	"container/heap"
	"io"
	"os"
	"sort"
)

type lineReader struct {
	r *bufio.Reader
}

func (lr *lineReader) ReadLine() (string, error) {
	line, err := lr.r.ReadString('\n')

	if len(line) > 0 && line[len(line)-1] == '\n' {
		line = line[:len(line)-1]
	}

	if err == io.EOF && len(line) > 0 {
		return line, nil
	}

	if err == io.EOF {
		return "", io.EOF
	}

	return line, err
}

func NewReader(r io.Reader) LineReader {
	buf := bufio.NewReader(r)
	return &lineReader{r: buf}
}

type lineWriter struct {
	w *bufio.Writer
}

func (lw *lineWriter) Write(line string) error {
	if _, err := lw.w.WriteString(line + "\n"); err != nil {
		return err
	}

	return lw.w.Flush()
}

func NewWriter(w io.Writer) LineWriter {
	buf := bufio.NewWriter(w)
	return &lineWriter{w: buf}
}

type lineItem struct {
	line string
	idx  int
}

type lineHeap []lineItem

func (h lineHeap) Len() int           { return len(h) }
func (h lineHeap) Less(i, j int) bool { return h[i].line < h[j].line }
func (h lineHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *lineHeap) Push(x any) { *h = append(*h, x.(lineItem)) }

func (h *lineHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[:n-1]

	return x
}

func Merge(w LineWriter, readers ...LineReader) error {
	h := make(lineHeap, 0, len(readers))
	heap.Init(&h)

	for i, r := range readers {
		s, err := r.ReadLine()
		if err == io.EOF {
			continue
		}

		if err != nil {
			return err
		}

		heap.Push(&h, lineItem{line: s, idx: i})
	}

	for h.Len() > 0 {
		it := heap.Pop(&h).(lineItem)
		if err := w.Write(it.line); err != nil {
			return err
		}

		s, err := readers[it.idx].ReadLine()
		if err == nil {
			heap.Push(&h, lineItem{line: s, idx: it.idx})
		} else if err != io.EOF {
			return err
		}
	}

	return nil
}

type sliceReader struct {
	a []string
	i int
}

func (sr *sliceReader) ReadLine() (string, error) {
	if sr.i >= len(sr.a) {
		return "", io.EOF
	}

	s := sr.a[sr.i]
	sr.i++

	return s, nil
}

func readAllLines(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	lr := NewReader(f)

	var res []string

	for {
		s, err := lr.ReadLine()
		if err == io.EOF {
			return res, nil
		}

		if err != nil {
			return nil, err
		}

		res = append(res, s)
	}
}

func Sort(w io.Writer, in ...string) error {
	if len(in) == 0 {
		return nil
	}

	readers := make([]LineReader, 0, len(in))
	for _, path := range in {
		lines, err := readAllLines(path)
		if err != nil {
			return err
		}

		sort.Strings(lines)
		readers = append(readers, &sliceReader{a: lines})
	}

	lw := NewWriter(w)

	return Merge(lw, readers...)
}
