// Copyright 2018 Google LLC All Rights Reserved.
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

package layout

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"io"
	"path/filepath"
	"testing"

	v1 "github.com/google/go-containerregistry/pkg/v1"
	"github.com/google/go-containerregistry/pkg/v1/empty"
	"github.com/google/go-containerregistry/pkg/v1/types"
)

var (
	gcIndexPath              = filepath.Join("testdata", "test_gc_index")
	gcIndexBlobHash          = "sha256:492b89b9dd3cda4596f94916d17f6901455fb8bd7f4c5a2a90df8d39c90f48a0"
	gcUnknownMediaTypePath   = filepath.Join("testdata", "test_gc_image_unknown_mediatype")
	gcUnknownMediaTypeErr    = "gc: unknown media type: application/vnd.oci.descriptor.v1+json"
	gcTestOneImagePath       = filepath.Join("testdata", "test_index_one_image")
	gcTestIndexMediaTypePath = filepath.Join("testdata", "test_index_media_type")
)

func TestGcIndex(t *testing.T) {
	lp, err := FromPath(gcIndexPath)
	if err != nil {
		t.Fatalf("FromPath() = %v", err)
	}

	removed, err := lp.GarbageCollect()
	if err != nil {
		t.Fatalf("GarbageCollect() = %v", err)
	}

	if len(removed) != 1 {
		t.Fatalf("expected to have only one gc-able blob")
	}
	if removed[0].String() != gcIndexBlobHash {
		t.Fatalf("wrong blob is gc-ed: expected '%s', got '%s'", gcIndexBlobHash, removed[0].String())
	}
}

func TestGcSHA512Descriptors(t *testing.T) {
	lp, err := Write(t.TempDir(), empty.Index)
	if err != nil {
		t.Fatal(err)
	}

	writeBlob := func(mt types.MediaType, value any) v1.Descriptor {
		t.Helper()
		raw, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		h, err := v1.Hasher("sha512")
		if err != nil {
			t.Fatal(err)
		}
		h.Write(raw)
		digest := v1.Hash{Algorithm: "sha512", Hex: hex.EncodeToString(h.Sum(nil))}
		if err := lp.WriteBlob(digest, io.NopCloser(bytes.NewReader(raw))); err != nil {
			t.Fatal(err)
		}
		return v1.Descriptor{MediaType: mt, Digest: digest, Size: int64(len(raw))}
	}

	config := writeBlob(types.OCIConfigJSON, v1.ConfigFile{
		Architecture: "amd64",
		OS:           "linux",
		RootFS:       v1.RootFS{Type: "layers", DiffIDs: []v1.Hash{}},
	})
	image := writeBlob(types.OCIManifestSchema1, v1.Manifest{
		SchemaVersion: 2,
		Config:        config,
		Layers:        []v1.Descriptor{},
	})
	index := writeBlob(types.OCIImageIndex, v1.IndexManifest{
		SchemaVersion: 2,
		Manifests:     []v1.Descriptor{image},
	})
	if err := lp.AppendDescriptor(index); err != nil {
		t.Fatal(err)
	}

	removed, err := lp.GarbageCollect()
	if err != nil {
		t.Fatal(err)
	}
	if len(removed) != 0 {
		t.Errorf("GarbageCollect() = %v, want no unreferenced blobs", removed)
	}
}

func TestGcOneImage(t *testing.T) {
	lp, err := FromPath(gcTestOneImagePath)
	if err != nil {
		t.Fatalf("FromPath() = %v", err)
	}

	removed, err := lp.GarbageCollect()
	if err != nil {
		t.Fatalf("GarbageCollect() = %v", err)
	}

	if len(removed) != 0 {
		t.Fatalf("expected to have to gc-able blobs")
	}
}

func TestGcIndexMediaType(t *testing.T) {
	lp, err := FromPath(gcTestIndexMediaTypePath)
	if err != nil {
		t.Fatalf("FromPath() = %v", err)
	}

	removed, err := lp.GarbageCollect()
	if err != nil {
		t.Fatalf("GarbageCollect() = %v", err)
	}

	if len(removed) != 0 {
		t.Fatalf("expected to have to gc-able blobs")
	}
}

func TestGcUnknownMediaType(t *testing.T) {
	lp, err := FromPath(gcUnknownMediaTypePath)
	if err != nil {
		t.Fatalf("FromPath() = %v", err)
	}

	_, err = lp.GarbageCollect()
	if err == nil {
		t.Fatalf("expected GarbageCollect to return err but did not")
	}

	if err.Error() != gcUnknownMediaTypeErr {
		t.Fatalf("expected error '%s', got '%s'", gcUnknownMediaTypeErr, err.Error())
	}
}
