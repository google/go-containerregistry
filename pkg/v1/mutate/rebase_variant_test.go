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
	"reflect"
	"testing"

	v1 "github.com/google/go-containerregistry/pkg/v1"
	"github.com/google/go-containerregistry/pkg/v1/mutate"
	"github.com/google/go-containerregistry/pkg/v1/random"
)

func withPlatform(t *testing.T, img v1.Image, os, arch, variant string, features []string) v1.Image {
	t.Helper()
	cf, err := img.ConfigFile()
	if err != nil {
		t.Fatalf("ConfigFile: %v", err)
	}
	cf = cf.DeepCopy()
	cf.OS, cf.Architecture, cf.Variant, cf.OSFeatures = os, arch, variant, features
	out, err := mutate.ConfigFile(img, cf)
	if err != nil {
		t.Fatalf("mutate.ConfigFile: %v", err)
	}
	return out
}

// TestRebasePreservesNewBaseVariant checks that Rebase copies every platform
// field (including variant and os.features) from the new base image.
// See https://github.com/google/go-containerregistry/issues/2570.
func TestRebasePreservesNewBaseVariant(t *testing.T) {
	oldBase, err := random.Image(100, 2)
	if err != nil {
		t.Fatalf("random.Image (oldBase): %v", err)
	}
	oldBase = withPlatform(t, oldBase, "linux", "arm", "v6", []string{"feat-old"})
	orig, err := mutate.AppendLayers(oldBase)
	if err != nil {
		t.Fatalf("AppendLayers: %v", err)
	}
	newBase, err := random.Image(100, 3)
	if err != nil {
		t.Fatalf("random.Image (newBase): %v", err)
	}
	newBase = withPlatform(t, newBase, "linux", "arm", "v7", []string{"feat-new"})

	rebased, err := mutate.Rebase(orig, oldBase, newBase)
	if err != nil {
		t.Fatalf("Rebase: %v", err)
	}
	cf, err := rebased.ConfigFile()
	if err != nil {
		t.Fatalf("ConfigFile: %v", err)
	}
	if cf.OS != "linux" || cf.Architecture != "arm" {
		t.Errorf("os/arch = %s/%s, want linux/arm", cf.OS, cf.Architecture)
	}
	if cf.Variant != "v7" {
		t.Errorf("variant = %q, want %q (from new base)", cf.Variant, "v7")
	}
	if !reflect.DeepEqual(cf.OSFeatures, []string{"feat-new"}) {
		t.Errorf("os.features = %v, want %v (from new base)", cf.OSFeatures, []string{"feat-new"})
	}
}
