// Copyright 2026 Google LLC All Rights Reserved.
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

package mutate_test

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	v1 "github.com/google/go-containerregistry/pkg/v1"
	"github.com/google/go-containerregistry/pkg/v1/mutate"
	"github.com/google/go-containerregistry/pkg/v1/random"
	"github.com/google/go-containerregistry/pkg/v1/types"
)

func TestLaterMutationsKeepSubject(t *testing.T) {
	subject := v1.Descriptor{
		MediaType: types.OCIManifestSchema1,
		Size:      7,
		Digest:    v1.Hash{Algorithm: "sha256", Hex: strings.Repeat("a", 64)},
	}
	anns := map[string]string{"foo": "bar"}

	img, err := random.Image(10, 1)
	if err != nil {
		t.Fatal(err)
	}
	idx, err := random.Index(10, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	layer, err := random.Layer(10, types.OCILayer)
	if err != nil {
		t.Fatal(err)
	}

	imgWithSubject := mutate.Subject(img, subject).(v1.Image)
	idxWithSubject := mutate.Subject(idx, subject).(v1.ImageIndex)

	appended, err := mutate.AppendLayers(imgWithSubject, layer)
	if err != nil {
		t.Fatal(err)
	}

	imageSubject := func(i v1.Image) func() (*v1.Descriptor, error) {
		return func() (*v1.Descriptor, error) {
			m, err := i.Manifest()
			if err != nil {
				return nil, err
			}
			return m.Subject, nil
		}
	}
	indexSubject := func(i v1.ImageIndex) func() (*v1.Descriptor, error) {
		return func() (*v1.Descriptor, error) {
			m, err := i.IndexManifest()
			if err != nil {
				return nil, err
			}
			return m.Subject, nil
		}
	}

	replacement := subject
	replacement.Size = 8

	for _, tc := range []struct {
		name string
		got  func() (*v1.Descriptor, error)
		want v1.Descriptor
	}{
		{"image AppendLayers", imageSubject(appended), subject},
		{"image Annotations", imageSubject(mutate.Annotations(imgWithSubject, anns).(v1.Image)), subject},
		{"image MediaType", imageSubject(mutate.MediaType(imgWithSubject, types.OCIManifestSchema1)), subject},
		{"image Subject replaces", imageSubject(mutate.Subject(imgWithSubject, replacement).(v1.Image)), replacement},
		{"index AppendManifests", indexSubject(mutate.AppendManifests(idxWithSubject, mutate.IndexAddendum{Add: img})), subject},
		{"index Annotations", indexSubject(mutate.Annotations(idxWithSubject, anns).(v1.ImageIndex)), subject},
		{"index IndexMediaType", indexSubject(mutate.IndexMediaType(idxWithSubject, types.OCIImageIndex)), subject},
		{"index Subject replaces", indexSubject(mutate.Subject(idxWithSubject, replacement).(v1.ImageIndex)), replacement},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.got()
			if err != nil {
				t.Fatal(err)
			}
			if got == nil {
				t.Fatal("subject was dropped")
			}
			if diff := cmp.Diff(tc.want, *got); diff != "" {
				t.Errorf("subject (-want +got):\n%s", diff)
			}
		})
	}
}
