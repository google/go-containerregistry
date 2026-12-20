// Copyright 2022 Google LLC All Rights Reserved.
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

// Package compression abstracts over gzip and zstd.
package compression

import "io"

// Codec replaces the library behind a compression algorithm, e.g. pgzip for
// gzip. Nil fields fall back to the default library, compress/gzip for gzip.
// Compressed output, and with it the layer digest, depends on the codec.
type Codec struct {
	NewReader      func(r io.Reader) (io.ReadCloser, error)
	NewWriterLevel func(w io.Writer, level int) (io.WriteCloser, error)
}

// Compression is an enumeration of the supported compression algorithms
type Compression string

// The collection of known MediaType values.
const (
	None Compression = "none"
	GZip Compression = "gzip"
	ZStd Compression = "zstd"
)
