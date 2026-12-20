// Copyright 2020 Google LLC All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//    http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package gzip provides helper functions for interacting with gzipped streams.
package gzip

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"io"

	"github.com/google/go-containerregistry/internal/and"
	"github.com/google/go-containerregistry/pkg/compression"
)

// MagicHeader is the start of gzip files.
var MagicHeader = []byte{'\x1f', '\x8b'}

// ReadCloser reads uncompressed input data from the io.ReadCloser and
// returns an io.ReadCloser from which compressed data may be read.
// This uses gzip.BestSpeed for the compression level.
func ReadCloser(r io.ReadCloser, c compression.Codec) io.ReadCloser {
	return ReadCloserLevel(r, gzip.BestSpeed, c)
}

// ReadCloserLevel reads uncompressed input data from the io.ReadCloser and
// returns an io.ReadCloser from which compressed data may be read.
// Refer to compress/gzip for the level:
// https://golang.org/pkg/compress/gzip/#pkg-constants
func ReadCloserLevel(r io.ReadCloser, level int, c compression.Codec) io.ReadCloser {
	pr, pw := io.Pipe()

	// For highly compressible layers, gzip.Writer will output a very small
	// number of bytes per Write(). This is normally fine, but when pushing
	// to a registry, we want to ensure that we're taking full advantage of
	// the available bandwidth instead of sending tons of tiny writes over
	// the wire.
	// 64K ought to be small enough for anybody.
	bw := bufio.NewWriterSize(pw, 2<<16)

	// Returns err so we can pw.CloseWithError(err)
	go func() error {
		// Always close the source reader when the goroutine exits,
		// regardless of which error path is taken. This prevents
		// resource leaks (e.g. pullLimiter token slots held by
		// limitedReadCloser wrappers around r).
		defer r.Close()

		gw, err := NewWriterLevel(bw, level, c)
		if err != nil {
			return pw.CloseWithError(err)
		}
		defer gw.Close()
		defer pw.Close()

		if _, err := io.Copy(gw, r); err != nil {
			return pw.CloseWithError(err)
		}

		if err := gw.Close(); err != nil {
			return pw.CloseWithError(err)
		}

		if err := bw.Flush(); err != nil {
			return pw.CloseWithError(err)
		}

		return nil
	}()

	return pr
}

// UnzipReadCloser reads compressed input data from the io.ReadCloser and
// returns an io.ReadCloser from which uncompressed data may be read.
func UnzipReadCloser(r io.ReadCloser, c compression.Codec) (io.ReadCloser, error) {
	var gr io.ReadCloser
	var err error
	if c.NewReader != nil {
		gr, err = c.NewReader(r)
	} else {
		gr, err = gzip.NewReader(r)
	}
	if err != nil {
		return nil, err
	}
	return &and.ReadCloser{
		Reader: gr,
		CloseFunc: func() error {
			// If the unzip fails, then this seems to return the same
			// error as the read.  We don't want this to interfere with
			// us closing the main ReadCloser, since this could leave
			// an open file descriptor (fails on Windows).
			// r closes first: a read-ahead codec like pgzip blocks in
			// Close until its pending read of r returns.
			err := r.Close()
			gr.Close()
			return err
		},
	}, nil
}

// NewWriterLevel creates a gzip writer from c, or from compress/gzip.
func NewWriterLevel(w io.Writer, level int, c compression.Codec) (io.WriteCloser, error) {
	if c.NewWriterLevel != nil {
		return c.NewWriterLevel(w, level)
	}
	return gzip.NewWriterLevel(w, level)
}

// Is detects whether the input stream is compressed.
func Is(r io.Reader) (bool, error) {
	magicHeader := make([]byte, 2)
	n, err := r.Read(magicHeader)
	if n == 0 && err == io.EOF {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return bytes.Equal(magicHeader, MagicHeader), nil
}
