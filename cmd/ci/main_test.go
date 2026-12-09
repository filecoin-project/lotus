package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestRunsOnRunnerSelection(t *testing.T) {
	// An empty expected image denotes a GitHub-hosted runner.
	const githubHosted = ""

	for _, tc := range []struct {
		name   string
		owner  string
		group  string
		images []string
	}{
		{name: "upstream storage", owner: "filecoin-project", group: "unit-storage", images: []string{"ubuntu24-full-x64", "ubuntu24-full-arm64"}},
		{name: "upstream proofs", owner: "filecoin-project", group: "itest-niporep_manual", images: []string{"ubuntu24-full-x64"}},
		{name: "upstream GitHub-hosted", owner: "filecoin-project", group: "unit-rest", images: []string{githubHosted, githubHosted}},
		{name: "fork GitHub-hosted", owner: "example-fork", group: "unit-storage", images: []string{githubHosted}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("GITHUB_REPOSITORY_OWNER", tc.owner)
			groups := getTestGroups(tc.group)
			if len(groups) != len(tc.images) {
				t.Fatalf("%s: got %d jobs, want %d", tc.group, len(groups), len(tc.images))
			}
			for i, image := range tc.images {
				if !slices.Contains(groups[i].Runner, "runs-on") {
					if image != githubHosted || groups[i].RunsOn != "" {
						t.Errorf("%s: unexpected GitHub-hosted job %+v, want RunsOn image %q", tc.group, groups[i], image)
					}
					continue
				}
				labels := strings.Split(groups[i].RunsOn, "/")
				if image == githubHosted || !slices.Contains(labels, "image="+image) {
					t.Errorf("%s: got RunsOn job %+v, want image %q", tc.group, groups[i], image)
				}
				if !slices.Contains(labels, "spot=false") {
					t.Errorf("%s: got RunsOn job %+v, want on-demand (spot=false)", tc.group, groups[i])
				}
			}
		})
	}
}

func TestFileCallsFunction(t *testing.T) {
	dir := t.TempDir()

	commentOnly := filepath.Join(dir, "comment_only_test.go")
	if err := os.WriteFile(commentOnly, []byte(`package main

// kit.RealProofs()
func TestCommentOnly(t *testing.T) {}
`), 0644); err != nil {
		t.Fatal(err)
	}
	if fileCallsFunction(commentOnly, "RealProofs") {
		t.Fatal("comment-only RealProofs marker should not match")
	}

	withCall := filepath.Join(dir, "with_call_test.go")
	if err := os.WriteFile(withCall, []byte(`package main

func TestWithCall(t *testing.T) {
	_ = kit.RealProofs()
}
`), 0644); err != nil {
		t.Fatal(err)
	}
	if !fileCallsFunction(withCall, "RealProofs") {
		t.Fatal("RealProofs call should match")
	}
}

func TestGetNeedsParametersScansTestFiles(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(filepath.Join(wd, "..", ".."))

	for _, tc := range []struct {
		name string
		want bool
	}{
		{name: "itest-api", want: true},
		{name: "itest-api_v2", want: false},
		{name: "itest-direct_data_onboard", want: true},
		{name: "itest-solstice_miner", want: false},
		{name: "unit-cli", want: false},
		{name: "unit-storage", want: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := getNeedsParameters(tc.name); got != tc.want {
				t.Fatalf("getNeedsParameters(%q) = %t, want %t", tc.name, got, tc.want)
			}
		})
	}
}

func TestUnitCLIExcludesReleaseTool(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(filepath.Join(wd, "..", ".."))

	packages := getPackages("unit-cli")
	release := createPackagePath("cmd", "release", "...")
	lotus := createPackagePath("cmd", "lotus", "...")
	if slices.Contains(packages, release) || slices.Contains(packages, createPackagePath("cmd", "...")) {
		t.Fatalf("unit-cli packages %v should not include %s; the Release Tool Test workflow tests it", packages, release)
	}
	if !slices.Contains(packages, lotus) {
		t.Fatalf("unit-cli packages %v should include %s", packages, lotus)
	}
}
