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

package cmd

import (
	"io"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-containerregistry/pkg/crane"
	"github.com/google/go-containerregistry/pkg/registry"
	"github.com/google/go-containerregistry/pkg/v1/types"
)

func TestAppendEmptyOCIBase(t *testing.T) {
	s := httptest.NewServer(registry.New())
	defer s.Close()
	ref := strings.TrimPrefix(s.URL, "http://") + "/test/append:latest"

	var options []crane.Option
	cmd := NewCmdAppend(&options)
	cmd.SetArgs([]string{"--oci-empty-base", "-t", ref})
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	if err := cmd.Execute(); err != nil {
		t.Fatalf("append with an empty OCI base: %v", err)
	}

	img, err := crane.Pull(ref)
	if err != nil {
		t.Fatalf("crane.Pull: %v", err)
	}
	m, err := img.Manifest()
	if err != nil {
		t.Fatalf("Manifest: %v", err)
	}
	if m.MediaType != types.OCIManifestSchema1 {
		t.Errorf("manifest media type = %q, want %q", m.MediaType, types.OCIManifestSchema1)
	}
	if m.Config.MediaType != types.OCIConfigJSON {
		t.Errorf("config media type = %q, want %q", m.Config.MediaType, types.OCIConfigJSON)
	}
	if len(m.Layers) != 0 {
		t.Errorf("got %d layers, want 0", len(m.Layers))
	}
}

func TestAppendRequiresLayer(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
	}{
		{name: "default"},
		{name: "OCI empty base disabled", args: []string{"--oci-empty-base=false"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var options []crane.Option
			cmd := NewCmdAppend(&options)
			args := []string{"-t", "example.com/test/append:latest", "-o", filepath.Join(t.TempDir(), "image.tar")}
			cmd.SetArgs(append(args, tc.args...))
			cmd.SetOut(io.Discard)
			cmd.SetErr(io.Discard)
			err := cmd.Execute()
			if err == nil || !strings.Contains(err.Error(), "required flag(s) \"new_layer\" not set") {
				t.Errorf("append without a new layer = %v, want required new_layer error", err)
			}
		})
	}
}
