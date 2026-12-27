/*
Copyright The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestResolveRestriction(t *testing.T) {
	tests := []struct {
		name       string
		config     string
		violations []string
	}{
		{
			name:   "allowed repos",
			config: `{teams: {parent: {repos: {allowed: admin}, teams: {child: {repos: {allowed: write}}}}}}`,
		},
		{
			name:       "top-level team",
			config:     `{teams: {parent: {repos: {other: admin}}}}`,
			violations: []string{`repo "other" for team "parent"`},
		},
		{
			name:       "nested team",
			config:     `{teams: {parent: {teams: {child: {repos: {other: admin}}}}}}`,
			violations: []string{`repo "other" for team "child"`},
		},
		{
			name:       "every violation is reported",
			config:     `{teams: {a: {repos: {other: admin}}, b: {repos: {another: admin}}}}`,
			violations: []string{`repo "other" for team "a"`, `repo "another" for team "b"`},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "teams.yaml")
			if err := os.WriteFile(path, []byte(tc.config), 0o600); err != nil {
				t.Fatal(err)
			}
			restrictions, err := compileRegexps([]Restriction{{Path: path, AllowedRepos: []string{"^allowed$"}}})
			if err != nil {
				t.Fatal(err)
			}

			err = resolveRestriction(restrictions, path)
			if got, want := errors.Is(err, errRestrictionViolation), len(tc.violations) > 0; got != want {
				t.Fatalf("violation = %v, want %v (err: %v)", got, want, err)
			}
			for _, v := range tc.violations {
				if !strings.Contains(err.Error(), v) {
					t.Errorf("error %q doesn't contain %q", err, v)
				}
			}
		})
	}
}
