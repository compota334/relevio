package base

import (
	"bytes"
	"io"
	"os"
	"slices"
)

// FirstPiece is how much FromTheEnd reads at first.
const FirstPiece = 256 << 10

// FromTheEnd gives the lines of a file to read, the last one first, until it says
// it has found what it wanted.
func FromTheEnd(file string, read func(line []byte) bool) error {
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	for piece := int64(FirstPiece); ; piece *= 4 {
		start := max(info.Size()-piece, 0)
		data := make([]byte, info.Size()-start)
		n, err := f.ReadAt(data, start)
		if err != nil && err != io.EOF {
			return err
		}
		for _, line := range slices.Backward(bytes.Split(data[:n], []byte("\n"))) {
			if read(line) {
				return nil
			}
		}
		if start == 0 {
			return nil
		}
	}
}
