package gzep

import (
	"compress/gzip"
	"io"
	"sync"
)

var gzipPool = sync.Pool{
	New: func() any {
		return gzip.NewWriter(io.Discard)
	},
}

func Encode(data []byte, w io.Writer) error {
	ww := gzipPool.Get().(*gzip.Writer)
	ww.Reset(w)

	_, werr := ww.Write(data)
	cerr := ww.Close()

	ww.Reset(io.Discard)
	gzipPool.Put(ww)

	if werr != nil {
		return werr
	}

	return cerr
}
