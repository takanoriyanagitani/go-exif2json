#!/bin/sh

iexif="./input.exif.dat"

test -f "${iexif}" || exec env iname="${iexif}" sh -c '
	echo input exif raw bytes "${iname}" missing.
	echo you need to get some exif bytes to run this demo.
	exit 1
'

cat "${iexif}" |
	wasmtime \
		run \
		./exif2json.wasm \
		-input-exif-bytes-limit 16777216 |
	jq
