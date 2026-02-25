package exif2json

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"

	ge "github.com/dsoprea/go-exif/v3"
)

type ExifTags []ge.ExifTag

func (a ExifTags) ToWriter(wtr io.Writer) error {
	var enc *json.Encoder = json.NewEncoder(wtr)
	for _, tag := range a {
		err := enc.Encode(tag)
		if nil != err {
			return err
		}
	}
	return nil
}

func (a ExifTags) ToStdout() error {
	var bw *bufio.Writer = bufio.NewWriter(os.Stdout)
	err := a.ToWriter(bw)
	return errors.Join(err, bw.Flush())
}

func ReaderToExifBytes(rdr io.Reader, limit int64) ([]byte, error) {
	var buf bytes.Buffer
	var limited io.Reader = &io.LimitedReader{
		R: rdr,
		N: limit,
	}
	_, err := io.Copy(&buf, limited)
	return buf.Bytes(), err
}

func StdinToExifBytes(limit int64) ([]byte, error) {
	return ReaderToExifBytes(os.Stdin, limit)
}

type ExifScanOpts struct{ *ge.ScanOptions }

func (o ExifScanOpts) Scan(exifBytes []byte) ([]ge.ExifTag, error) {
	tags, _, err := ge.GetFlatExifData(exifBytes, o.ScanOptions)
	return tags, err
}

func (o ExifScanOpts) StdinToExifBytesToExifToJSONToStdout(limit int64) error {
	exifBytes, err := StdinToExifBytes(limit)
	if nil != err {
		return err
	}

	tags, err := o.Scan(exifBytes)
	if nil != err {
		return err
	}

	return ExifTags(tags).ToStdout()
}

//nolint:gochecknoglobals
var ExifScanOptsDefault ExifScanOpts = ExifScanOpts{
	ScanOptions: &ge.ScanOptions{},
}
