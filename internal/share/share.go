// SPDX-License-Identifier: Apache-2.0

// Package share has what packages goaring and goaring64 share, and is of no use to
// anybody else.
package share

import (
	"bufio"
	"bytes"
	"io"
	"slices"
	"sync"
)

// AppendLoaded is goaring.AppendSorted for n values that need not be in memory together.
// Package goaring sets it when the program starts.
//
// load writes the values from index i on to lows, until it is full, and reports false if
// it finds that they are not sorted. most is the most different upper halves that the
// values can have if they are sorted. If they are not, AppendLoaded returns dst as it was
// and false.
var AppendLoaded func(dst []byte, n, most int, load func(lows []uint32, i int) bool) ([]byte, bool)

// Rest returns about how many bytes the encoding of left more values takes, if that of
// done values takes size.
func Rest(size, done, left int) int {
	return int(float64(size)*float64(left)/float64(done)*(1+1./16)) + 1
}

// writeRoom is how many bytes a Writer collects before it writes them.
const writeRoom = 1 << 14

// Buffer is a *bytes.Buffer or a *bufio.Writer.
type Buffer interface {
	io.Writer
	AvailableBuffer() []byte
}

// WriteTo calls write with a buffer that leads to w, and returns the bytes that reached w.
// size is how many bytes write will write. If w is itself a buffer, write gets w.
func WriteTo(w io.Writer, size int, write func(Buffer) (int64, error)) (int64, error) {
	switch w := w.(type) {
	case *bytes.Buffer:
		w.Grow(size)
		return write(w)
	case *bufio.Writer:
		if w.Size() >= writeRoom {
			return write(w)
		}
	}
	c := collectors.Get().(*collector)
	c.w, c.n = w, 0
	c.buf.Reset(c)
	write(c.buf)
	err := c.buf.Flush() // reports any earlier error too
	n := c.n
	c.w = nil
	collectors.Put(c)
	return n, err
}

// Room returns n bytes to fill and then write to w, before anything else is written to it.
// They are w's own memory if it has as many.
func Room(w Buffer, n int) []byte {
	if w, ok := w.(*bufio.Writer); ok && w.Available() < n {
		w.Flush() // w keeps the error, and the next write returns it
	}
	return slices.Grow(w.AvailableBuffer(), n)[:n]
}

var collectors = sync.Pool{New: func() any {
	c := new(collector)
	c.buf = bufio.NewWriterSize(c, writeRoom)
	return c
}}

// collector counts what its buffer writes to w.
type collector struct {
	buf *bufio.Writer
	w   io.Writer
	n   int64
}

func (c *collector) Write(p []byte) (int, error) {
	n, err := c.w.Write(p)
	c.n += int64(n)
	return n, err
}
