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
	"encoding/json"
	"io"
	"log"
	"os"
	"path/filepath"
	"testing"
)

// readAuths returns the keys of the "auths" map of the docker config in dir.
func readAuths(t *testing.T, dir string) map[string]struct{} {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cf struct {
		Auths map[string]struct{} `json:"auths"`
	}
	if err := json.Unmarshal(b, &cf); err != nil {
		t.Fatal(err)
	}
	return cf.Auths
}

func TestAuthLoginLogoutServerArg(t *testing.T) {
	log.SetOutput(io.Discard)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })

	const ecr = "123456789.ecr.us-east-1.amazonaws.com"

	for _, tc := range []struct {
		arg     string
		want    string // expected registry key; empty if an error is expected.
		wantErr bool
	}{
		{arg: ecr, want: ecr},
		{arg: ecr + "/my_repository", want: ecr},
		{arg: ecr + "/my_repository/nested/path", want: ecr},
		{arg: ecr + "/", want: ecr},
		{arg: "localhost:5000/foo", want: "localhost:5000"},
		// Schemes and malformed registries must still be rejected.
		{arg: "https://" + ecr, wantErr: true},
		{arg: "http://" + ecr + "/my_repository", wantErr: true},
		{arg: "/my_repository", wantErr: true},
		{arg: "bad registry/my_repository", wantErr: true},
	} {
		t.Run(tc.arg, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("DOCKER_CONFIG", dir)

			login := NewCmdAuthLogin("crane")
			login.SetArgs([]string{tc.arg, "-u", "AWS", "-p", "hunter2"})
			login.SilenceUsage, login.SilenceErrors = true, true
			err := login.Execute()
			if tc.wantErr {
				if err == nil {
					t.Fatalf("login %q: expected error, got nil", tc.arg)
				}
				return
			}
			if err != nil {
				t.Fatalf("login %q: %v", tc.arg, err)
			}
			auths := readAuths(t, dir)
			if _, ok := auths[tc.want]; !ok || len(auths) != 1 {
				t.Fatalf("login %q: got auths %v, want only %q", tc.arg, auths, tc.want)
			}

			logout := NewCmdAuthLogout("crane")
			logout.SetArgs([]string{tc.arg})
			logout.SilenceUsage, logout.SilenceErrors = true, true
			if err := logout.Execute(); err != nil {
				t.Fatalf("logout %q: %v", tc.arg, err)
			}
			if auths := readAuths(t, dir); len(auths) != 0 {
				t.Fatalf("logout %q: credentials remain: %v", tc.arg, auths)
			}
		})
	}
}
