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
	"slices"
	"strings"
	"testing"

	"github.com/google/go-containerregistry/pkg/crane"
	"github.com/google/go-containerregistry/pkg/registry"
	"github.com/google/go-containerregistry/pkg/v1/empty"
)

func TestCopyOmitDigestTags(t *testing.T) {
	srv := httptest.NewServer(registry.New())
	defer srv.Close()
	host := strings.TrimPrefix(srv.URL, "http://")
	src := host + "/source"
	digestTag := "sha256-" + strings.Repeat("a", 64) + ".sig"
	for _, tag := range []string{"latest", digestTag} {
		if err := crane.Push(empty.Image, src+":"+tag, crane.Insecure); err != nil {
			t.Fatal(err)
		}
	}
	for _, tt := range []struct {
		name  string
		flags []string
		want  []string
	}{
		{"default", []string{"--all-tags"}, []string{"latest", digestTag}},
		{"omit", []string{"--all-tags", "--omit-digest-tags"}, []string{"latest"}},
		{"short", []string{"-a", "-O", "--no-clobber"}, []string{"latest"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dst := host + "/" + tt.name
			if tt.name == "short" {
				if err := crane.Push(empty.Image, dst+":latest", crane.Insecure); err != nil {
					t.Fatal(err)
				}
			}
			options := []crane.Option{crane.Insecure}
			cmd := NewCmdCopy(&options)
			cmd.SetOut(io.Discard)
			cmd.SetErr(io.Discard)
			cmd.SetArgs(append(tt.flags, src, dst))
			if err := cmd.Execute(); err != nil {
				t.Fatal(err)
			}
			got, err := crane.ListTags(dst, crane.Insecure)
			if err != nil {
				t.Fatal(err)
			}
			slices.Sort(got)
			if !slices.Equal(got, tt.want) {
				t.Fatalf("got tags %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCopyOmitDigestTagsRequiresAllTags(t *testing.T) {
	var options []crane.Option
	cmd := NewCmdCopy(&options)
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	cmd.SetArgs([]string{"--omit-digest-tags", "unused", "unused"})
	if err := cmd.Execute(); err == nil || err.Error() != "--omit-digest-tags requires --all-tags" {
		t.Fatalf("got %v, want error requiring --all-tags", err)
	}
}
