package xio

import (
	"bytes"
	"io"
)

// ToString converts the data read from the given *bytes.Reader into a string and returns it.
// It buffers the data read from the reader using a *bytes.Buffer and then converts it to a string using
// the buf.String() method. If any error occurs during copying or converting the data, an error is returned.
func ToString(reader *bytes.Reader) (string, error) {
	buf := new(bytes.Buffer)
	_, err := io.Copy(buf, reader)
	if err != nil {
		return "", err
	}

	return buf.String(), nil
}
