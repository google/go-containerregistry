package tarball_test

import (
	"bytes"
	"crypto/sha512"
	"encoding/hex"
	"io"
	"testing"

	"github.com/google/go-containerregistry/pkg/name"
	v1 "github.com/google/go-containerregistry/pkg/v1"
	"github.com/google/go-containerregistry/pkg/v1/empty"
	"github.com/google/go-containerregistry/pkg/v1/mutate"
	"github.com/google/go-containerregistry/pkg/v1/static"
	"github.com/google/go-containerregistry/pkg/v1/tarball"
	"github.com/google/go-containerregistry/pkg/v1/types"
)

type layerWithSHA512Digest struct {
	v1.Layer
	digest v1.Hash
}

func (l layerWithSHA512Digest) Digest() (v1.Hash, error) { return l.digest, nil }

func newSHA512Layer(content []byte) v1.Layer {
	sum := sha512.Sum512(content)
	return layerWithSHA512Digest{
		Layer:  static.NewLayer(content, types.OCIUncompressedLayer),
		digest: v1.Hash{Algorithm: "sha512", Hex: hex.EncodeToString(sum[:])},
	}
}

func TestCalculateSizeSHA512Layer(t *testing.T) {
	content := []byte("tarball size regression")
	sha256Layer := static.NewLayer(content, types.OCIUncompressedLayer)
	sha512Layer := newSHA512Layer(content)
	secondSHA512Layer := newSHA512Layer([]byte("another layer"))
	tag, err := name.NewTag("example.com/size:latest")
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name   string
		layers []v1.Layer
	}{
		{name: "sha256", layers: []v1.Layer{sha256Layer}},
		{name: "sha512", layers: []v1.Layer{sha512Layer}},
		{name: "sha512_distinct_and_duplicate", layers: []v1.Layer{sha512Layer, secondSHA512Layer, sha512Layer}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			img, err := mutate.AppendLayers(empty.Image, tc.layers...)
			if err != nil {
				t.Fatal(err)
			}
			images := map[name.Reference]v1.Image{tag: img}
			wantSize, err := tarball.CalculateSize(images)
			if err != nil {
				t.Fatal(err)
			}

			var output bytes.Buffer
			updates := make(chan v1.Update, 100)
			if err := tarball.MultiRefWrite(images, &output, tarball.WithProgress(updates)); err != nil {
				t.Fatal(err)
			}
			close(updates)
			var final v1.Update
			for update := range updates {
				final = update
			}
			if final.Error != io.EOF {
				t.Errorf("final progress error = %v, want EOF", final.Error)
			}
			if final.Total != int64(output.Len()) || final.Complete != int64(output.Len()) {
				t.Errorf("final progress = %d/%d, written bytes = %d", final.Complete, final.Total, output.Len())
			}
			if wantSize != int64(output.Len()) {
				t.Errorf("CalculateSize = %d, written bytes = %d", wantSize, output.Len())
			}
		})
	}
}
