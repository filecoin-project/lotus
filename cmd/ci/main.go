package main

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"

	log "github.com/sirupsen/logrus"
	"github.com/urfave/cli/v2"
)

type TestGroupExecutionContext struct {
	Name   string   `json:"name"`
	Runner []string `json:"runner"`
	RunsOn string   `json:"runs_on,omitempty"`
}

type Runner struct {
	// Labels select the runner outside the public Lotus RunsOn workflow.
	labels []string
	runsOn string
}

func (r Runner) withRunsOn(config Runner) Runner {
	r.runsOn = config.runsOn
	return r
}

var (
	linux_x64_5xlarge = Runner{
		labels: []string{"self-hosted", "linux", "x64", "5xlarge"},
		runsOn: "cpu=16/ram=32/family=c6a+c7a/image=ubuntu24-full-x64/volume=128gb:gp3",
	}
	linux_x64_4xlarge = Runner{
		labels: []string{"self-hosted", "linux", "x64", "4xlarge"},
		runsOn: "cpu=16/ram=32/family=c6a+c7a/image=ubuntu24-full-x64/volume=64gb:gp3",
	}
	linux_x64_2xlarge = Runner{
		labels: []string{"self-hosted", "linux", "x64", "2xlarge"},
		runsOn: "cpu=8/ram=16/family=c6a+c7a/image=ubuntu24-full-x64/volume=64gb:gp3",
	}
	linux_x64_xlarge = Runner{
		labels: []string{"self-hosted", "linux", "x64", "xlarge"},
		runsOn: "cpu=4/ram=8/family=c6a+c7a/image=ubuntu24-full-x64/volume=64gb:gp3",
	}
	linux_arm64_2xlarge = Runner{
		labels: []string{"self-hosted", "linux", "arm64", "2xlarge"},
		runsOn: "cpu=8/ram=16/family=c7g+c8g/image=ubuntu24-full-arm64/volume=64gb:gp3",
	}
	linux_arm64_xlarge = Runner{
		labels: []string{"self-hosted", "linux", "arm64", "xlarge"},
		runsOn: "cpu=4/ram=8/family=c7g+c8g/image=ubuntu24-full-arm64/volume=64gb:gp3",
	}
	linux_x64   = Runner{labels: []string{"ubuntu-latest"}}
	linux_arm64 = Runner{labels: []string{"ubuntu-24.04-arm"}}
)

type TestGroupMetadata struct {
	Packages          []string `json:"packages"`
	NeedsParameters   bool     `json:"needs_parameters"`
	SkipConformance   bool     `json:"skip_conformance"`
	TestRustProofLogs bool     `json:"test_rust_proof_logs"`
	Format            string   `json:"format"`
	GoTestFlags       string   `json:"go_test_flags"`
}

func main() {
	app := &cli.App{
		Name:  "ci",
		Usage: "Lotus CI tool",
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:  "json",
				Usage: "Format output as JSON",
			},
		},
		Before: func(c *cli.Context) error {
			if c.Bool("json") {
				log.SetFormatter(&log.JSONFormatter{})
			} else {
				log.SetFormatter(&log.TextFormatter{
					TimestampFormat: "2006-01-02 15:04:05",
					FullTimestamp:   true,
				})
			}
			log.SetOutput(os.Stdout)
			return nil
		},
		Commands: []*cli.Command{
			{
				Name:  "list-test-group-execution-contexts",
				Usage: "List all test group execution contexts",
				Flags: []cli.Flag{
					&cli.BoolFlag{
						Name:  "very-expensive-tests-run",
						Usage: "Whether to only include the groups with very expensive tests",
					},
				},
				Action: func(c *cli.Context) error {
					integrationTestGroups, err := getIntegrationTestGroups()
					if err != nil {
						return err
					}
					unitTestGroups := getUnitTestGroups()
					otherTestGroups := getOtherTestGroups()
					groups := append(append(integrationTestGroups, unitTestGroups...), otherTestGroups...)
					if c.Bool("very-expensive-tests-run") {
						var filteredGroups []TestGroupExecutionContext
						for _, group := range groups {
							if getHasVeryExpensiveTests(group.Name) {
								filteredGroups = append(filteredGroups, group)
							}
						}
						groups = filteredGroups
					}
					b, err := json.MarshalIndent(groups, "", "  ")
					if err != nil {
						log.Fatal(err)
					}
					log.Info(string(b))
					return nil
				},
			},
			{
				Name:  "get-test-group-metadata",
				Usage: "Get the metadata for a test group",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:     "name",
						Usage:    "Name of the test group",
						Required: true,
					},
				},
				Action: func(c *cli.Context) error {
					testGroupName := c.String("name")
					metadata := getTestGroupMetadata(testGroupName)
					b, err := json.MarshalIndent(metadata, "", "  ")
					if err != nil {
						log.Fatal(err)
					}
					log.Info(string(b))
					return nil
				},
			},
		},
	}

	if err := app.Run(os.Args); err != nil {
		log.Fatal(err)
	}
}

func getIntegrationTestGroups() ([]TestGroupExecutionContext, error) {
	groups := []TestGroupExecutionContext{}

	// Only files directly under itests are integration tests, one group per
	// file. Subdirectories such as itests/kit hold ordinary Go packages whose
	// tests run with the unit groups.
	entries, err := os.ReadDir("itests")
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), "_test.go") {
			testGroupName := strings.Join([]string{"itest", strings.TrimSuffix(entry.Name(), "_test.go")}, "-")
			groups = append(groups, getTestGroups(testGroupName)...)
		}
	}

	return groups, nil
}

func getUnitTestGroups() []TestGroupExecutionContext {
	groups := []TestGroupExecutionContext{}

	for _, value := range []string{"cli", "node", "rest", "storage"} {
		groups = append(groups, getTestGroups("unit-"+value)...)
	}

	return groups
}

func getOtherTestGroups() []TestGroupExecutionContext {
	groups := []TestGroupExecutionContext{}

	for _, value := range []string{"conformance", "multicore-sdr"} {
		groups = append(groups, getTestGroups(value)...)
	}

	return groups
}

func getTestGroups(testGroupName string) []TestGroupExecutionContext {
	runners := getRunners(testGroupName)

	groups := []TestGroupExecutionContext{}

	for _, runner := range runners {
		groups = append(groups, TestGroupExecutionContext{
			Name:   testGroupName,
			Runner: runner.labels,
			RunsOn: runner.runsOn,
		})
	}

	return groups
}

func getRunners(testGroupName string) []Runner {
	if os.Getenv("GITHUB_REPOSITORY_OWNER") != "filecoin-project" {
		return []Runner{linux_x64}
	}

	testGroupNameToRunners := map[string][]Runner{
		"itest-cli":                      {linux_x64_xlarge},
		"itest-daily_fees":               {linux_x64_xlarge},
		"itest-deals_invalid_utf8_label": {linux_x64_xlarge},
		"itest-decode_params":            {linux_x64_xlarge},
		"itest-dup_mpool_messages":       {linux_x64_xlarge},
		"itest-eth_account_abstraction":  {linux_x64_xlarge},
		"itest-eth_api":                  {linux_x64_xlarge},
		"itest-eth_balance":              {linux_x64_xlarge},
		"itest-eth_bytecode":             {linux_x64_xlarge},
		"itest-eth_config":               {linux_x64_xlarge},
		"itest-eth_conformance":          {linux_x64_xlarge},
		"itest-eth_deploy":               {linux_x64_xlarge},
		"itest-eth_fee_history":          {linux_x64_xlarge},
		"itest-eth_transactions":         {linux_x64_xlarge},
		"itest-fevm_address":             {linux_x64_xlarge},
		"itest-fevm_bundle_canary":       {linux_x64_xlarge},
		"itest-fevm_events":              {linux_x64_xlarge},
		"itest-gateway":                  {linux_x64_2xlarge},
		"itest-get_messages_in_ts":       {linux_x64_xlarge},
		"itest-lite_migration":           {linux_x64_xlarge},
		"itest-lookup_robust_address":    {linux_x64_xlarge},
		"itest-manual_onboarding":        {linux_x64_4xlarge.withRunsOn(linux_x64_2xlarge)},
		"itest-mempool":                  {linux_x64_xlarge},
		"itest-mpool_msg_uuid":           {linux_x64_xlarge},
		"itest-mpool_push_with_uuid":     {linux_x64_xlarge},
		"itest-msgindex":                 {linux_x64_xlarge},
		"itest-multisig":                 {linux_x64_xlarge},
		"itest-net":                      {linux_x64_xlarge},
		"itest-niporep_manual":           {linux_x64_5xlarge},
		"itest-nonce":                    {linux_x64_xlarge},
		"itest-path_detach_redeclare":    {linux_x64_xlarge},
		"itest-sector_import_full":       {linux_x64_2xlarge},
		"itest-sector_import_simple":     {linux_x64_2xlarge},
		"itest-sector_miner_collateral":  {linux_x64_xlarge},
		"itest-sector_numassign":         {linux_x64_xlarge},
		"itest-sector_pledge":            {linux_x64_4xlarge},
		"itest-self_sent_txn":            {linux_x64_xlarge},
		"itest-simulation":               {linux_x64_xlarge},
		"itest-solstice_fault_recover":   {linux_x64_2xlarge},
		"itest-solstice_miner":           {linux_x64_2xlarge},
		"itest-solstice_miner_fees":      {linux_x64_2xlarge.withRunsOn(linux_x64_xlarge)},
		"itest-solstice_reward":          {linux_x64_2xlarge},
		"itest-wdpost":                   {linux_x64_2xlarge},
		"itest-wdpost_config":            {linux_x64_2xlarge},
		"itest-worker":                   {linux_x64_4xlarge.withRunsOn(linux_x64_2xlarge)},
		"multicore-sdr":                  {linux_x64_xlarge},
		"unit-cli":                       {linux_x64, linux_arm64},
		"unit-node":                      {linux_x64_xlarge, linux_arm64_xlarge},
		"unit-rest":                      {linux_x64, linux_arm64},
		"unit-storage":                   {linux_x64_2xlarge, linux_arm64_2xlarge},
	}

	if runners, ok := testGroupNameToRunners[testGroupName]; ok {
		return runners
	}

	return []Runner{linux_x64}
}

func getHasVeryExpensiveTests(testGroupName string) bool {
	testGroupNames := []string{
		"itest-niporep_manual",
	}
	return slices.Contains(testGroupNames, testGroupName)
}

func getTestGroupMetadata(testGroupName string) TestGroupMetadata {
	packages := getPackages(testGroupName)
	needsParameters := getNeedsParameters(testGroupName)
	skipConformance := getSkipConformance(testGroupName)
	testRustProofLogs := getTestRustProofLogs(testGroupName)
	format := getFormat()
	goTestFlags := getGoTestFlags(testGroupName)

	return TestGroupMetadata{
		Packages:          packages,
		NeedsParameters:   needsParameters,
		SkipConformance:   skipConformance,
		TestRustProofLogs: testRustProofLogs,
		Format:            format,
		GoTestFlags:       goTestFlags,
	}
}

func getPackages(testGroupName string) []string {
	if strings.HasPrefix(testGroupName, "itest-") {
		return []string{createPackagePath("itests", strings.Join([]string{strings.TrimPrefix(testGroupName, "itest-"), "test.go"}, "_"))}
	}

	// Keep the non-itest groups in sync with the Makefile's unittests target:
	// go list ./... excluding the itests package itself. unit-rest is the catch-all bucket for
	// packages that do not have a more specific CI group. The one deliberate exception is
	// cmd/release, which the Release Tool Test workflow tests on its own.
	testGroupNameToPackages := map[string][]string{
		"multicore-sdr": {createPackagePath("storage", "sealer", "ffiwrapper")},
		"conformance":   {createPackagePath("conformance")},
		"unit-cli": append([]string{
			createPackagePath("cli", "..."),
			createPackagePath("api", "..."),
		}, getCmdPackages()...),
		"unit-storage": {
			createPackagePath("storage", "..."),
			createPackagePath("extern", "..."),
		},
		"unit-node": {
			createPackagePath("node", "..."),
		},
		"unit-rest": {
			createPackagePath("blockstore", "..."),
			createPackagePath("build", "..."),
			createPackagePath("chain", "..."),
			createPackagePath("conformance", "..."),
			createPackagePath("gen", "..."),
			createPackagePath("genesis", "..."),
			createPackagePath("gateway", "..."),
			createPackagePath("itests", "kit", "..."),
			createPackagePath("journal", "..."),
			createPackagePath("lib", "..."),
			createPackagePath("metrics", "..."),
			createPackagePath("miner", "..."),
			createPackagePath("paychmgr", "..."),
			createPackagePath("scripts", "..."),
			createPackagePath("system", "..."),
			createPackagePath("tools", "..."),
		},
	}

	return testGroupNameToPackages[testGroupName]
}

// getCmdPackages returns a package pattern for each directory under cmd except cmd/release,
// whose tests run in the Release Tool Test workflow (.github/workflows/release-tool-test.yml) instead.
func getCmdPackages() []string {
	entries, err := os.ReadDir("cmd")
	if err != nil {
		// Fall back to every command rather than silently dropping coverage.
		return []string{createPackagePath("cmd", "...")}
	}
	var packages []string
	for _, entry := range entries {
		if entry.IsDir() && entry.Name() != "release" {
			packages = append(packages, createPackagePath("cmd", entry.Name(), "..."))
		}
	}
	return packages
}

func getNeedsParameters(testGroupName string) bool {
	if testGroupCallsFunction(testGroupName, "RealProofs") {
		return true
	}

	testGroupNames := []string{
		"conformance",
		"multicore-sdr",
		"unit-storage",
	}
	return slices.Contains(testGroupNames, testGroupName)
}

func testGroupCallsFunction(testGroupName string, name string) bool {
	for _, packagePath := range getPackages(testGroupName) {
		if pathCallsFunction(packagePath, name) {
			return true
		}
	}
	return false
}

func pathCallsFunction(packagePath string, name string) bool {
	if strings.HasSuffix(packagePath, string(os.PathSeparator)+"...") {
		return dirCallsFunction(strings.TrimSuffix(packagePath, string(os.PathSeparator)+"..."), name, true)
	}

	info, err := os.Stat(packagePath)
	if err != nil {
		log.WithError(err).WithField("path", packagePath).Warn("failed to scan test path for proof mode")
		return false
	}
	if !info.IsDir() {
		return fileCallsFunction(packagePath, name)
	}
	return dirCallsFunction(packagePath, name, false)
}

func dirCallsFunction(dir string, name string, recursive bool) bool {
	found := false
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			if path != dir && !recursive {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(info.Name(), "_test.go") && fileCallsFunction(path, name) {
			found = true
		}
		return nil
	})
	if err != nil {
		log.WithError(err).WithField("dir", dir).Warn("failed to scan test directory for proof mode")
	}
	return found
}

func fileCallsFunction(filename string, name string) bool {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filename, nil, 0)
	if err != nil {
		log.WithError(err).WithField("file", filename).Warn("failed to scan test file for proof mode")
		return false
	}

	found := false
	ast.Inspect(file, func(n ast.Node) bool {
		if found {
			return false
		}
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		switch fn := call.Fun.(type) {
		case *ast.Ident:
			found = fn.Name == name
		case *ast.SelectorExpr:
			found = fn.Sel.Name == name
		}
		return !found
	})
	return found
}

func getSkipConformance(testGroupName string) bool {
	testGroupNames := []string{
		"conformance",
	}
	return !slices.Contains(testGroupNames, testGroupName)
}

func getTestRustProofLogs(testGroupName string) bool {
	testGroupNames := []string{
		"multicore-sdr",
	}
	return slices.Contains(testGroupNames, testGroupName)
}

func getFormat() string {
	return "standard-verbose"
}

func getGoTestFlags(testGroupName string) string {
	testGroupNameToFlags := map[string]string{
		"multicore-sdr": "-run=TestMulticoreSDR",
		"conformance":   "-run=TestConformance",
	}
	if flag, ok := testGroupNameToFlags[testGroupName]; ok {
		return flag
	}
	return ""
}

func createPackagePath(pathParts ...string) string {
	return strings.Join(append([]string{"."}, pathParts...), string(os.PathSeparator))
}
