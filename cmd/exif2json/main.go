package main

import (
	"flag"
	"log"

	ej "github.com/takanoriyanagitani/go-exif2json"
)

//nolint:gochecknoglobals
var opts ej.ExifScanOpts = ej.ExifScanOptsDefault

const imageLimitDefault int64 = 16777216

func sub() error {
	var imageLimit int64
	flag.Int64Var(&imageLimit, "input-exif-bytes-limit", imageLimitDefault, "input bytes limit")
	flag.Parse()
	return opts.StdinToExifBytesToExifToJSONToStdout(imageLimit)
}

func main() {
	err := sub()
	if nil != err {
		log.Printf("%v\n", err)
	}
}
