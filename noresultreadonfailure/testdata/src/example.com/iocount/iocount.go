package iocount

import (
	"io"
	"os"
)

type file struct{}

func (file) Read(p []byte) (int, error)               { return 0, nil }
func (file) ReadAt(p []byte, off int64) (int, error)  { return 0, nil }
func (file) Write(p []byte) (int, error)              { return 0, nil }
func (file) WriteString(s string) (int, error)        { return 0, nil }
func (file) WriteAt(p []byte, off int64) (int, error) { return 0, nil }

func process([]byte) {}

func count(int) {}

func count64(int64) {}

func reader(r io.Reader, buf []byte) error {
	n, err := r.Read(buf)
	process(buf[:n])
	if err != nil {
		return err
	}
	return nil
}

func methods(f file, buf []byte) error {
	n, err := f.Read(buf)
	count(n)
	n, err = f.ReadAt(buf, 0)
	count(n)
	n, err = f.Write(buf)
	count(n)
	n, err = f.WriteString("s")
	count(n)
	n, err = f.WriteAt(buf, 0)
	count(n)
	return err
}

func osFile(f *os.File, buf []byte) error {
	n, err := f.Read(buf)
	count(n)
	return err
}

func functions(r io.Reader, w io.Writer, buf []byte) error {
	n, err := io.ReadFull(r, buf)
	count(n)
	n, err = io.ReadAtLeast(r, buf, 1)
	count(n)
	n, err = io.WriteString(w, "s")
	count(n)
	c, err := io.Copy(w, r)
	count64(c)
	c, err = io.CopyN(w, r, 1)
	count64(c)
	c, err = io.CopyBuffer(w, r, buf)
	count64(c)
	return err
}
