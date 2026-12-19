// Copyright (c) The OpenTofu Authors
// SPDX-License-Identifier: MPL-2.0
// Copyright (c) 2023 HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package getproviders

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/opentofu/opentofu/internal/addrs"
)

func TestSearchLocalDirectory(t *testing.T) {
	tests := []struct {
		Fixture string
		Subdir  string
		Want    map[addrs.Provider]PackageMetaList
	}{
		{
			"symlinks",
			"symlink",
			map[addrs.Provider]PackageMetaList{
				addrs.MustParseProviderSourceString("example.com/foo/bar"): {
					{
						Provider:       addrs.MustParseProviderSourceString("example.com/foo/bar"),
						Version:        MustParseVersion("1.0.0"),
						TargetPlatform: Platform{OS: "linux", Arch: "amd64"},
						Filename:       "terraform-provider-bar_1.0.0_linux_amd64.zip",
						Location:       PackageLocalDir(filepath.FromSlash("testdata/search-local-directory/symlinks/real/example.com/foo/bar/1.0.0/linux_amd64")),
					},
				},
				// This search doesn't find example.net/foo/bar because only
				// the top-level search directory is supported as being a
				// symlink, and so we ignore the example.net symlink to
				// example.com that is one level deeper.
			},
		},
	}

	for _, test := range tests {
		t.Run(test.Fixture, func(t *testing.T) {
			fullDir := filepath.Join("testdata/search-local-directory", test.Fixture, test.Subdir)
			got, err := SearchLocalDirectory(fullDir)
			if err != nil {
				t.Errorf("unexpected error: %s", err)
			}
			want := test.Want

			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("wrong result\n%s", diff)
			}
		})
	}
}

// TestSearchLocalDirectory_packedPrereleaseCase verifies that the case of a
// prerelease version in a packed package filename is preserved, so that a
// version constraint written with the same case as the registry reports
// (for example "= 1.0.0-RC1") can be satisfied by a filesystem mirror.
func TestSearchLocalDirectory_packedPrereleaseCase(t *testing.T) {
	dir := t.TempDir()
	providerDir := filepath.Join(dir, "example.com", "foo", "bar")
	if err := os.MkdirAll(providerDir, 0o755); err != nil {
		t.Fatal(err)
	}
	const filename = "terraform-provider-bar_1.0.0-RC1_linux_amd64.zip"
	if err := os.WriteFile(filepath.Join(providerDir, filename), nil, 0o600); err != nil {
		t.Fatal(err)
	}

	got, err := SearchLocalDirectory(dir)
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}

	provider := addrs.MustParseProviderSourceString("example.com/foo/bar")
	want := map[addrs.Provider]PackageMetaList{
		provider: {
			{
				Provider:       provider,
				Version:        MustParseVersion("1.0.0-RC1"),
				TargetPlatform: Platform{OS: "linux", Arch: "amd64"},
				Filename:       strings.ToLower(filename),
				Location:       PackageLocalArchive(filepath.Join(providerDir, filename)),
			},
		},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("wrong result\n%s", diff)
	}
}
