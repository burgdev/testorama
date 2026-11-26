package script

// THE GOLDEN READER, exported (the S5 arm pin's finding): the spike's
// goja keys over the corpus — the binary TJSG0001 format — had THREE
// private readers (the engine tests, the srv package's tests, and the
// shipped binary's pin). One reader, exported; the tests call it.

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
)

// GoldenMagic is the recorded-golden's magic (a spike artifact's
// version tag: TJSG = testorama JS golden, 0001 the format).
const GoldenMagic = "TJSG0001"

// LoadGolden reads the recorded goja keys (testdata/goja_golden.bin.gz,
// relative to the package) — the inputs and their keys in corpus order.
// The cross-engine oracle (source == bytecode == frozen == goja == the
// recorded keys) and every binary's arm pin read it.
func LoadGolden() (inputs, keys []string, err error) {
	f, err := os.Open("testdata/goja_golden.bin.gz")
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = f.Close() }()
	zr, err := gzip.NewReader(f)
	if err != nil {
		return nil, nil, err
	}
	b, err := io.ReadAll(zr)
	if err != nil {
		return nil, nil, err
	}
	return parseGolden(b)
}

// LoadGoldenBytes is LoadGolden over bytes already read (a caller
// outside the package passes the file's contents).
func LoadGoldenBytes(b []byte) (inputs, keys []string, err error) {
	zr, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		return nil, nil, err
	}
	raw, err := io.ReadAll(zr)
	if err != nil {
		return nil, nil, err
	}
	return parseGolden(raw)
}

func parseGolden(b []byte) (inputs, keys []string, err error) {
	if len(b) < len(GoldenMagic) || string(b[:len(GoldenMagic)]) != GoldenMagic {
		return nil, nil, errors.New("golden: bad magic")
	}
	b = b[len(GoldenMagic):]
	if len(b) < 4 {
		return nil, nil, errors.New("golden: truncated count")
	}
	n := int(binary.BigEndian.Uint32(b))
	b = b[4:]
	for i := 0; i < n; i++ {
		var rec [2]string
		for j := 0; j < 2; j++ {
			if len(b) < 4 {
				return nil, nil, errors.New("golden: truncated length")
			}
			l := int(binary.BigEndian.Uint32(b))
			b = b[4:]
			if len(b) < l {
				return nil, nil, errors.New("golden: truncated record")
			}
			rec[j] = string(b[:l])
			b = b[l:]
		}
		inputs = append(inputs, rec[0])
		keys = append(keys, rec[1])
	}
	if len(b) != 0 {
		return nil, nil, fmt.Errorf("golden: %d trailing bytes", len(b))
	}
	return inputs, keys, nil
}
