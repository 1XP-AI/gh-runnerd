package tooling

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

const (
	g01TerminalHeavyRegex          = `^TestPairedTerminal(FinalResultCapacity|PendingChildCapacity|EligibilityUsesFreshExactFacts|CapturedAcknowledgementCancellation|MissingAcknowledgementsAndPostchecks)$`
	g01TerminalRemainderSkipRegex  = `^TestPairedTerminal(FinalResultCapacity|PendingChildCapacity|EligibilityUsesFreshExactFacts|CapturedAcknowledgementCancellation|MissingAcknowledgementsAndPostchecks|Actual(Controller|Worker)SyncFailures|PostIntent(JournalIdentity|AuthorityBoundaries)|ClosedReplayActualFile|WorkerReceiptSurvivesControllerWriteFailure|FixtureStorageFailure)$`
	g01TerminalStorageRegex        = `^TestPairedTerminal(Actual(Controller|Worker)SyncFailures|PostIntent(JournalIdentity|AuthorityBoundaries)|ClosedReplayActualFile|WorkerReceiptSurvivesControllerWriteFailure|FixtureStorageFailure)$`
	g01StorageJournalRegex         = `^TestPairedTerminalPostIntentJournalIdentity$`
	g01TerminalHeavyInvocation     = "go1.27.4\ttest -race -count=1 -timeout=120s -tags=g01_pair_fixture -run " + g01TerminalHeavyRegex + " ./livecanary"
	g01TerminalRemainderInvocation = "go1.27.4\ttest -race -count=1 -timeout=120s -tags=g01_pair_fixture -run ^TestPairedTerminal -skip " + g01TerminalRemainderSkipRegex + " ./livecanary"
	g01StorageJournalInvocation    = "go1.27.4\ttest -race -count=1 -timeout=120s -tags=g01_pair_fixture -run " + g01StorageJournalRegex + " ./livecanary"
	g01TerminalStorageInvocation   = "go1.27.4\ttest -race -count=1 -timeout=120s -tags=g01_pair_fixture -run " + g01TerminalStorageRegex + " -skip " + g01StorageJournalRegex + " ./livecanary"
	g01LegacyStorageInvocation     = "go1.27.4\ttest -race -count=1 -timeout=120s -tags=g01_pair_fixture -run " + g01TerminalStorageRegex + " ./livecanary"
	g01LegacyTerminalInvocation    = "go1.27.4\ttest -race -count=1 -timeout=120s -tags=g01_pair_fixture -run ^TestPairedTerminal -skip " + g01TerminalStorageRegex + " ./livecanary"
	g01ReplacementInvocation       = "go1.27.4\ttest -race -count=1 -timeout=120s -tags=g01_pair_fixture -run ^TestSessionReplacement ./livecanary"
)

func toolingFile(t *testing.T, root, name, data string, mode os.FileMode) {
	t.Helper()
	path := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(data), mode); err != nil {
		t.Fatal(err)
	}
}

func toolingRun(t *testing.T, root string, extra []string, args ...string) (string, error) {
	return toolingRunWithTimeout(t, 45*time.Second, root, extra, args...)
}

func toolingRunWithTimeout(t *testing.T, timeout time.Duration, root string, extra []string, args ...string) (string, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.WaitDelay = 2 * time.Second
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}
		err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		if errors.Is(err, syscall.ESRCH) {
			return nil
		}
		return err
	}
	cmd.Dir = root
	env := make([]string, 0, len(os.Environ())+3+len(extra))
	for _, entry := range os.Environ() {
		if strings.HasPrefix(entry, "FAST_MODULE=") || strings.HasPrefix(entry, "FAST_PACKAGE=") || strings.HasPrefix(entry, "FAST_TEST=") {
			continue
		}
		env = append(env, entry)
	}
	cmd.Env = append(env, "GOTOOLCHAIN=go1.27.4", "GOFLAGS=", "GOWORK=off")
	cmd.Env = append(cmd.Env, extra...)
	data, err := cmd.CombinedOutput()
	if ctxErr := ctx.Err(); ctxErr != nil {
		return string(data), errors.Join(ctxErr, err)
	}
	return string(data), err
}

func TestToolingRunDeadlineKillsOwnedProcessGroup(t *testing.T) {
	started := time.Now()
	_, err := toolingRunWithTimeout(t, 50*time.Millisecond, t.TempDir(), nil, "bash", "-c", "sleep 1 & wait")
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("tooling command error = %v; want context deadline exceeded", err)
	}
	if elapsed := time.Since(started); elapsed >= 750*time.Millisecond {
		t.Fatalf("tooling command waited %s for a descendant holding output pipes", elapsed)
	}
}

func toolingGoWrapper(t *testing.T, root string) (string, string, string) {
	t.Helper()
	realGo, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	logPath := filepath.Join(root, "go-wrapper.log")
	wrapperPath := filepath.Join(root, "logging-go")
	toolingFile(t, root, "logging-go", `#!/bin/sh
set -eu
if [ "${1:-}" != run ]; then
	export TOOLING_GO_INVOCATION="${GOTOOLCHAIN:-} $*"
	printf '%s\t%s\n' "${GOTOOLCHAIN:-}" "$*" >> "$TOOLING_GO_LOG"
fi
exec "$TOOLING_REAL_GO" "$@"
`, 0700)
	return wrapperPath, logPath, realGo
}

func toolingFixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for _, name := range []string{"Makefile", "go.mod", "LICENSE", "docs/DEPENDENCIES.md", "scripts/check-toolchain.sh", "scripts/check-licenses.sh", "scripts/check-offline-experiments.sh", "scripts/gofmt.sh", "scripts/fuzz-smoke.sh", "scripts/fast-check.sh", "scripts/fast-check-events/main.go"} {
		data, err := os.ReadFile(filepath.Join("..", name))
		if err != nil {
			t.Fatal(err)
		}
		toolingFile(t, root, name, string(data), 0600)
	}
	toolingFile(t, root, "cmd/gh-runnerd/main.go", "package main\n\nfunc main() {}\n", 0600)
	toolingFile(t, root, "scripts/fixture_test.go", "package tooling\n\nimport \"testing\"\n\nfunc TestToolingTaggedPairFixturePartitionsRun(t *testing.T) {}\n", 0600)
	for _, module := range []string{"g01-scaleset", "g02-auth", "r1-credentials"} {
		base := "experiments/" + module
		toolingFile(t, root, base+"/go.mod", "module example.test/"+module+"\n\ngo 1.27.4\n", 0600)
		toolingFile(t, root, base+"/fixture.go", "package fixture\n", 0600)
	}
	toolingFile(t, root, "experiments/g01-scaleset/livecanary/fixture.go", "package livecanary\n\nfunc fixtureValue() string { return \"livecanary-fixture\" }\n", 0600)
	toolingFile(t, root, "experiments/g01-scaleset/livecanary/fixture_test.go", `package livecanary

import "testing"

func TestLivecanaryFixturePositiveControl(t *testing.T) {
	if got := fixtureValue(); got != "livecanary-fixture" {
		t.Fatalf("fixture value = %q", got)
	}
}
`, 0600)
	for _, command := range []string{"g01-live", "g01-worker"} {
		toolingFile(t, root, "experiments/g01-scaleset/cmd/"+command+"/main.go", "package main\n\nfunc main() {}\n", 0600)
	}
	// This fixture tests check orchestration, not vulnerability database access.
	toolingFile(t, root, "scripts/govulncheck.sh", "#!/bin/sh\nexit 0\n", 0600)
	if out, err := toolingRun(t, root, nil, "git", "init", "--quiet"); err != nil {
		t.Fatalf("fixture Git initialization: %s", out)
	}
	return root
}

func TestToolingRootTestPartitions(t *testing.T) {
	const heavy = `^TestToolingTaggedPairFixturePartitionsRun$`
	const owned = `^TestG02OwnedPrepDir`
	const remainderSkip = `^Test(ToolingTaggedPairFixturePartitionsRun$|G02OwnedPrepDir)`
	traces := make(map[string]string)
	for _, target := range []struct {
		name, flags string
		first, last int
	}{
		{"test", "-count=1", 1, 3},
		{"test-race", "-race -count=1", 1, 3},
		{"test-core", "-count=1", 1, 1},
		{"test-fixtures", "-count=1", 2, 3},
		{"test-race-core", "-race -count=1", 1, 1},
		{"test-race-fixtures", "-race -count=1", 2, 3},
	} {
		for failCall := 0; failCall <= target.last-target.first+1; failCall++ {
			t.Run(target.name+"/fail="+strconv.Itoa(failCall), func(t *testing.T) {
				root := t.TempDir()
				makefile, err := os.ReadFile("../Makefile")
				if err != nil {
					t.Fatal(err)
				}
				toolingFile(t, root, "Makefile", string(makefile), 0600)
				// Record actual make execution without running the inherited suites.
				// The spaced path also checks that all recipes honor the GO override.
				toolingFile(t, root, "recording go", `#!/bin/sh
set -eu
printf '%s\t%s\t%s\n' "$GOTOOLCHAIN" "$GOFLAGS" "$*" >> "$TOOLING_GO_LOG"
ordinal=0
if [ -f "$TOOLING_GO_LOG.count" ]; then read -r ordinal < "$TOOLING_GO_LOG.count"; fi
ordinal=$((ordinal + 1))
printf '%s\n' "$ordinal" > "$TOOLING_GO_LOG.count"
if [ "$ordinal" = "$TOOLING_FAIL_CALL" ]; then exit 23; fi
printf 'done\n' >> "$TOOLING_GO_LOG"
`, 0700)
				logPath := filepath.Join(root, "calls.log")
				out, err := toolingRun(t, root, []string{
					"TOOLING_GO_LOG=" + logPath,
					"TOOLING_FAIL_CALL=" + strconv.Itoa(failCall),
					"GOTOOLCHAIN=auto",
				}, "make", "-j2", "GO="+filepath.Join(root, "recording go"), "GOFLAGS=-mod=readonly -p=2", target.name)
				if failCall == 0 && err != nil {
					t.Fatalf("partitioned make failed: %v\n%s", err, out)
				}
				if failCall != 0 && (err == nil || !strings.Contains(out, "Error 23")) {
					t.Fatalf("partition failure was not propagated: %v\n%s", err, out)
				}
				var want string
				for i, selection := range []string{
					"-skip " + remainderSkip + " ./...",
					"-run " + owned + " ./scripts",
					"-run " + heavy + " ./scripts",
				} {
					if i+1 < target.first || i+1 > target.last {
						continue
					}
					want += "go1.27.4\t-mod=readonly -p=2\ttest " + target.flags + " " + selection + "\n"
					if failCall == i+2-target.first {
						break
					}
					want += "done\n"
				}
				got, err := os.ReadFile(logPath)
				if err != nil || string(got) != want {
					t.Fatalf("root partitions: err=%v\ngot  %q\nwant %q\nmake output: %s", err, got, want, out)
				}
				if failCall != 0 {
					return
				}
				traces[target.name] = string(got)
				t.Logf("%s trace:\n%s", target.name, got)
				if target.first != 1 || target.last != 3 {
					return
				}
				// Evaluate the actual selectors received by Go, after Make's dollar
				// expansion, so a future name cannot fall into a gap or run twice.
				var selectors []struct {
					run, skip *regexp.Regexp
					pkg       string
				}
				for _, line := range strings.Split(strings.TrimSpace(string(got)), "\n") {
					if line == "done" {
						continue
					}
					selection := struct {
						run, skip *regexp.Regexp
						pkg       string
					}{regexp.MustCompile(""), regexp.MustCompile("a^"), ""}
					args := strings.Fields(strings.Split(line, "\t")[2])
					selection.pkg = args[len(args)-1]
					for i, arg := range args {
						switch arg {
						case "-run":
							selection.run = regexp.MustCompile(args[i+1])
						case "-skip":
							selection.skip = regexp.MustCompile(args[i+1])
						}
					}
					selectors = append(selectors, selection)
				}
				cases := []struct {
					name  string
					stage int
					pkg   string
				}{
					{"TestToolingRootTestPartitions", 1, "./scripts"},
					{"TestG02OwnedPrepCleanupContract", 1, "./scripts"},
					{"TestFutureUnrelated", 1, "./scripts"},
					{"ExampleFuture", 1, "./scripts"},
					{"FuzzFuture", 1, "./scripts"},
					{"TestToolingTaggedPairFixturePartitionsRunExtension", 1, "./scripts"},
					{"TestG02OwnedPrepDirRemovedAfterPrepFailure", 2, "./scripts"},
					{"TestG02OwnedPrepDirRemovedAfterSuccess", 2, "./scripts"},
					{"TestG02OwnedPrepDirRemovedAfterExit91", 2, "./scripts"},
					{"TestG02OwnedPrepDirRemovedAfterSignal", 2, "./scripts"},
					{"TestG02OwnedPrepDirFuture", 2, "./scripts"},
					{"TestToolingTaggedPairFixturePartitionsRun", 3, "./scripts"},
				}
				for _, name := range []string{"TestFutureUnrelated", "ExampleFuture", "FuzzFuture", "TestToolingTaggedPairFixturePartitionsRunExtension", "TestOtherG02OwnedPrepDir"} {
					cases = append(cases, struct {
						name  string
						stage int
						pkg   string
					}{name, 1, "./other"})
				}
				// Include every current root test declaration, without compiling or
				// executing application tests. Reserved names in another package
				// must fail this ownership audit rather than silently disappear.
				err = filepath.WalkDir("..", func(path string, d os.DirEntry, walkErr error) error {
					if walkErr != nil {
						return walkErr
					}
					if d.IsDir() {
						if d.Name() == ".git" || d.Name() == "experiments" {
							return filepath.SkipDir
						}
						return nil
					}
					if !strings.HasSuffix(path, "_test.go") {
						return nil
					}
					file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
					if err != nil {
						return err
					}
					for _, decl := range file.Decls {
						fn, ok := decl.(*ast.FuncDecl)
						if !ok || fn.Recv != nil || !regexp.MustCompile(`^(Test|Example|Fuzz)`).MatchString(fn.Name.Name) {
							continue
						}
						pkg := "./" + filepath.ToSlash(filepath.Dir(strings.TrimPrefix(path, "../")))
						stage := 1
						if regexp.MustCompile(owned).MatchString(fn.Name.Name) {
							stage = 2
						}
						if regexp.MustCompile(heavy).MatchString(fn.Name.Name) {
							stage = 3
						}
						cases = append(cases, struct {
							name  string
							stage int
							pkg   string
						}{fn.Name.Name, stage, pkg})
					}
					return nil
				})
				if err != nil {
					t.Fatal(err)
				}
				t.Logf("%s selector audit: %d current and future-name declarations", target.name, len(cases))
				for _, tc := range cases {
					var stages []int
					for i, selection := range selectors {
						if (selection.pkg == "./..." || selection.pkg == tc.pkg) && selection.run.MatchString(tc.name) && !selection.skip.MatchString(tc.name) {
							stages = append(stages, i+1)
						}
					}
					if len(stages) != 1 || stages[0] != tc.stage {
						t.Errorf("%s selected by stages %v; want only %d", tc.name, stages, tc.stage)
					}
				}
			})
		}
	}
	for _, mode := range []string{"test", "test-race"} {
		if traces[mode] == "" || traces[mode] != traces[mode+"-core"]+traces[mode+"-fixtures"] {
			t.Errorf("%s core + fixtures must equal the complete legacy trace exactly once", mode)
		}
	}
	makefile, err := os.ReadFile("../Makefile")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(makefile), "check: toolchain fmt-check build vet test test-race fuzz-smoke deps licenses experiments vuln\n") {
		t.Error("default check must retain every complete gate prerequisite")
	}
}

func TestToolingGOFLAGSUsesGoEnvironment(t *testing.T) {
	root := toolingFixture(t)
	for _, target := range []string{"build", "vet", "test", "test-race"} {
		if out, err := toolingRun(t, root, nil, "make", "GOFLAGS=-mod=readonly", target); err != nil {
			t.Errorf("conventional GOFLAGS failed for %s: %s", target, out)
		}
	}
}

func TestToolingPinsNewerSystemGo(t *testing.T) {
	root := toolingFixture(t)
	realGo, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	// Controlled newer-installation fixture: only an explicit exact selection
	// delegates to the actual installed Go; auto reports a newer bundled version.
	toolingFile(t, root, "newer-go", "#!/bin/sh\nif [ \"${GOTOOLCHAIN:-auto}\" = go1.27.4 ]; then exec \"$TOOLING_REAL_GO\" \"$@\"; fi\nif [ \"$1\" = version ]; then echo 'go version go1.28.1 linux/amd64'; else exit 88; fi\n", 0700)
	for _, args := range [][]string{{"make", "GO=" + filepath.Join(root, "newer-go"), "toolchain"}, {"bash", "scripts/check-toolchain.sh"}} {
		env := []string{"GOTOOLCHAIN=auto", "GO=" + filepath.Join(root, "newer-go"), "TOOLING_REAL_GO=" + realGo}
		if out, err := toolingRun(t, root, env, args...); err != nil || !strings.Contains(out, "toolchain: go1.27.4") {
			t.Errorf("newer system selection did not use pin: %s", out)
		}
	}
	// The standalone checker setting its own environment must not mask a Make
	// regression: a separate build recipe must also receive the exact selection.
	env := []string{"GOTOOLCHAIN=auto", "TOOLING_REAL_GO=" + realGo}
	if out, err := toolingRun(t, root, env, "make", "GO="+filepath.Join(root, "newer-go"), "build"); err != nil {
		t.Errorf("build did not receive the exact toolchain selection: %s", out)
	}
}

func TestToolingCheckToolchainRequiresReleaseDefaults(t *testing.T) {
	for _, experiment := range []string{"", "none"} {
		t.Run("GOEXPERIMENT="+experiment, func(t *testing.T) {
			root := toolingFixture(t)
			out, err := toolingRun(t, root, []string{"GOEXPERIMENT=" + experiment}, "bash", "scripts/check-toolchain.sh")
			if experiment == "" {
				if err != nil {
					t.Fatalf("release defaults rejected: %s", out)
				}
			} else if err == nil || !strings.Contains(out, "GOEXPERIMENT") {
				t.Fatalf("non-default compiler profile accepted by exact-toolchain check: %s", out)
			}
		})
	}
}

func TestToolingCheckToolchainRequiresGo1274(t *testing.T) {
	for _, tc := range []struct {
		name, reportedVersion, want string
		wantError                   bool
	}{
		{name: "accept exact patch", reportedVersion: "go1.27.4", want: "toolchain: go1.27.4"},
		{name: "reject prior shared pin", reportedVersion: "go1.26.9", want: "selected go1.26.9, want go1.27.4", wantError: true},
		{name: "reject previous patch", reportedVersion: "go1.27.3", want: "selected go1.27.3, want go1.27.4", wantError: true},
		{name: "reject nondefault build stamp", reportedVersion: "go1.27.4-X:nojsonv2", want: "selected go1.27.4-X:nojsonv2, want go1.27.4", wantError: true},
		{name: "reject different newer patch", reportedVersion: "go1.27.5", want: "selected go1.27.5, want go1.27.4", wantError: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := toolingFixture(t)
			toolingFile(t, root, "go.mod", "module example.test/root\n\ngo 1.27.4\n", 0600)
			toolingFile(t, root, "reported-go", `#!/bin/sh
set -eu
if [ "${1:-}" = version ]; then
	printf 'go version %s darwin/arm64\n' "$TOOLING_REPORTED_GO_VERSION"
elif [ "${1:-}" = env ] && [ "${2:-}" = GOTOOLCHAIN ]; then
	printf '%s\n' "$GOTOOLCHAIN"
else
	exit 88
fi
`, 0700)
			goPath := filepath.Join(root, "reported-go")
			out, err := toolingRun(t, root, []string{
				"GO=" + goPath,
				"TOOLING_REPORTED_GO_VERSION=" + tc.reportedVersion,
			}, "bash", "scripts/check-toolchain.sh")
			if tc.wantError {
				if err == nil || !strings.Contains(out, tc.want) {
					t.Fatalf("old Go toolchain was not rejected explicitly: err=%v output=%s", err, out)
				}
				return
			}
			if err != nil || !strings.Contains(out, tc.want) {
				t.Fatalf("Go 1.27.4 did not pass exact toolchain admission: err=%v output=%s", err, out)
			}
		})
	}
}

func assertFastCheckRequiresExplicitSelectors(t *testing.T, root, fastCheck string) {
	t.Helper()
	for _, tc := range []struct {
		name string
		env  []string
		want string
	}{
		{name: "missing module", env: []string{"FAST_PACKAGE=./cmd/gh-runnerd", "FAST_TEST=^TestFastSelected$"}, want: "FAST_MODULE"},
		{name: "missing package", env: []string{"FAST_MODULE=.", "FAST_TEST=^TestFastSelected$"}, want: "FAST_PACKAGE"},
		{name: "missing test", env: []string{"FAST_MODULE=.", "FAST_PACKAGE=./cmd/gh-runnerd"}, want: "FAST_TEST"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, err := toolingRun(t, root, tc.env, "bash", fastCheck)
			if err == nil || !strings.Contains(out, tc.want) {
				t.Fatalf("fast check accepted %s: err=%v output=%s", tc.name, err, out)
			}
		})
	}
}

func TestFastCheckHandlesJSONGOFLAGS(t *testing.T) {
	root := toolingFixture(t)
	toolingFile(t, root, "cmd/gh-runnerd/fast_check_test.go", `package main

import "testing"

func TestFastSelected(t *testing.T) {}
`, 0600)
	out, err := toolingRun(t, root, []string{"GOFLAGS=-json -race"}, "make",
		"FAST_MODULE=.",
		"FAST_PACKAGE=./cmd/gh-runnerd",
		"FAST_TEST=^TestFastSelected$$",
		"fast",
	)
	if err != nil {
		t.Fatalf("make fast did not normalize JSON output while preserving other GOFLAGS: %s", out)
	}
}

func TestFastCheckPreservesEnvironmentSelectorDollar(t *testing.T) {
	root := toolingFixture(t)
	toolingFile(t, root, "cmd/gh-runnerd/fast_check_test.go", `package main

import "testing"

func TestB(t *testing.T) {}
`, 0600)
	out, err := toolingRun(t, root, []string{
		"FAST_MODULE=.",
		"FAST_PACKAGE=./cmd/gh-runnerd",
		"FAST_TEST=^TestA$.*",
	}, "make", "fast")
	if err == nil || !strings.Contains(out, "FAST_TEST matched no compiled test") {
		t.Fatalf("environment selector was changed before matching: err=%v output=%s", err, out)
	}
}

func TestFastCheckExecutesSelectedTestWithListGOFLAGS(t *testing.T) {
	root := toolingFixture(t)
	toolingFile(t, root, "cmd/gh-runnerd/fast_check_test.go", `package main

import "testing"

func TestFastSelected(t *testing.T) {
	t.Fatal("selected-test-ran")
}
`, 0600)
	for _, tc := range []struct {
		name, test, want string
	}{
		{name: "selected test runs", test: "^TestFastSelected$", want: "selected-test-ran"},
		{name: "no matching test remains an error", test: "^NoSuchTest$", want: "fast check failed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, err := toolingRun(t, root, []string{"GOFLAGS=-list=."}, "make",
				"FAST_MODULE=.",
				"FAST_PACKAGE=./cmd/gh-runnerd",
				"FAST_TEST="+strings.ReplaceAll(tc.test, "$", "$$"),
				"fast",
			)
			if err == nil || !strings.Contains(out, tc.want) {
				t.Fatalf("GOFLAGS=-list=. accepted %s: err=%v output=%s", tc.name, err, out)
			}
		})
	}
}

func TestFastCheckRequiresCompleteSubtestSelector(t *testing.T) {
	root := toolingFixture(t)
	toolingFile(t, root, "cmd/gh-runnerd/fast_check_test.go", `package main

import "testing"

func TestFastCheckParent(t *testing.T) {
	t.Run("ActualChild", func(t *testing.T) {})
	t.Run("Actual", func(t *testing.T) {})
	t.Run("Other", func(t *testing.T) {})
	t.Run("hello world", func(t *testing.T) {})
}
`, 0600)
	for _, tc := range []struct {
		name, selector, wantOutput string
		wantErr                    bool
	}{
		{
			name:       "missing child",
			selector:   "^TestFastCheckParent$/^MissingChild$",
			wantErr:    true,
			wantOutput: "FAST_TEST matched no compiled test",
		},
		{
			name:     "actual child",
			selector: "^TestFastCheckParent$/^ActualChild$",
		},
		{
			name:     "subtest whitespace",
			selector: "^TestFastCheckParent$/^hello world$",
		},
		{
			name:     "slash in character class",
			selector: "^TestFastCheckParent$/^Actual[/]?$",
		},
		{
			name:     "slash in parentheses",
			selector: "^TestFastCheckParent$/^Actual(/)?$",
		},
		{
			name:     "grouped alternation",
			selector: "^TestFastCheckParent$/^(Actual|Other)$",
		},
		{
			name:     "top-level alternation",
			selector: "^TestFastCheckParent$/^ActualChild$|^TestFastCheckParent$/^Other$",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, err := toolingRun(t, root, nil, "make",
				"FAST_MODULE=.",
				"FAST_PACKAGE=./cmd/gh-runnerd",
				"FAST_TEST="+strings.ReplaceAll(tc.selector, "$", "$$"),
				"fast",
			)
			if (err != nil) != tc.wantErr {
				t.Fatalf("selector %q returned err=%v, want error=%t; output=%s", tc.selector, err, tc.wantErr, out)
			}
			if tc.wantOutput != "" && !strings.Contains(out, tc.wantOutput) {
				t.Fatalf("selector %q output lacks %q: %s", tc.selector, tc.wantOutput, out)
			}
		})
	}
}

func TestFastCheckRejectsSyntheticTestMainRun(t *testing.T) {
	root := toolingFixture(t)
	toolingFile(t, root, "cmd/gh-runnerd/fast_check_test.go", `package main

import (
	"fmt"
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	fmt.Println("=== RUN   NoSuchTest")
	os.Exit(m.Run())
}

func TestFastActual(t *testing.T) {}
`, 0600)
	out, err := toolingRun(t, root, []string{"GOFLAGS=-v"}, "make",
		"FAST_MODULE=.",
		"FAST_PACKAGE=./cmd/gh-runnerd",
		"FAST_TEST=^NoSuchTest$$",
		"fast",
	)
	if err == nil || !strings.Contains(out, "FAST_TEST matched no compiled test") {
		t.Fatalf("synthetic TestMain run was treated as selected-test evidence: err=%v output=%s", err, out)
	}
}

func TestFastCheckRejectsSpoofedTestMainEvents(t *testing.T) {
	root := toolingFixture(t)
	toolingFile(t, root, "cmd/gh-runnerd/fast_check_test.go", `package main

import (
	"fmt"
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	fmt.Println("=== RUN   NoSuchTest")
	fmt.Println("--- PASS: NoSuchTest (0.00s)")
	os.Exit(m.Run())
}

func TestFastActual(t *testing.T) {}
`, 0600)
	out, err := toolingRun(t, root, []string{"GOFLAGS=-json"}, "make",
		"FAST_MODULE=.",
		"FAST_PACKAGE=./cmd/gh-runnerd",
		"FAST_TEST=^NoSuchTest$$",
		"fast",
	)
	if err == nil || !strings.Contains(out, "FAST_TEST matched no compiled test") {
		t.Fatalf("spoofed TestMain run/pass events were treated as selected-test evidence: err=%v output=%s", err, out)
	}
}

func TestFastCheckRejectsSkippedSelectedTest(t *testing.T) {
	root := toolingFixture(t)
	toolingFile(t, root, "cmd/gh-runnerd/fast_check_test.go", `package main

import "testing"

func TestFastSkipped(t *testing.T) {
	t.Skip("bounded fixture skip")
}
`, 0600)
	out, err := toolingRun(t, root, nil, "make",
		"FAST_MODULE=.",
		"FAST_PACKAGE=./cmd/gh-runnerd",
		"FAST_TEST=^TestFastSkipped$$",
		"fast",
	)
	if err == nil || !strings.Contains(out, "FAST_TEST matched no compiled test") {
		t.Fatalf("skipped test was treated as passing evidence: err=%v output=%s", err, out)
	}
}

func TestFastCheckAcceptsPassingSameNameAcrossPackages(t *testing.T) {
	for _, tc := range []struct {
		name, firstDir, firstPackage, firstBody, secondDir, secondPackage, secondBody, wantOutput string
		wantErr                                                                                   bool
	}{
		{
			name:          "skip then pass",
			firstDir:      "a-skip",
			firstPackage:  "skipfixture",
			firstBody:     "\tt.Skip(\"bounded fixture skip\")\n",
			secondDir:     "b-pass",
			secondPackage: "passfixture",
			secondBody:    "",
		},
		{
			name:          "pass then skip",
			firstDir:      "a-pass",
			firstPackage:  "passfixture",
			firstBody:     "",
			secondDir:     "b-skip",
			secondPackage: "skipfixture",
			secondBody:    "\tt.Skip(\"bounded fixture skip\")\n",
		},
		{
			name:          "pass then fail",
			firstDir:      "a-pass",
			firstPackage:  "passfixture",
			firstBody:     "",
			secondDir:     "b-fail",
			secondPackage: "failfixture",
			secondBody:    "\tt.Fatal(\"bounded fixture failure\")\n",
			wantOutput:    "fast check failed: selected test command exited",
			wantErr:       true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := toolingFixture(t)
			toolingFile(t, root, "internal/fast-check-multi/"+tc.firstDir+"/fast_check_test.go", `package `+tc.firstPackage+`

import "testing"

func TestFastSameName(t *testing.T) {
`+tc.firstBody+`}
`, 0600)
			toolingFile(t, root, "internal/fast-check-multi/"+tc.secondDir+"/fast_check_test.go", `package `+tc.secondPackage+`

import "testing"

func TestFastSameName(t *testing.T) {
`+tc.secondBody+`}
`, 0600)
			out, err := toolingRun(t, root, []string{"GOFLAGS=-p=1"}, "make",
				"FAST_MODULE=.",
				"FAST_PACKAGE=./internal/fast-check-multi/...",
				"FAST_TEST=^TestFastSameName$$",
				"fast",
			)
			if (err != nil) != tc.wantErr {
				t.Fatalf("same-name package order %s returned err=%v, want error=%t: %s", tc.name, err, tc.wantErr, out)
			}
			if tc.wantOutput != "" && !strings.Contains(out, tc.wantOutput) {
				t.Fatalf("same-name package order %s output lacks %q: %s", tc.name, tc.wantOutput, out)
			}
		})
	}
}

func TestFastCheckNeutralizesGoTestExecutionFlags(t *testing.T) {
	root := toolingFixture(t)
	toolingFile(t, root, "cmd/gh-runnerd/fast_check_test.go", `package main

import (
	"os"
	"testing"
)

func fastCheckRecord(t testing.TB, marker string) {
	t.Helper()
	path := os.Getenv("TOOLING_FAST_SENTINEL_LOG")
	if path == "" {
		t.Fatal("TOOLING_FAST_SENTINEL_LOG is not set")
	}
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if _, err := file.WriteString(marker + "\n"); err != nil {
		t.Fatal(err)
	}
}

func TestFastCheckSelected(t *testing.T) {
	fastCheckRecord(t, "selected-test")
}

func BenchmarkFastCheckUnexpected(b *testing.B) {
	fastCheckRecord(b, "unexpected-benchmark")
	b.Fatal("unexpected benchmark ran")
}

func BenchmarkFastCheckFalseSuccess(b *testing.B) {
	fastCheckRecord(b, "false-success-benchmark")
}

func FuzzFastCheckUnexpected(f *testing.F) {
	f.Add("fixture-seed")
	f.Fuzz(func(t *testing.T, _ string) {
		fastCheckRecord(t, "unexpected-fuzz")
		t.Fatal("unexpected fuzz ran")
	})
}

func FuzzFastCheckFalseSuccess(f *testing.F) {
	f.Add("fixture-seed")
	f.Fuzz(func(t *testing.T, _ string) {
		fastCheckRecord(t, "false-success-fuzz")
	})
}
`, 0600)
	sentinelLog := filepath.Join(root, "fast-check-sentinel.log")
	for _, tc := range []struct {
		name, goflags, test, wantOutput string
		wantErr                         bool
		wantSentinel                    string
	}{
		{
			name:         "benchmark cannot expand selected test",
			goflags:      "-bench=. -benchtime=1x",
			test:         "^TestFastCheckSelected$",
			wantSentinel: "selected-test\n",
		},
		{
			name:         "inherited run and count cannot replace bounded selector",
			goflags:      "-run=^NoSuchTest$ -count=5",
			test:         "^TestFastCheckSelected$",
			wantSentinel: "selected-test\n",
		},
		{
			name:         "fuzz cannot expand selected test",
			goflags:      "-fuzz=^FuzzFastCheckUnexpected$ -fuzztime=1x",
			test:         "^TestFastCheckSelected$",
			wantSentinel: "selected-test\n",
		},
		{
			name:         "skip and build-only cannot suppress selected test",
			goflags:      "-skip=^TestFastCheckSelected$ -c -count=5",
			test:         "^TestFastCheckSelected$",
			wantSentinel: "selected-test\n",
		},
		{
			name:       "benchmark cannot satisfy missing test",
			goflags:    "-bench=^BenchmarkFastCheckFalseSuccess$ -benchtime=1x",
			test:       "^NoSuchTest$",
			wantErr:    true,
			wantOutput: "FAST_TEST matched no compiled test",
		},
		{
			name:       "fuzz cannot satisfy missing test",
			goflags:    "-fuzz=^FuzzFastCheckFalseSuccess$ -fuzztime=1x",
			test:       "^NoSuchTest$",
			wantErr:    true,
			wantOutput: "FAST_TEST matched no compiled test",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := os.WriteFile(sentinelLog, nil, 0600); err != nil {
				t.Fatal(err)
			}
			env := []string{
				"GOFLAGS=" + tc.goflags,
				"TOOLING_FAST_SENTINEL_LOG=" + sentinelLog,
			}
			out, err := toolingRun(t, root, env, "make",
				"FAST_MODULE=.",
				"FAST_PACKAGE=./cmd/gh-runnerd",
				"FAST_TEST="+strings.ReplaceAll(tc.test, "$", "$$"),
				"fast",
			)
			if (err != nil) != tc.wantErr {
				t.Fatalf("GOFLAGS=%q test=%q returned err=%v, want error=%t; output=%s", tc.goflags, tc.test, err, tc.wantErr, out)
			}
			if tc.wantOutput != "" && !strings.Contains(out, tc.wantOutput) {
				t.Fatalf("GOFLAGS=%q test=%q output lacks %q: %s", tc.goflags, tc.test, tc.wantOutput, out)
			}
			gotSentinel := toolingReadFile(t, sentinelLog)
			if tc.wantSentinel != "" && gotSentinel != tc.wantSentinel {
				t.Fatalf("GOFLAGS=%q test=%q sentinel log = %q, want %q; output=%s", tc.goflags, tc.test, gotSentinel, tc.wantSentinel, out)
			}
			if tc.wantSentinel == "" && gotSentinel != "" {
				t.Fatalf("GOFLAGS=%q test=%q ran an execution-expanding target: sentinel log = %q; output=%s", tc.goflags, tc.test, gotSentinel, out)
			}
		})
	}
}

func TestFastCheckNeutralizesExecAndCPUControls(t *testing.T) {
	root := toolingFixture(t)
	toolingFile(t, root, "cmd/gh-runnerd/fast_check_test.go", `package main

import (
	"os"
	"testing"
)

func TestFastCheckSelected(t *testing.T) {
	path := os.Getenv("TOOLING_FAST_SENTINEL_LOG")
	if path == "" {
		t.Fatal("TOOLING_FAST_SENTINEL_LOG is not set")
	}
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if _, err := file.WriteString("selected-test\n"); err != nil {
		t.Fatal(err)
	}
	t.Fatal("selected-test-ran")
}
`, 0600)
	sentinelLog := filepath.Join(root, "fast-check-sentinel.log")
	for _, tc := range []struct {
		name, goflags, wantSentinel string
		wantErr                     bool
	}{
		{
			name:         "exec cannot bypass selected test",
			goflags:      "-exec=true",
			wantErr:      true,
			wantSentinel: "selected-test\n",
		},
		{
			name:         "cpu list cannot repeat selected test",
			goflags:      "-cpu=1,2",
			wantErr:      true,
			wantSentinel: "selected-test\n",
		},
		{
			name:         "dry run cannot satisfy execution evidence",
			goflags:      "-n",
			wantErr:      true,
			wantSentinel: "",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := os.WriteFile(sentinelLog, nil, 0600); err != nil {
				t.Fatal(err)
			}
			out, err := toolingRun(t, root, []string{
				"GOFLAGS=" + tc.goflags,
				"TOOLING_FAST_SENTINEL_LOG=" + sentinelLog,
			}, "make",
				"FAST_MODULE=.",
				"FAST_PACKAGE=./cmd/gh-runnerd",
				"FAST_TEST=^TestFastCheckSelected$$",
				"fast",
			)
			if (err != nil) != tc.wantErr {
				t.Fatalf("GOFLAGS=%q returned err=%v, want error=%t; output=%s", tc.goflags, err, tc.wantErr, out)
			}
			if got := toolingReadFile(t, sentinelLog); got != tc.wantSentinel {
				t.Fatalf("GOFLAGS=%q sentinel log = %q, want %q; output=%s", tc.goflags, got, tc.wantSentinel, out)
			}
		})
	}
}

func TestFastCheckIgnoresTestMainOutputForMatchEvidence(t *testing.T) {
	root := toolingFixture(t)
	toolingFile(t, root, "cmd/gh-runnerd/fast_check_test.go", `package main

import (
	"fmt"
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	fmt.Println("ok\tfrom TestMain")
	os.Exit(m.Run())
}
`, 0600)
	out, err := toolingRun(t, root, []string{"GOFLAGS=-v"}, "make",
		"FAST_MODULE=.",
		"FAST_PACKAGE=./cmd/gh-runnerd",
		"FAST_TEST=^NoSuchTest$$",
		"fast",
	)
	if err == nil || !strings.Contains(out, "FAST_TEST matched no compiled test") {
		t.Fatalf("TestMain output was treated as selected-test evidence: err=%v output=%s", err, out)
	}
}

func TestFastCheckPreservesRaceGOFLAGS(t *testing.T) {
	root := toolingFixture(t)
	toolingFile(t, root, "cmd/gh-runnerd/fast_check_test.go", `package main

import "testing"

var fastCheckRaceValue int

func TestFastCheckRaceTarget(t *testing.T) {
	start := make(chan struct{})
	done := make(chan struct{}, 2)
	for i := 0; i < 2; i++ {
		go func() {
			<-start
			for j := 0; j < 1000; j++ {
				fastCheckRaceValue = j
			}
			done <- struct{}{}
		}()
	}
	close(start)
	<-done
	<-done
}
`, 0600)
	out, err := toolingRun(t, root, []string{"GOFLAGS=-race"}, "make",
		"FAST_MODULE=.",
		"FAST_PACKAGE=./cmd/gh-runnerd",
		"FAST_TEST=^TestFastCheckRaceTarget$$",
		"fast",
	)
	if err == nil || !strings.Contains(out, "DATA RACE") {
		t.Fatalf("GOFLAGS=-race was not preserved by fast check: err=%v output=%s", err, out)
	}
}

func TestFastCheckResolvesPackageSymlinks(t *testing.T) {
	root := toolingFixture(t)
	toolingFile(t, root, "linked/selected/fast_check_test.go", `package selected

import "testing"

func TestFastSymlinkSelected(t *testing.T) {}
`, 0600)
	toolingFile(t, root, "linked/other/fast_check_test.go", `package other

import "testing"

func TestFastSymlinkNotSelected(t *testing.T) {
	t.Fatal("wrong test ran")
}
`, 0600)
	toolingFile(t, root, "linked/selected/capacity/fast_check_test.go", `package capacity

import "testing"

func TestFastWildcardSelected(t *testing.T) {}
`, 0600)
	if err := os.Symlink("../linked", filepath.Join(root, "scripts", "package-link")); err != nil {
		t.Fatal(err)
	}
	out, err := toolingRun(t, root, nil, "make",
		"FAST_MODULE=.",
		"FAST_PACKAGE=./scripts/package-link/...",
		"FAST_TEST=^TestFastSymlinkSelected$$",
		"fast",
	)
	if err != nil {
		t.Fatalf("valid in-module package symlink failed: %s", out)
	}
	out, err = toolingRun(t, root, nil, "make",
		"FAST_MODULE=.",
		"FAST_PACKAGE=./.../capacity",
		"FAST_TEST=^TestFastWildcardSelected$$",
		"fast",
	)
	if err != nil {
		t.Fatalf("valid general package wildcard failed: %s", out)
	}

	outside := t.TempDir()
	toolingFile(t, outside, "escape_test.go", `package external

import "testing"

func TestFastSymlinkEscape(t *testing.T) {}
`, 0600)
	if err := os.Symlink(outside, filepath.Join(root, "scripts", "outside-link")); err != nil {
		t.Fatal(err)
	}
	out, err = toolingRun(t, root, nil, "make",
		"FAST_MODULE=.",
		"FAST_PACKAGE=./scripts/outside-link",
		"FAST_TEST=^TestFastSymlinkEscape$$",
		"fast",
	)
	if err == nil || !strings.Contains(out, "FAST_PACKAGE must resolve inside selected module") {
		t.Fatalf("package symlink escaping module was accepted: err=%v output=%s", err, out)
	}
}

func TestFastCheckRunsOnlyTheExplicitSelector(t *testing.T) {
	root := toolingFixture(t)
	toolingFile(t, root, "cmd/gh-runnerd/fast_check_test.go", `package main

import "testing"

func TestFastSelected(t *testing.T) {}

func TestFastNotSelected(t *testing.T) {
	t.Fatal("fast check ran an unselected test")
}
`, 0600)
	toolingFile(t, root, "internal/no_tests/empty.go", "package no_tests\n", 0600)
	toolingFile(t, root, "experiments/g01-scaleset/fast_check_test.go", `package fixture

import "testing"

func TestNestedFastSelected(t *testing.T) {}
`, 0600)

	wrapper, logPath, realGo := toolingGoWrapper(t, root)
	env := []string{"GO=" + wrapper, "TOOLING_REAL_GO=" + realGo, "TOOLING_GO_LOG=" + logPath}
	for _, tc := range []struct {
		name, module, packagePath, test, invocation string
	}{
		{
			name:        "root module",
			module:      ".",
			packagePath: "./...",
			test:        "^TestFastSelected$",
			invocation:  "go1.27.4\tlist -json=false -f {{.Dir}} ./...\ngo1.27.4\ttest -v -json=false -list= -bench= -fuzz= -skip= -c=false -count=1 -cpu=1 -exec= -run ^TestFastSelected$ ./... -args -test.v=test2json",
		},
		{
			name:        "nested module",
			module:      "./experiments/g01-scaleset",
			packagePath: ".",
			test:        "^TestNestedFastSelected$",
			invocation:  "go1.27.4\tlist -json=false -f {{.Dir}} .\ngo1.27.4\ttest -v -json=false -list= -bench= -fuzz= -skip= -c=false -count=1 -cpu=1 -exec= -run ^TestNestedFastSelected$ . -args -test.v=test2json",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := os.WriteFile(logPath, nil, 0600); err != nil {
				t.Fatal(err)
			}
			out, err := toolingRun(t, root, env, "make",
				"FAST_MODULE="+tc.module,
				"FAST_PACKAGE="+tc.packagePath,
				"FAST_TEST="+strings.ReplaceAll(tc.test, "$", "$$"),
				"fast",
			)
			if err != nil {
				t.Fatalf("focused selector failed: %s", out)
			}
			if !strings.Contains(out, "focused selector only") || !strings.Contains(out, "complete public validation remains make check/CI") {
				t.Fatalf("focused selector output did not identify its bounded scope: %s", out)
			}
			log := strings.TrimSpace(toolingReadFile(t, logPath))
			if log != tc.invocation {
				t.Fatalf("focused selector invocation = %q, want %q", log, tc.invocation)
			}
		})
	}
}

func TestFastCheckResolvesRelativeGoOverride(t *testing.T) {
	root := toolingFixture(t)
	toolingFile(t, root, "experiments/g01-scaleset/fast_check_test.go", `package fixture

import "testing"

func TestNestedFastSelected(t *testing.T) {}
`, 0600)
	wrapper, logPath, realGo := toolingGoWrapper(t, root)
	data, err := os.ReadFile(wrapper)
	if err != nil {
		t.Fatal(err)
	}
	toolingFile(t, root, "tools/go", string(data), 0700)
	out, err := toolingRun(t, root, []string{
		"GO=./tools/go",
		"TOOLING_REAL_GO=" + realGo,
		"TOOLING_GO_LOG=" + logPath,
	}, "make",
		"FAST_MODULE=./experiments/g01-scaleset",
		"FAST_PACKAGE=.",
		"FAST_TEST=^TestNestedFastSelected$$",
		"fast",
	)
	if err != nil {
		t.Fatalf("relative Go override failed after changing directories: %s", out)
	}
}

func TestFastCheckDisablesDependencyExpansionForPackageResolution(t *testing.T) {
	root := toolingFixture(t)
	toolingFile(t, root, "cmd/gh-runnerd/main.go", `package main

import "fmt"

var _ = fmt.Sprint

func main() {}
`, 0600)
	toolingFile(t, root, "cmd/gh-runnerd/fast_check_test.go", `package main

import "testing"

func TestFastSelected(t *testing.T) {}
`, 0600)
	out, err := toolingRun(t, root, []string{"GOFLAGS=-deps"}, "make",
		"FAST_MODULE=.",
		"FAST_PACKAGE=./cmd/gh-runnerd",
		"FAST_TEST=^TestFastSelected$$",
		"fast",
	)
	if err != nil {
		t.Fatalf("dependency expansion escaped selected module during package resolution: %s", out)
	}
}

func TestFastCheckRequiresExplicitSelectors(t *testing.T) {
	root := toolingFixture(t)
	fastCheck, err := filepath.Abs("fast-check.sh")
	if err != nil {
		t.Fatal(err)
	}
	assertFastCheckRequiresExplicitSelectors(t, root, fastCheck)

	repoRoot, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	if out, err := toolingRun(t, repoRoot, nil, "make",
		"FAST_MODULE=.",
		"FAST_PACKAGE=./scripts",
		"FAST_TEST=^TestFastCheckRequiresExplicitSelectorsUnderMake$$",
		"fast",
	); err != nil {
		t.Fatalf("make fast negative-selector regression failed: %s", out)
	}
}

func TestFastCheckRequiresExplicitSelectorsUnderMake(t *testing.T) {
	root := toolingFixture(t)
	fastCheck, err := filepath.Abs("fast-check.sh")
	if err != nil {
		t.Fatal(err)
	}
	assertFastCheckRequiresExplicitSelectors(t, root, fastCheck)
}

func TestFastCheckRejectsInvalidSelectors(t *testing.T) {
	root := toolingFixture(t)
	toolingFile(t, root, "cmd/gh-runnerd/fast_check_test.go", `package main

import "testing"

func TestFastSelected(t *testing.T) {}
`, 0600)
	wrapper, logPath, realGo := toolingGoWrapper(t, root)
	env := []string{"GO=" + wrapper, "TOOLING_REAL_GO=" + realGo, "TOOLING_GO_LOG=" + logPath}
	for _, tc := range []struct {
		name, module, packagePath, test string
	}{
		{name: "missing module directory", module: "./missing", packagePath: "./cmd/gh-runnerd", test: "^TestFastSelected$"},
		{name: "module without go.mod", module: "./cmd/gh-runnerd", packagePath: "./", test: "^TestFastSelected$"},
		{name: "escaping module path", module: "./../", packagePath: "./cmd/gh-runnerd", test: "^TestFastSelected$"},
		{name: "missing package directory", module: ".", packagePath: "./missing", test: "^TestFastSelected$"},
		{name: "escaping package path", module: ".", packagePath: "./../outside", test: "^TestFastSelected$"},
		{name: "no matching test", module: ".", packagePath: "./cmd/gh-runnerd", test: "^NoSuchTest$"},
		{name: "malformed test regexp", module: ".", packagePath: "./cmd/gh-runnerd", test: "["},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := os.WriteFile(logPath, nil, 0600); err != nil {
				t.Fatal(err)
			}
			out, err := toolingRun(t, root, env, "make",
				"FAST_MODULE="+tc.module,
				"FAST_PACKAGE="+tc.packagePath,
				"FAST_TEST="+strings.ReplaceAll(tc.test, "$", "$$"),
				"fast",
			)
			if err == nil || !strings.Contains(out, "fast check failed") {
				t.Fatalf("invalid %s was accepted: err=%v output=%s", tc.name, err, out)
			}
		})
	}
}

func TestToolingCheckRequiresExecutableLink(t *testing.T) {
	root := toolingFixture(t)
	// This synthetic full-check fixture runs the selected offline partitions
	// under the exact shared toolchain, so it needs more than the generic
	// single-command timeout.
	if out, err := toolingRunWithTimeout(t, 120*time.Second, root, nil, "make", "check"); err != nil {
		t.Fatalf("positive check fixture: %s", out)
	}
	toolingFile(t, root, "cmd/gh-runnerd/main.go", "package main\n\nfunc missingLinkSymbol()\n\nfunc main() {\n\tmissingLinkSymbol()\n}\n", 0600)
	toolingFile(t, root, "cmd/gh-runnerd/fixture.s", "// No definition of missingLinkSymbol.\n", 0600)
	if out, err := toolingRunWithTimeout(t, 120*time.Second, root, nil, "make", "check"); err == nil || !strings.Contains(out, "missingLinkSymbol") {
		t.Fatalf("check accepted an un-linkable command: %s", out)
	}
	workflow, err := os.ReadFile("../.github/workflows/ci.yml")
	if err != nil || !strings.Contains(string(workflow), "run: make build") {
		t.Fatal("hosted workflow omits executable build")
	}
}

func toolingActiveYAMLLine(line string) string {
	line = strings.TrimRight(line, "\r\n")
	if strings.HasPrefix(strings.TrimSpace(line), "#") {
		return ""
	}
	if comment := strings.Index(line, " #"); comment >= 0 {
		line = line[:comment]
	}
	if comment := strings.Index(line, "\t#"); comment >= 0 {
		line = line[:comment]
	}
	return strings.TrimRight(line, " \t")
}

func toolingActiveYAMLLineStart(block, wanted string) int {
	offset := 0
	for _, line := range strings.SplitAfter(block, "\n") {
		if line == "" {
			continue
		}
		if toolingActiveYAMLLine(line) == wanted {
			return offset
		}
		offset += len(line)
	}
	return -1
}

func toolingHasActiveYAMLLine(block, wanted string) bool {
	return toolingActiveYAMLLineStart(block, wanted) >= 0
}

func toolingG01CanaryMappingEntry(line string) (string, string, bool) {
	key, value, found := strings.Cut(strings.TrimSpace(line), ":")
	if !found {
		return "", "", false
	}
	key = strings.TrimSpace(key)
	if len(key) >= 2 && key[0] == '"' && key[len(key)-1] == '"' {
		decoded, err := strconv.Unquote(key)
		if err != nil {
			return "", "", false
		}
		key = decoded
	} else if len(key) >= 2 && key[0] == '\'' && key[len(key)-1] == '\'' {
		key = key[1 : len(key)-1]
	}
	return key, strings.TrimSpace(value), true
}

func toolingG01CanaryHasUnsupportedYAMLMappingSyntax(workflow string) bool {
	for index, rawLine := range strings.Split(workflow, "\n") {
		line := toolingG01CanaryActiveYAMLLine(rawLine)
		if index == 0 {
			line = strings.TrimPrefix(line, "\uFEFF")
		}
		trimmedLine := strings.TrimSpace(line)
		if trimmedLine == "" {
			continue
		}
		switch trimmedLine[0] {
		case '*', '&', '!', '?':
			return true
		}
		key, value, found := toolingG01CanaryMappingEntry(line)
		if found && (key == "<<" || strings.ContainsAny(value, "*&!")) {
			return true
		}
	}
	return false
}

func toolingG01CanaryDispatchStart(workflow string) (int, int, bool) {
	onFound := false
	onEnded := false
	onChildIndent := -1
	onEventCount := 0
	dispatchStart := -1
	dispatchIndent := -1
	offset := 0
	for _, rawLine := range strings.SplitAfter(workflow, "\n") {
		line := toolingG01CanaryActiveYAMLLine(rawLine)
		if offset == 0 {
			line = strings.TrimPrefix(line, "\uFEFF")
		}
		if strings.TrimSpace(line) == "" {
			offset += len(rawLine)
			continue
		}
		indent := len(line) - len(strings.TrimLeft(line, " "))
		key, value, found := toolingG01CanaryMappingEntry(line)
		if indent == 0 {
			if found && key == "on" {
				if onFound || value != "" {
					return 0, 0, false
				}
				onFound = true
				offset += len(rawLine)
				continue
			}
			if onFound {
				onEnded = true
			}
			offset += len(rawLine)
			continue
		}
		if !onFound || onEnded {
			offset += len(rawLine)
			continue
		}
		if onChildIndent < 0 {
			onChildIndent = indent
		}
		if indent == onChildIndent && found {
			onEventCount++
			if key == "workflow_dispatch" {
				if value != "" {
					return 0, 0, false
				}
				dispatchStart = offset
				dispatchIndent = indent
			}
		}
		offset += len(rawLine)
	}
	if onEventCount != 1 || dispatchStart < 0 {
		return 0, 0, false
	}
	return dispatchStart, dispatchIndent, true
}

func toolingG01CanaryWorkflowPhaseAgnostic(workflow string) bool {
	if toolingG01CanaryHasUnsupportedYAMLMappingSyntax(workflow) {
		return false
	}
	dispatchStart, dispatchIndent, found := toolingG01CanaryDispatchStart(workflow)
	if !found {
		return false
	}

	dispatch := workflow[dispatchStart:]
	for _, rawLine := range strings.Split(dispatch, "\n")[1:] {
		line := toolingG01CanaryActiveYAMLLine(rawLine)
		if strings.TrimSpace(line) == "" {
			continue
		}
		indent := len(line) - len(strings.TrimLeft(line, " "))
		if indent <= dispatchIndent {
			break
		}
		// This canary forbids all dispatch inputs; do not partially parse YAML child keys.
		return false
	}

	if toolingG01CanaryHasPhaseInterpolation(workflow) {
		return false
	}
	return true
}

func TestG01CanaryWorkflowIsPhaseAgnostic(t *testing.T) {
	workflowData, err := os.ReadFile("../experiments/g01-canary-assets/canary.yml.template")
	if err != nil {
		t.Fatal(err)
	}
	if !toolingG01CanaryWorkflowPhaseAgnostic(string(workflowData)) {
		t.Fatal("G01 canary template must keep workflow_dispatch without inputs or phase interpolation")
	}
}

func TestG01CanaryCallerWaitsForProtectedEnvironmentBeforePinnedCallee(t *testing.T) {
	workflowData, err := os.ReadFile("../experiments/g01-canary-assets/canary.yml.template")
	if err != nil {
		t.Fatal(err)
	}
	workflow := string(workflowData)
	jobBlocks := toolingWorkflowJobs(t, workflow)
	if len(jobBlocks) != 2 || jobBlocks["approval"] == "" || jobBlocks["canary"] == "" {
		t.Fatalf("G01 caller jobs = %v, want only approval and canary", toolingWorkflowJobNames(jobBlocks))
	}
	for _, key := range []string{"on", "permissions", "concurrency", "jobs"} {
		if count := toolingActiveYAMLMappingKeyCount(workflow, key, 0); count != 1 {
			t.Errorf("G01 caller has %d top-level %q keys, want exactly one", count, key)
		}
	}
	if count := toolingActiveYAMLMappingKeyCount(workflow, "<<", -1); count != 0 {
		t.Errorf("G01 caller contains %d YAML merge keys, want none", count)
	}
	jobsStart := toolingActiveYAMLLineStart(workflow, "jobs:")
	if jobsStart < 0 {
		t.Fatal("G01 caller must define its jobs after workflow-level policy")
	}
	workflowPolicy := workflow[:jobsStart]
	if !toolingHasActiveYAMLLine(workflowPolicy, "permissions: {}") {
		t.Error("G01 caller must grant no workflow-level token permissions")
	}
	concurrencyStart := toolingActiveYAMLLineStart(workflowPolicy, "concurrency:")
	if concurrencyStart < 0 {
		t.Fatal("G01 caller must bound concurrent canary runs")
	}
	concurrency := workflowPolicy[concurrencyStart:]
	for _, required := range []string{
		"  group: g01-private-canary",
		"  cancel-in-progress: false",
	} {
		if !toolingHasActiveYAMLLine(concurrency, required) {
			t.Errorf("G01 caller concurrency policy missing %q", required)
		}
	}
	for _, key := range []string{"group", "cancel-in-progress"} {
		if count := toolingActiveYAMLMappingKeyCount(concurrency, key, 2); count != 1 {
			t.Errorf("G01 caller concurrency has %d %q keys, want exactly one", count, key)
		}
	}
	approvalStart := toolingActiveYAMLLineStart(workflow, "  approval:")
	canaryStart := toolingActiveYAMLLineStart(workflow, "  canary:")
	if approvalStart < 0 || canaryStart <= approvalStart {
		t.Fatal("G01 caller must put the protected approval job before the canary job")
	}
	approval := jobBlocks["approval"]
	canary := jobBlocks["canary"]
	for _, key := range []string{"if", "runs-on", "environment", "permissions", "steps"} {
		if count := toolingActiveYAMLMappingKeyCount(approval, key, 4); count != 1 {
			t.Errorf("G01 approval job has %d %q keys, want exactly one", count, key)
		}
	}
	for _, key := range []string{"if", "needs", "uses"} {
		if count := toolingActiveYAMLMappingKeyCount(canary, key, 4); count != 1 {
			t.Errorf("G01 canary job has %d %q keys, want exactly one", count, key)
		}
	}
	if count := toolingActiveYAMLMappingKeyCount(canary, "permissions", 4); count != 0 {
		t.Errorf("G01 canary job has %d explicit permissions keys, want none", count)
	}
	guardLines := []string{
		"    if: >-",
		"      github.event_name == 'workflow_dispatch' &&",
		"      github.ref_protected == true &&",
		"      github.ref == 'refs/heads/main' &&",
		"      github.workflow_ref ==",
		"      format('{0}/.github/workflows/canary.yml@refs/heads/main', github.repository)",
	}
	for _, required := range guardLines {
		if !toolingHasActiveYAMLLine(approval, required) {
			t.Errorf("G01 approval job missing %q", required)
		}
	}
	for _, required := range []string{
		"    runs-on: ubuntu-latest",
		"    environment: g01-canary-approval",
		"    permissions: {}",
	} {
		if !toolingHasActiveYAMLLine(approval, required) {
			t.Errorf("G01 approval job missing %q", required)
		}
	}
	for _, required := range guardLines {
		if !toolingHasActiveYAMLLine(canary, required) {
			t.Errorf("G01 canary job missing protected caller condition %q", required)
		}
	}
	if !toolingHasActiveYAMLLine(canary, "    needs: approval") {
		t.Error("G01 canary job must wait for the protected approval job")
	}
	if toolingHasActiveYAMLLine(canary, "    permissions:") {
		t.Error("G01 canary job must inherit no token permissions from the caller")
	}
	if !toolingHasActiveYAMLLine(canary, "    uses: OWNER/REPO/.github/workflows/REVIEWED_CALLEE.yml@FULL_SHA") {
		t.Error("G01 caller must invoke the reviewed callee through a full-SHA placeholder")
	}
	if toolingActiveYAMLMappingKeyCount(workflow, "uses", -1) != 1 {
		t.Error("G01 caller must contain only its single reusable-workflow call")
	}
	if toolingActiveYAMLMappingKeyCount(workflow, "run", -1) != 1 || !toolingHasActiveYAMLLine(approval, "        run: printf '%s\\n' 'g01_environment_approved=true'") {
		t.Error("G01 approval job must not execute additional commands")
	}
	for _, forbidden := range []string{"secrets:", "with:", "actions/checkout", "container:", "services:", "docker.sock", "curl ", "wget "} {
		if strings.Contains(workflow, forbidden) {
			t.Errorf("G01 caller must not include %q", forbidden)
		}
	}
	for _, placeholder := range []string{"__G01_OWNER_NONCE__", "OWNER/REPO", "REVIEWED_CALLEE", "FULL_SHA"} {
		if strings.Count(workflow, placeholder) != 1 {
			t.Errorf("G01 caller placeholder %q must occur exactly once", placeholder)
		}
	}
}

func TestG01DispatchAppProposalPinsCallerIdentityAndCallee(t *testing.T) {
	read := func(name string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join("..", "experiments", "g01-canary-assets", name))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	caller := read("canary-dispatch-app.proposal.yml.template")
	callee := read("canary-runner-dispatch-app.proposal.yml.template")
	if !toolingG01CanaryWorkflowPhaseAgnostic(caller) {
		t.Error("dispatch proposal must allow exactly one input-free workflow_dispatch trigger")
	}
	for _, key := range []string{"on", "permissions", "concurrency", "jobs"} {
		if count := toolingActiveYAMLMappingKeyCount(caller, key, 0); count != 1 {
			t.Errorf("proposed caller has %d top-level %q keys, want exactly one", count, key)
		}
	}

	callerJobs := toolingWorkflowJobs(t, caller)
	if len(callerJobs) != 1 || callerJobs["canary"] == "" {
		t.Fatalf("proposed caller jobs = %v, want only canary", toolingWorkflowJobNames(callerJobs))
	}
	callerJob := callerJobs["canary"]
	concurrencyStart := toolingActiveYAMLLineStart(caller, "concurrency:")
	if concurrencyStart < 0 {
		t.Error("proposed caller must serialize canary dispatches")
	} else {
		concurrency := caller[concurrencyStart:]
		for _, required := range []string{"  group: g01-private-canary", "  cancel-in-progress: false"} {
			if !toolingHasActiveYAMLLine(concurrency, required) {
				t.Errorf("proposed caller concurrency policy missing %q", required)
			}
		}
	}
	for _, required := range []string{
		"on:",
		"  workflow_dispatch:",
		"permissions: {}",
		"    if: >-",
		"      github.event_name == 'workflow_dispatch' &&",
		"      github.repository == '1XP-AI/gh-runnerd-canary' &&",
		"      github.ref == 'refs/heads/main' &&",
		"      github.workflow_ref == '1XP-AI/gh-runnerd-canary/.github/workflows/canary.yml@refs/heads/main' &&",
		"      github.ref_protected == true &&",
		"      github.actor_id == 'G01_DISPATCH_APP_BOT_ID' &&",
		"      github.run_attempt == '1'",
		"    uses: 1XP-AI/gh-runnerd-canary/.github/workflows/canary-runner.yml@REVIEWED_CALLEE_SHA",
	} {
		if !toolingHasActiveYAMLLine(caller, required) {
			t.Errorf("proposed caller is missing required policy %q", required)
		}
	}
	if !strings.Contains(caller, "      github.ref_protected == true &&") || toolingActiveYAMLMappingKeyCount(caller, "uses", -1) != 1 ||
		toolingActiveYAMLMappingKeyCount(caller, "run", -1) != 0 || toolingActiveYAMLLineStart(callerJob, "    environment:") >= 0 {
		t.Error("proposed caller must retain the protected-ref guard and use only the actor-bound pinned callee, without an unsupported environment gate or local commands")
	}
	for _, placeholder := range []string{"__G01_OWNER_NONCE__", "G01_DISPATCH_APP_BOT_ID", "REVIEWED_CALLEE_SHA"} {
		if strings.Count(caller, placeholder) != 1 {
			t.Errorf("proposed caller placeholder %q must occur exactly once", placeholder)
		}
	}

	calleeJobs := toolingWorkflowJobs(t, callee)
	if len(calleeJobs) != 1 || calleeJobs["canary"] == "" {
		t.Fatalf("proposed callee jobs = %v, want only canary", toolingWorkflowJobNames(calleeJobs))
	}
	calleeJob := calleeJobs["canary"]
	for _, key := range []string{"if", "runs-on", "timeout-minutes", "steps"} {
		if count := toolingActiveYAMLMappingKeyCount(calleeJob, key, 4); count != 1 {
			t.Errorf("proposed callee has %d %q keys, want exactly one", count, key)
		}
	}
	if toolingActiveYAMLMappingKeyCount(callee, "on", 0) != 1 || toolingActiveYAMLMappingKeyCount(callee, "workflow_call", 2) != 1 {
		t.Error("proposed callee must declare one top-level reusable workflow trigger")
	}
	for _, required := range []string{
		"on:",
		"  workflow_call:",
		"permissions: {}",
		"      github.repository == '1XP-AI/gh-runnerd-canary' &&",
		"      github.event_name == 'workflow_dispatch' &&",
		"      github.ref == 'refs/heads/main' &&",
		"      github.workflow_ref == '1XP-AI/gh-runnerd-canary/.github/workflows/canary.yml@refs/heads/main' &&",
		"      github.ref_protected == true &&",
		"      github.actor_id == 'G01_DISPATCH_APP_BOT_ID' &&",
		"      github.run_attempt == '1'",
		"      group: gh-runnerd-canary",
		"      labels: g01-0a91314103f04c8384fb6d82cb2273f7",
		"    timeout-minutes: 10",
	} {
		if !toolingHasActiveYAMLLine(callee, required) {
			t.Errorf("proposed callee is missing required policy %q", required)
		}
	}
	if !strings.Contains(callee, "      github.ref_protected == true &&") || toolingActiveYAMLMappingKeyCount(callee, "uses", -1) != 0 ||
		toolingActiveYAMLMappingKeyCount(callee, "run", -1) != 2 {
		t.Error("proposed callee must retain bounded inline checks and the protected-ref requirement without a third-party action")
	}
	if strings.Count(callee, "G01_DISPATCH_APP_BOT_ID") != 1 {
		t.Error("proposed callee must bind exactly one verified dispatch-App actor placeholder")
	}
	for _, forbidden := range []string{"secrets:", "with:", "actions/checkout", "container:", "services:", "docker.sock", "curl ", "wget "} {
		if strings.Contains(caller, forbidden) || strings.Contains(callee, forbidden) {
			t.Errorf("dispatch proposal must not include %q", forbidden)
		}
	}
}

func TestG01PublicDispatchWorkflowFilesAreExactAndInertUntilProtected(t *testing.T) {
	const reviewedTestWorkerCommit = "ac8314209e98298285d8a38861fed9d7ec7eb584"
	const reviewedTestWorkerBlob = "b2dc0819a8632bab6c75de72453f5c2ee5ae40f1"
	read := func(path string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join("..", filepath.FromSlash(path)))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	if _, err := os.Stat(filepath.Join("..", ".github", "workflows", "canary-public-caller.yml")); !os.IsNotExist(err) {
		t.Fatalf("development repository must not host a live canary caller; stat error = %v", err)
	}
	caller := read("experiments/g01-canary-assets/canary-public-caller.proposal.yml.template")
	callee := read(".github/workflows/canary-public-runner.yml")
	pinnedTestWorker := read("experiments/g01-canary-assets/public-test-repo/.github/workflows/canary-public-runner.yml")
	if !toolingG01CanaryWorkflowPhaseAgnostic(caller) {
		t.Error("public caller template must allow only an input-free workflow_dispatch trigger")
	}
	for _, key := range []string{"on", "permissions", "concurrency", "jobs"} {
		if count := toolingActiveYAMLMappingKeyCount(caller, key, 0); count != 1 {
			t.Errorf("public caller has %d top-level %q keys, want exactly one", count, key)
		}
	}
	callerJobs := toolingWorkflowJobs(t, caller)
	if len(callerJobs) != 1 || callerJobs["canary"] == "" {
		t.Fatalf("public caller jobs = %v, want only the canary reusable-workflow call", toolingWorkflowJobNames(callerJobs))
	}
	guardLines := []string{
		"      github.event_name == 'workflow_dispatch' &&",
		"      github.repository == '1XP-AI/gh-runnerd-public-canary' &&",
		"      github.event.repository.private == false &&",
		"      github.ref == 'refs/heads/main' &&",
		"      github.workflow_ref == '1XP-AI/gh-runnerd-public-canary/.github/workflows/canary-public-caller.yml@refs/heads/main' &&",
		"      github.workflow_sha == vars.G01_PUBLIC_CALLER_SHA &&",
		"      github.ref_protected == true &&",
		"      github.actor_id == '927149' &&",
		"      github.run_attempt == '1'",
	}
	for _, required := range guardLines {
		if !toolingHasActiveYAMLLine(callerJobs["canary"], required) {
			t.Errorf("public caller job is missing fail-closed condition %q", required)
		}
	}
	for _, required := range []string{
		"  group: g01-public-canary",
		"  cancel-in-progress: false",
		"    uses: 1XP-AI/gh-runnerd-public-canary/.github/workflows/canary-public-runner.yml@" + reviewedTestWorkerCommit,
	} {
		if !toolingHasActiveYAMLLine(caller, required) {
			t.Errorf("public caller is missing %q", required)
		}
	}
	workerPinPattern := regexp.MustCompile(`(?m)^\s+uses: 1XP-AI/gh-runnerd-public-canary/\.github/workflows/canary-public-runner\.yml@([0-9a-f]{40})$`)
	workerPin := workerPinPattern.FindStringSubmatch(caller)
	if len(workerPin) != 2 || workerPin[1] != reviewedTestWorkerCommit {
		t.Error("inert public caller template must pin the reviewed test-repository worker to its exact full commit SHA")
	}
	if strings.Contains(caller, "REVIEWED_TEST_WORKFLOW_SHA") || strings.Contains(caller, "FULL_SHA") || strings.Contains(caller, "G01_APPROVED_ACTOR_ID") {
		t.Error("inert public caller template must not retain caller or worker pin placeholders")
	}
	if !bytes.Equal([]byte(pinnedTestWorker), []byte(callee)) {
		t.Error("public test repository worker snapshot differs from the canonical worker under review")
	}
	blobHash := exec.Command("git", "hash-object", "--stdin")
	blobHash.Dir = ".."
	blobHash.Stdin = strings.NewReader(pinnedTestWorker)
	blobSHA, err := blobHash.Output()
	if err != nil {
		t.Fatalf("compute pinned public worker Git blob SHA: %v", err)
	}
	if strings.TrimSpace(string(blobSHA)) != reviewedTestWorkerBlob {
		t.Errorf("pinned public worker blob SHA = %s, want audited public-repository blob %s", strings.TrimSpace(string(blobSHA)), reviewedTestWorkerBlob)
	}

	calleeJobs := toolingWorkflowJobs(t, callee)
	if len(calleeJobs) != 1 || calleeJobs["canary"] == "" {
		t.Fatalf("public callee jobs = %v, want only canary", toolingWorkflowJobNames(calleeJobs))
	}
	if toolingActiveYAMLMappingKeyCount(callee, "on", 0) != 1 || toolingActiveYAMLMappingKeyCount(callee, "workflow_call", 2) != 1 {
		t.Error("public callee must declare only the reusable workflow trigger")
	}
	for _, required := range append(guardLines,
		"  workflow_call:",
		"permissions: {}",
		"    environment: g01-public-canary-approval",
		"      group: gh-runnerd-canary",
		"      labels: g01-0a91314103f04c8384fb6d82cb2273f7",
		"    timeout-minutes: 10",
	) {
		if !toolingHasActiveYAMLLine(callee, required) {
			t.Errorf("public callee is missing %q", required)
		}
	}
	if toolingActiveYAMLMappingKeyCount(callee, "uses", -1) != 0 || toolingActiveYAMLMappingKeyCount(callee, "run", -1) != 2 {
		t.Error("public callee must contain only two bounded inline checks and no actions")
	}
	for _, forbidden := range []string{"FULL_SHA", "G01_APPROVED_ACTOR_ID", "secrets:", "actions/checkout", "pull_request", "docker.sock", "curl ", "wget "} {
		if strings.Contains(caller, forbidden) || strings.Contains(callee, forbidden) {
			t.Errorf("active worker or caller template must not include %q", forbidden)
		}
	}
	if strings.Contains(callee, "REVIEWED_TEST_WORKFLOW_SHA") {
		t.Error("canonical worker source must not contain the caller's future pin placeholder")
	}
}

func TestG01PublicOIDCProposalScopesTokenPermissionToCanaryCall(t *testing.T) {
	read := func(name string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join("..", "experiments", "g01-canary-assets", name))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	caller := read("canary-public-caller-oidc.proposal.yml.template")
	callee := read("canary-public-runner-oidc.proposal.yml.template")
	callerJobs := toolingWorkflowJobs(t, caller)
	calleeJobs := toolingWorkflowJobs(t, callee)
	if len(callerJobs) != 1 || callerJobs["canary"] == "" || len(calleeJobs) != 1 || calleeJobs["canary"] == "" {
		t.Fatalf("OIDC proposal jobs: caller=%v callee=%v", toolingWorkflowJobNames(callerJobs), toolingWorkflowJobNames(calleeJobs))
	}
	for name, pair := range map[string]struct {
		workflow string
		job      string
	}{
		"caller": {workflow: caller, job: callerJobs["canary"]},
		"callee": {workflow: callee, job: calleeJobs["canary"]},
	} {
		if !toolingHasActiveYAMLLine(pair.workflow, "permissions: {}") {
			t.Errorf("%s proposal must deny all workflow-level token permissions", name)
		}
		if toolingActiveYAMLMappingKeyCount(pair.job, "permissions", 4) != 1 ||
			!toolingHasActiveYAMLLine(pair.job, "    permissions:") ||
			!toolingHasActiveYAMLLine(pair.job, "      id-token: write") ||
			toolingActiveYAMLMappingKeyCount(pair.job, "id-token", 6) != 1 {
			t.Errorf("%s proposal must grant only job-scoped id-token: write", name)
		}
	}
	if toolingActiveYAMLMappingKeyCount(caller, "id-token", -1) != 1 || toolingActiveYAMLMappingKeyCount(callee, "id-token", -1) != 1 {
		t.Error("each OIDC proposal must contain exactly one id-token grant")
	}
	if !toolingHasActiveYAMLLine(callerJobs["canary"], "    uses: 1XP-AI/gh-runnerd-public-canary/.github/workflows/canary-public-runner.yml@REVIEWED_OIDC_WORKER_SHA") {
		t.Error("OIDC caller proposal must pin its reviewed reusable callee by full-SHA placeholder")
	}
	if strings.Count(caller, "REVIEWED_OIDC_WORKER_SHA") != 1 ||
		!toolingHasActiveYAMLLine(callee, "  workflow_call:") ||
		!toolingHasActiveYAMLLine(calleeJobs["canary"], "    environment: g01-public-canary-approval") ||
		!toolingHasActiveYAMLLine(calleeJobs["canary"], "      group: gh-runnerd-canary") {
		t.Error("OIDC proposal must retain the protected approval and dedicated public runner path")
	}
	for _, forbidden := range []string{"secrets:", "actions/checkout", "pull_request", "docker.sock", "curl ", "wget "} {
		if strings.Contains(caller, forbidden) || strings.Contains(callee, forbidden) {
			t.Errorf("OIDC proposals must not include %q", forbidden)
		}
	}
}

func TestToolingG01CanaryPhaseDetectorHandlesQuotedKeysAndComments(t *testing.T) {
	workflowDispatchJobWithoutTrigger := `on:
  push:
jobs:
  workflow_dispatch:
    runs-on: ubuntu-latest
    steps: []`
	if toolingG01CanaryWorkflowPhaseAgnostic(workflowDispatchJobWithoutTrigger) {
		t.Error("G01 canary contract accepted a job identifier as a workflow_dispatch trigger")
	}

	for _, test := range []struct {
		name     string
		triggers string
	}{
		{name: "push before dispatch", triggers: "  push:\n  workflow_dispatch:\n"},
		{name: "push after dispatch", triggers: "  workflow_dispatch:\n  push:\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			workflow := "on:\n" + test.triggers + "jobs:\n  canary:\n    runs-on: ubuntu-latest"
			if toolingG01CanaryWorkflowPhaseAgnostic(workflow) {
				t.Error("G01 canary contract accepted an automatic push trigger alongside workflow_dispatch")
			}
		})
	}

	for _, test := range []struct {
		name     string
		workflow string
	}{
		{
			name:     "duplicate on mappings adjacent",
			workflow: "on:\n  workflow_dispatch:\non:\n  push:\n",
		},
		{
			name:     "duplicate on mapping after jobs",
			workflow: "on:\n  workflow_dispatch:\njobs:\n  canary: {}\non:\n  push:\n",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			if toolingG01CanaryWorkflowPhaseAgnostic(test.workflow) {
				t.Error("G01 canary contract accepted a duplicate top-level on mapping")
			}
		})
	}

	aliasedTopLevelOn := `name: &event_key on
on:
  workflow_dispatch:
*event_key:
  push:
jobs:
  canary: {}`
	if toolingG01CanaryWorkflowPhaseAgnostic(aliasedTopLevelOn) {
		t.Error("G01 canary contract accepted an aliased top-level automatic trigger")
	}

	anchoredTopLevelOn := "&event_key on:\n  push:\non:\n  workflow_dispatch:\n"
	if toolingG01CanaryWorkflowPhaseAgnostic(anchoredTopLevelOn) {
		t.Error("G01 canary contract accepted an anchored top-level automatic trigger")
	}

	explicitTopLevelOn := "? on\n:\n  push:\non:\n  workflow_dispatch:\n"
	if toolingG01CanaryWorkflowPhaseAgnostic(explicitTopLevelOn) {
		t.Error("G01 canary contract accepted an explicit-key automatic trigger")
	}

	nestedExplicitNeeds := `on:
  workflow_dispatch:
jobs:
  canary:
    needs: approval
    ? needs
    : []`
	if toolingG01CanaryWorkflowPhaseAgnostic(nestedExplicitNeeds) {
		t.Error("G01 canary contract accepted an explicit-key duplicate of a protected job field")
	}

	bomManualOn := "\uFEFFon:\n  workflow_dispatch:\n"
	if !toolingG01CanaryWorkflowPhaseAgnostic(bomManualOn) {
		t.Error("G01 canary contract rejected a UTF-8 BOM before the manual trigger")
	}

	bomDuplicateOn := "\uFEFFon:\n  push:\non:\n  workflow_dispatch:\n"
	if toolingG01CanaryWorkflowPhaseAgnostic(bomDuplicateOn) {
		t.Error("G01 canary contract accepted an automatic trigger hidden behind a UTF-8 BOM")
	}

	quotedPhaseInput := `on:
  workflow_dispatch:
    inputs:
      "phase":
        required: true
        type: choice`
	if toolingG01CanaryWorkflowPhaseAgnostic(quotedPhaseInput) {
		t.Error("G01 canary contract accepted a quoted phase input key")
	}

	escapedQuotedPhaseInput := `on:
  workflow_dispatch:
    "inp\u0075ts":
      phase:
        required: true
        type: choice`
	if toolingG01CanaryWorkflowPhaseAgnostic(escapedQuotedPhaseInput) {
		t.Error("G01 canary contract accepted a YAML-escaped quoted inputs key")
	}

	explicitPhaseInputKey := `on:
  workflow_dispatch:
    ? inputs
    :
      phase:
        required: true
        type: choice`
	if toolingG01CanaryWorkflowPhaseAgnostic(explicitPhaseInputKey) {
		t.Error("G01 canary contract accepted a phase input with an explicit YAML mapping key")
	}

	mergedPhaseInputs := `on:
  workflow_call: &shared_phase_inputs
    inputs:
      phase:
        required: true
        type: string
  workflow_dispatch:
    <<: *shared_phase_inputs`
	if toolingG01CanaryWorkflowPhaseAgnostic(mergedPhaseInputs) {
		t.Error("G01 canary contract accepted phase inputs merged through a YAML alias")
	}

	aliasedPhaseInputKey := `name: &phase_input_key inputs
on:
  workflow_dispatch:
    *phase_input_key:
      phase:
        required: true
        type: choice`
	if toolingG01CanaryWorkflowPhaseAgnostic(aliasedPhaseInputKey) {
		t.Error("G01 canary contract accepted a phase input whose YAML mapping key is an alias")
	}

	deeplyIndentedPhaseInput := `on:
  workflow_dispatch:
      inputs:
        phase:
          required: true
          type: choice`
	if toolingG01CanaryWorkflowPhaseAgnostic(deeplyIndentedPhaseInput) {
		t.Error("G01 canary contract accepted a phase input at a valid non-default indentation")
	}

	commentedInterpolation := `# run-name: G01 ${{ inputs.phase }}
on:
  workflow_dispatch:`
	if !toolingG01CanaryWorkflowPhaseAgnostic(commentedInterpolation) {
		t.Error("G01 canary contract treated a commented phase interpolation as active YAML")
	}

	quotedScalarInterpolation := `run-name: "G01 # ${{ inputs.phase }}"
on:
  workflow_dispatch:`
	if toolingG01CanaryWorkflowPhaseAgnostic(quotedScalarInterpolation) {
		t.Error("G01 canary contract missed phase interpolation after # inside a quoted scalar")
	}

	blockScalarInterpolation := `on:
  workflow_dispatch:
run: |
  # ${{ inputs.phase }}`
	if toolingG01CanaryWorkflowPhaseAgnostic(blockScalarInterpolation) {
		t.Error("G01 canary contract missed phase interpolation inside a YAML block scalar")
	}

	nestedBraceInterpolation := `run-name: ${{ format('{0}', inputs.phase) }}
on:
  workflow_dispatch:`
	if toolingG01CanaryWorkflowPhaseAgnostic(nestedBraceInterpolation) {
		t.Error("G01 canary contract missed a phase reference after a nested expression brace")
	}

	bracketStyleContextInterpolation := `run-name: ${{ github['event']['inputs']['phase'] }}
on:
  workflow_dispatch:`
	if toolingG01CanaryWorkflowPhaseAgnostic(bracketStyleContextInterpolation) {
		t.Error("G01 canary contract missed a phase reference through bracket-style context paths")
	}

	multilineInterpolation := `run-name: "${{
  inputs.phase
}}"
on:
  workflow_dispatch:`
	if toolingG01CanaryWorkflowPhaseAgnostic(multilineInterpolation) {
		t.Error("G01 canary contract missed a phase interpolation folded across quoted YAML lines")
	}

	multilineQuotedCommentInterpolation := `run-name: "G01
  # ${{ inputs.phase }}"
on:
  workflow_dispatch:`
	if toolingG01CanaryWorkflowPhaseAgnostic(multilineQuotedCommentInterpolation) {
		t.Error("G01 canary contract treated a comment marker inside a multiline quoted scalar as YAML comment")
	}

	stringLiteralOnly := `run-name: ${{ format('{0}', 'inputs.phase') }}
on:
  workflow_dispatch:`
	if !toolingG01CanaryWorkflowPhaseAgnostic(stringLiteralOnly) {
		t.Error("G01 canary contract treated a string literal as a phase reference")
	}
}

func toolingG01CanaryActiveYAMLLine(line string) string {
	var quote byte
	var escaped bool
	return toolingG01CanaryActiveYAMLLineWithQuoteState(line, &quote, &escaped)
}

func toolingG01CanaryActiveYAMLLineWithQuoteState(line string, quote *byte, escaped *bool) string {
	line = strings.TrimRight(line, "\r\n")
	for i := 0; i < len(line); i++ {
		current := line[i]
		if *quote == '"' {
			if *escaped {
				*escaped = false
				continue
			}
			switch current {
			case '\\':
				*escaped = true
			case '"':
				*quote = 0
			}
			continue
		}
		if *quote == '\'' {
			if current == '\'' {
				if i+1 < len(line) && line[i+1] == '\'' {
					i++
					continue
				}
				*quote = 0
			}
			continue
		}

		switch current {
		case '"':
			if i == 0 || strings.ContainsRune(" \t:[{,-", rune(line[i-1])) {
				*quote = '"'
			}
		case '\'':
			if i == 0 || strings.ContainsRune(" \t:[{,-", rune(line[i-1])) {
				*quote = '\''
			}
		case '#':
			if i == 0 || line[i-1] == ' ' || line[i-1] == '\t' {
				return strings.TrimRight(line[:i], " \t")
			}
		}
	}
	return strings.TrimRight(line, " \t")
}

func toolingG01CanaryBlockScalarIndicator(line string) bool {
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return false
	}
	indicator := fields[len(fields)-1]
	if indicator[0] != '|' && indicator[0] != '>' {
		return false
	}
	for _, char := range indicator[1:] {
		if char != '+' && char != '-' && (char < '0' || char > '9') {
			return false
		}
	}
	return true
}

func toolingG01CanaryWordByte(char byte) bool {
	return char == '_' || char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z' || char >= '0' && char <= '9'
}

func toolingG01CanaryExpressionPathSegment(expression string, start int, segment string) (int, bool) {
	for start < len(expression) && (expression[start] == ' ' || expression[start] == '\t' || expression[start] == '\n') {
		start++
	}
	if start < len(expression) && expression[start] == '.' {
		start++
		for start < len(expression) && (expression[start] == ' ' || expression[start] == '\t' || expression[start] == '\n') {
			start++
		}
		end := start + len(segment)
		if end > len(expression) || expression[start:end] != segment || (end < len(expression) && toolingG01CanaryWordByte(expression[end])) {
			return start, false
		}
		return end, true
	}
	if start < len(expression) && expression[start] == '[' {
		start++
		for start < len(expression) && (expression[start] == ' ' || expression[start] == '\t' || expression[start] == '\n') {
			start++
		}
		value, end, ok := toolingG01CanaryReadExpressionString(expression, start)
		if !ok || value != segment {
			return start, false
		}
		for end < len(expression) && (expression[end] == ' ' || expression[end] == '\t' || expression[end] == '\n') {
			end++
		}
		if end >= len(expression) || expression[end] != ']' {
			return end, false
		}
		return end + 1, true
	}
	return start, false
}

func toolingG01CanaryGitHubEventInputPhase(expression string, start int) bool {
	const context = "github"
	if !strings.HasPrefix(expression[start:], context) {
		return false
	}
	next := start + len(context)
	if next < len(expression) && toolingG01CanaryWordByte(expression[next]) {
		return false
	}
	for _, segment := range []string{"event", "inputs", "phase"} {
		var ok bool
		next, ok = toolingG01CanaryExpressionPathSegment(expression, next, segment)
		if !ok {
			return false
		}
	}
	return true
}

func toolingG01CanaryReadExpressionString(source string, start int) (string, int, bool) {
	if start >= len(source) || (source[start] != '\'' && source[start] != '"') {
		return "", start, false
	}
	quote := source[start]
	var value strings.Builder
	for i := start + 1; i < len(source); {
		char := source[i]
		if quote == '"' && char == '\\' && i+1 < len(source) {
			value.WriteByte(source[i+1])
			i += 2
			continue
		}
		if char == quote {
			if quote == '\'' && i+1 < len(source) && source[i+1] == '\'' {
				value.WriteByte('\'')
				i += 2
				continue
			}
			return value.String(), i + 1, true
		}
		value.WriteByte(char)
		i++
	}
	return "", len(source), false
}

func toolingG01CanaryExpressionReferencesPhase(expression string) bool {
	for i := 0; i < len(expression); {
		if expression[i] == '\'' || expression[i] == '"' {
			_, next, ok := toolingG01CanaryReadExpressionString(expression, i)
			if !ok {
				return false
			}
			i = next
			continue
		}
		if (i == 0 || !toolingG01CanaryWordByte(expression[i-1])) && toolingG01CanaryGitHubEventInputPhase(expression, i) {
			return true
		}
		if !strings.HasPrefix(expression[i:], "inputs") || (i > 0 && toolingG01CanaryWordByte(expression[i-1])) {
			i++
			continue
		}
		next := i + len("inputs")
		if next < len(expression) && toolingG01CanaryWordByte(expression[next]) {
			i++
			continue
		}
		for next < len(expression) && (expression[next] == ' ' || expression[next] == '\t' || expression[next] == '\n') {
			next++
		}
		if next < len(expression) && expression[next] == '.' {
			next++
			for next < len(expression) && (expression[next] == ' ' || expression[next] == '\t' || expression[next] == '\n') {
				next++
			}
			phaseEnd := next + len("phase")
			if phaseEnd <= len(expression) && expression[next:phaseEnd] == "phase" && (phaseEnd == len(expression) || !toolingG01CanaryWordByte(expression[phaseEnd])) {
				return true
			}
		} else if next < len(expression) && expression[next] == '[' {
			next++
			for next < len(expression) && (expression[next] == ' ' || expression[next] == '\t' || expression[next] == '\n') {
				next++
			}
			value, afterValue, ok := toolingG01CanaryReadExpressionString(expression, next)
			if ok && value == "phase" {
				next = afterValue
				for next < len(expression) && (expression[next] == ' ' || expression[next] == '\t' || expression[next] == '\n') {
					next++
				}
				if next < len(expression) && expression[next] == ']' {
					return true
				}
			}
		}
		i++
	}
	return false
}

func toolingG01CanaryExpressionEnd(line string, start int) int {
	for i := start; i < len(line); {
		if line[i] == '\'' || line[i] == '"' {
			_, next, ok := toolingG01CanaryReadExpressionString(line, i)
			if !ok {
				return -1
			}
			i = next
			continue
		}
		if line[i] == '}' && i+1 < len(line) && line[i+1] == '}' {
			return i
		}
		i++
	}
	return -1
}

func toolingG01CanaryLineHasPhaseInterpolation(line string) bool {
	for offset := 0; offset < len(line); {
		start := strings.Index(line[offset:], "${{")
		if start < 0 {
			return false
		}
		bodyStart := offset + start + len("${{")
		bodyEnd := toolingG01CanaryExpressionEnd(line, bodyStart)
		if bodyEnd < 0 {
			return toolingG01CanaryExpressionReferencesPhase(line[bodyStart:])
		}
		if toolingG01CanaryExpressionReferencesPhase(line[bodyStart:bodyEnd]) {
			return true
		}
		offset = bodyEnd + len("}}")
	}
	return false
}

func toolingG01CanaryHasPhaseInterpolation(workflow string) bool {
	blockIndent := -1
	var yamlQuote byte
	var yamlEscaped bool
	var activeDocument strings.Builder
	for _, rawLine := range strings.Split(workflow, "\n") {
		line := strings.TrimRight(rawLine, "\r\n")
		indent := len(line) - len(strings.TrimLeft(line, " "))
		if blockIndent >= 0 {
			if strings.TrimSpace(line) == "" || indent > blockIndent {
				activeDocument.WriteString(line)
				activeDocument.WriteByte('\n')
				continue
			}
			blockIndent = -1
		}

		activeLine := toolingG01CanaryActiveYAMLLineWithQuoteState(line, &yamlQuote, &yamlEscaped)
		activeDocument.WriteString(activeLine)
		activeDocument.WriteByte('\n')
		if toolingG01CanaryBlockScalarIndicator(activeLine) {
			blockIndent = indent
		}
	}
	return toolingG01CanaryLineHasPhaseInterpolation(activeDocument.String())
}

func toolingYAMLDirectMappingLines(document, parent string) []string {
	parentIndent := -1
	var entries []string
	for _, rawLine := range strings.Split(document, "\n") {
		line := toolingActiveYAMLLine(rawLine)
		if strings.TrimSpace(line) == "" {
			continue
		}
		indent := len(line) - len(strings.TrimLeft(line, " "))
		if parentIndent < 0 {
			if indent == 0 && strings.TrimSpace(line) == parent+":" {
				parentIndent = indent
			}
			continue
		}
		if indent <= parentIndent {
			break
		}
		if indent == parentIndent+2 {
			entries = append(entries, strings.TrimSpace(line))
		}
	}
	return entries
}

func toolingManualWorkflowDispatchOnly(workflow string) bool {
	events := toolingYAMLDirectMappingLines(workflow, "on")
	if len(events) != 1 {
		return false
	}
	key, _, found := strings.Cut(events[0], ":")
	return found && strings.TrimSpace(key) == "workflow_dispatch"
}

func toolingPRWorkflowCancelsInProgress(workflow string) bool {
	for _, entry := range toolingYAMLDirectMappingLines(workflow, "concurrency") {
		key, value, found := strings.Cut(entry, ":")
		if found && strings.TrimSpace(key) == "cancel-in-progress" && strings.TrimSpace(value) == "true" {
			return true
		}
	}
	return false
}

func TestToolingPublicWorkflowTriggersRequireManualDispatchOnly(t *testing.T) {
	cases := []struct {
		name     string
		workflow string
		want     bool
	}{
		{name: "manual only", workflow: "name: Public CI\non:\n  workflow_dispatch:", want: true},
		{name: "push", workflow: "name: Public CI\non:\n  push:\n  workflow_dispatch:", want: false},
		{name: "pull request", workflow: "name: Public CI\non:\n  pull_request:\n  workflow_dispatch:", want: false},
		{name: "schedule", workflow: "name: Public CI\non:\n  workflow_dispatch:\n  schedule:\n    - cron: '0 0 * * *'", want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := toolingManualWorkflowDispatchOnly(tc.workflow); got != tc.want {
				t.Fatalf("manual-only trigger validation = %t, want %t", got, tc.want)
			}
		})
	}
}

func TestToolingPRWorkflowCancellationIgnoresCommentedTrue(t *testing.T) {
	workflow := `name: Pull Request Checks
concurrency:
  group: pr-checks
  # cancel-in-progress: true
  cancel-in-progress: false`
	if toolingPRWorkflowCancelsInProgress(workflow) {
		t.Fatal("PR quick cancellation contract accepted commented true with active false")
	}
}

func toolingWorkflowSequenceItems(t *testing.T, block, key string) []string {
	t.Helper()
	marker := "    " + key + ":"
	lines := strings.Split(block, "\n")
	start := -1
	for i, line := range lines {
		if toolingActiveYAMLLine(line) == marker {
			start = i + 1
			break
		}
	}
	if start < 0 {
		t.Fatalf("workflow block is missing %q sequence", key)
	}
	var items []string
	for _, line := range lines[start:] {
		line = toolingActiveYAMLLine(line)
		if strings.TrimSpace(line) == "" {
			continue
		}
		indent := len(line) - len(strings.TrimLeft(line, " "))
		if indent <= 4 {
			break
		}
		if strings.HasPrefix(line, "      - ") {
			items = append(items, strings.Trim(strings.TrimPrefix(line, "      - "), "'\""))
		}
	}
	if len(items) == 0 {
		t.Fatalf("workflow %q sequence is empty", key)
	}
	return items
}

func TestToolingWorkflowSequenceItemsIgnoresCommentedYAML(t *testing.T) {
	block := `#     branches:
#       - fake-commented-branch
    branches:
      - main
      # - fake-commented-item
      - release
    paths:
      - "**.go"`

	got := toolingWorkflowSequenceItems(t, block, "branches")
	if strings.Join(got, ",") != "main,release" {
		t.Fatalf("workflow branches = %v, want [main release]", got)
	}
}

func TestToolingActiveYAMLLineIgnoresComments(t *testing.T) {
	fixture := `#   workflow_dispatch:
  workflow_dispatch: # active manual trigger
#   cancel-in-progress: true
  cancel-in-progress: false # preserve active run`
	for _, line := range []string{"  workflow_dispatch:", "  cancel-in-progress: false"} {
		if !toolingHasActiveYAMLLine(fixture, line) {
			t.Errorf("active YAML line %q was not found", line)
		}
	}
	for _, line := range []string{"  cancel-in-progress: true", "  workflow_dispatch: # commented out"} {
		if toolingHasActiveYAMLLine("#"+line, line) {
			t.Errorf("commented YAML line %q was treated as active", line)
		}
	}
}

func toolingContainsString(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}

// Check only this fixed hosted dispatcher; caller-supplied target selection is
// deliberately unsupported. Keep the executable recipes covered by Make traces.
func toolingRootWorkflowPartitions(root, checks string) error {
	const strategy = `    strategy:
      fail-fast: false
      max-parallel: 2
      matrix:
        include:
          - mode: normal
            partition: core
            target: test-core
          - mode: race
            partition: core
            target: test-race-core
          - mode: normal
            partition: fixtures
            target: test-fixtures
          - mode: race
            partition: fixtures
            target: test-race-fixtures
`
	start := strings.Index(root, "    strategy:\n")
	end := strings.Index(root, "    env:\n")
	if start < 0 || end <= start || root[start:end] != strategy {
		return errors.New("root strategy must contain exactly four fixed normal/race core/fixtures targets, fail-fast false and max-parallel 2")
	}
	const condition = "        if: ${{ matrix.mode == 'normal' && matrix.partition == 'core' }}"
	want := map[string]string{
		"make toolchain": condition, "make build": condition,
		"make fmt-check": condition, "make vet": condition,
		`make "${{ matrix.target }}"`: "",
		"make fuzz-smoke":             condition, "make deps": condition, "make licenses": condition,
	}
	seen := make(map[string]bool)
	var stepIf, run string
	finish := func() error {
		if run == "" {
			if stepIf != "" {
				return errors.New("unexpected conditional root setup step")
			}
			return nil
		}
		expected, ok := want[run]
		if !ok || seen[run] || stepIf != expected {
			return errors.New("root step target/condition must execute each fixed check exactly once")
		}
		seen[run] = true
		return nil
	}
	for _, raw := range strings.Split(root, "\n") {
		line := toolingActiveYAMLLine(raw)
		if strings.Contains(line, "continue-on-error:") || strings.HasPrefix(line, "    if:") {
			return errors.New("every root partition must remain required")
		}
		if strings.HasPrefix(line, "      - name:") {
			if err := finish(); err != nil {
				return err
			}
			stepIf, run = "", ""
		}
		if strings.HasPrefix(line, "        if:") {
			stepIf = line
		}
		if strings.HasPrefix(line, "        run:") {
			run = strings.TrimPrefix(line, "        run: ")
		}
	}
	if err := finish(); err != nil {
		return err
	}
	if len(seen) != len(want) {
		return errors.New("root partition dispatcher omits required checks")
	}
	for _, line := range []string{
		"    needs: [root, offline, vuln]", "    if: ${{ always() }}",
		"      ROOT_RESULT: ${{ needs.root.result }}", "      OFFLINE_RESULT: ${{ needs.offline.result }}", "      VULN_RESULT: ${{ needs.vuln.result }}",
		`          for result in "$ROOT_RESULT" "$OFFLINE_RESULT" "$VULN_RESULT"; do`,
	} {
		if !toolingHasActiveYAMLLine(checks, line) {
			return errors.New("aggregate must require and inspect the entire root/offline matrices and vulnerability job")
		}
	}
	if strings.Contains(checks, "continue-on-error:") {
		return errors.New("aggregate must remain required")
	}
	return nil
}

func TestPublicWorkflowRootPartitionsRejectMutations(t *testing.T) {
	data, err := os.ReadFile("../.github/workflows/ci.yml")
	if err != nil {
		t.Fatal(err)
	}
	jobs := toolingWorkflowJobs(t, string(data))
	root, checks := jobs["root"], jobs["checks"]
	if err := toolingRootWorkflowPartitions(root, checks); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, before, after string
		aggregate           bool
	}{
		{"missing row", "          - mode: race\n            partition: fixtures\n            target: test-race-fixtures\n", "", false},
		{"duplicate row", "          - mode: race\n            partition: fixtures\n            target: test-race-fixtures\n", "          - mode: normal\n            partition: fixtures\n            target: test-fixtures\n", false},
		{"wrong mode", "          - mode: race", "          - mode: normal", false},
		{"wrong target", "target: test-race-core", "target: test-core", false},
		{"extra row", "    env:\n", "          - mode: normal\n            partition: core\n            target: test-core\n    env:\n", false},
		{"raised peak", "max-parallel: 2", "max-parallel: 3", false},
		{"cancel siblings", "fail-fast: false", "fail-fast: true", false},
		{"skip root", "    runs-on:", "    if: false\n    runs-on:", false},
		{"ignore root failure", "    runs-on:", "    continue-on-error: true\n    runs-on:", false},
		{"skip partition step", `        run: make "${{ matrix.target }}"`, "        if: false\n" + `        run: make "${{ matrix.target }}"`, false},
		{"ignore step failure", `        run: make "${{ matrix.target }}"`, "        continue-on-error: true\n" + `        run: make "${{ matrix.target }}"`, false},
		{"auxiliary duplicated", "matrix.mode == 'normal' && matrix.partition == 'core'", "matrix.mode == 'normal'", false},
		{"full suite duplicated", `make "${{ matrix.target }}"`, "make test", false},
		{"omit root need", "needs: [root, offline, vuln]", "needs: [offline, vuln]", true},
		{"omit offline need", "needs: [root, offline, vuln]", "needs: [root, vuln]", true},
		{"omit vulnerability need", "needs: [root, offline, vuln]", "needs: [root, offline]", true},
		{"omit root result", "ROOT_RESULT: ${{ needs.root.result }}", "ROOT_RESULT: success", true},
		{"omit root loop", `"$ROOT_RESULT" "$OFFLINE_RESULT"`, `"$OFFLINE_RESULT"`, true},
		{"omit offline loop", `"$ROOT_RESULT" "$OFFLINE_RESULT"`, `"$ROOT_RESULT"`, true},
		{"omit vulnerability loop", ` "$VULN_RESULT"; do`, "; do", true},
		{"skip aggregate", "if: ${{ always() }}", "if: ${{ success() }}", true},
		{"ignore aggregate failure", "    runs-on:", "    continue-on-error: true\n    runs-on:", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, c := root, checks
			if tc.aggregate {
				c = strings.Replace(c, tc.before, tc.after, 1)
			} else {
				r = strings.Replace(r, tc.before, tc.after, 1)
			}
			if r == root && c == checks {
				t.Fatal("mutation did not change fixture")
			}
			t.Logf("mutated root + newline + checks sha256=%x", sha256.Sum256([]byte(r+"\n"+c)))
			if toolingRootWorkflowPartitions(r, c) == nil {
				t.Fatal("unsafe workflow mutation accepted")
			}
		})
	}
}

func TestPublicWorkflowCapacityContract(t *testing.T) {
	workflowData, err := os.ReadFile("../.github/workflows/ci.yml")
	if err != nil {
		t.Fatal(err)
	}
	workflow := string(workflowData)
	if !toolingManualWorkflowDispatchOnly(workflow) {
		t.Fatal("Public CI must allow manual workflow_dispatch only")
	}
	if toolingActiveYAMLLineStart(workflow, "  push:") >= 0 || toolingActiveYAMLLineStart(workflow, "  pull_request:") >= 0 {
		t.Fatal("Public CI must not start automatically on pushes or pull requests")
	}

	concurrencyStart := toolingActiveYAMLLineStart(workflow, "concurrency:")
	jobsStart := toolingActiveYAMLLineStart(workflow, "jobs:")
	if concurrencyStart < 0 || jobsStart <= concurrencyStart {
		t.Fatal("Public CI is missing its workflow concurrency block")
	}
	concurrency := workflow[concurrencyStart:jobsStart]
	if !toolingHasActiveYAMLLine(concurrency, "  group: public-ci-${{ github.workflow }}-${{ github.ref }}") {
		t.Error("Public CI must preserve its workflow/ref concurrency group")
	}
	if !toolingHasActiveYAMLLine(concurrency, "  cancel-in-progress: false") {
		t.Error("Public CI must not cancel an active run when a newer main push arrives")
	}
	if regexp.MustCompile(`(?m)^\s+queue:`).MatchString(concurrency) {
		t.Error("Public CI must keep the default one-running/one-pending concurrency queue")
	}

	jobs := toolingWorkflowJobs(t, workflow)
	requiredJobs := []string{"root", "offline", "vuln", "checks"}
	for _, job := range requiredJobs {
		if _, ok := jobs[job]; !ok {
			t.Fatalf("workflow is missing required job %q; got jobs %v", job, toolingWorkflowJobNames(jobs))
		}
	}
	if len(jobs) != len(requiredJobs) {
		t.Fatalf("workflow has unexpected jobs: %v", toolingWorkflowJobNames(jobs))
	}

	commands := []string{
		"toolchain",
		"build",
		"fmt-check",
		"vet",
		"fuzz-smoke",
		"deps",
		"licenses",
		"experiments",
		"vuln",
	}
	for _, command := range commands {
		pattern := regexp.MustCompile(`(?m)^\s*run: make ` + regexp.QuoteMeta(command) + `$`)
		if got := len(pattern.FindAllString(workflow, -1)); got != 1 {
			t.Errorf("make %s appears %d times in hosted workflow, want exactly once", command, got)
		}
	}
	for _, command := range []string{"toolchain", "build", "fmt-check", "vet", "fuzz-smoke", "deps", "licenses"} {
		if !strings.Contains(jobs["root"], "run: make "+command) {
			t.Errorf("root job omits make %s", command)
		}
	}
	if err := toolingRootWorkflowPartitions(jobs["root"], jobs["checks"]); err != nil {
		t.Error(err)
	}
	if !strings.Contains(jobs["offline"], "run: make experiments") {
		t.Error("offline job omits make experiments")
	}
	for _, module := range []string{"experiments/g01-scaleset", "experiments/g02-auth", "experiments/r1-credentials"} {
		if !strings.Contains(jobs["offline"], module) {
			t.Errorf("offline matrix omits %s", module)
		}
	}
	if !strings.Contains(jobs["offline"], "OFFLINE_EXPERIMENT_MODULE: ${{ matrix.module }}") {
		t.Error("offline matrix does not select its module")
	}
	const offlineMatrix = `      matrix:
        include:
          - module: experiments/g01-scaleset
            profile: core
          - module: experiments/g01-scaleset
            profile: jit
          - module: experiments/g02-auth
            profile: all
          - module: experiments/r1-credentials
            profile: all
`
	offline := jobs["offline"]
	matrixStart := strings.Index(offline, "      matrix:\n")
	envStart := strings.Index(offline, "    env:\n")
	if matrixStart < 0 || envStart < matrixStart || offline[matrixStart:envStart] != offlineMatrix {
		t.Error("offline matrix must contain exactly G01 core/jit, G02 all, and R1 all")
	}
	for _, line := range []string{
		"    name: Offline experiment checks (${{ matrix.module }}, ${{ matrix.profile }})",
		"      max-parallel: 3", "      fail-fast: false",
		"      OFFLINE_EXPERIMENT_PROFILE: ${{ matrix.profile }}",
	} {
		if !toolingHasActiveYAMLLine(offline, line) {
			t.Errorf("offline job must preserve %q", line)
		}
	}
	if strings.Contains(offline, "continue-on-error:") || strings.Contains(offline, "    if:") {
		t.Error("every offline matrix row must remain required")
	}
	if !strings.Contains(jobs["vuln"], "run: make vuln") {
		t.Error("vulnerability job omits make vuln")
	}

	const (
		checkout = "uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1"
		setupGo  = "uses: actions/setup-go@b7ad1dad31e06c5925ef5d2fc7ad053ef454303e"
		mainHead = "ref: ${{ github.sha }}"
	)
	for _, job := range []string{"root", "offline", "vuln"} {
		block := jobs[job]
		timeout := "timeout-minutes: 15"
		if job == "offline" {
			timeout = "timeout-minutes: 20"
		}
		for _, required := range []string{checkout, setupGo, timeout, "persist-credentials: false", "cache: false", mainHead, "runs-on: ubuntu-24.04", "GOTOOLCHAIN: go1.27.4", `GOEXPERIMENT: ""`, "go-version-file: go.mod"} {
			if !strings.Contains(block, required) {
				t.Errorf("job %s is missing %q", job, required)
			}
		}
	}
	if !strings.Contains(workflow, "permissions:\n  contents: read") {
		t.Error("hosted workflow must grant only read-only contents permission")
	}
	for _, forbidden := range []string{
		"contents: write",
		"pull_request_target:",
		"self-hosted",
		"secrets.",
		"actions/cache@",
	} {
		if strings.Contains(workflow, forbidden) {
			t.Errorf("hosted workflow contains forbidden %q", forbidden)
		}
	}
	aggregator := jobs["checks"]
	if !strings.Contains(aggregator, "name: Go checks") {
		t.Error("required public check name Go checks is not preserved")
	}
	if !strings.Contains(aggregator, "needs: [root, offline, vuln]") {
		t.Error("Go checks aggregator does not depend on every required job")
	}
	if !strings.Contains(aggregator, "if: ${{ always() }}") {
		t.Error("Go checks aggregator must inspect dependencies after failure, cancellation, or skip")
	}
	for _, job := range []string{"root", "offline", "vuln"} {
		if !strings.Contains(aggregator, "needs."+job+".result") {
			t.Errorf("Go checks aggregator does not inspect %s result", job)
		}
	}
	if !strings.Contains(aggregator, `[ "$result" != success ]`) || !strings.Contains(aggregator, "exit 1") {
		t.Error("Go checks aggregator does not fail when a required job is not successful")
	}
	if strings.Contains(aggregator, "continue-on-error: true") {
		t.Error("Go checks aggregator must not ignore a required-job failure")
	}
	if !strings.Contains(aggregator, "timeout-minutes: 15") {
		t.Error("Go checks aggregator must remain bounded to 15 minutes")
	}
	aggregatorScript := toolingWorkflowRunScript(t, aggregator)
	for _, tc := range []struct {
		name                string
		root, offline, vuln string
		succeeds            bool
	}{
		{name: "all success", root: "success", offline: "success", vuln: "success", succeeds: true},
		{name: "root failure", root: "failure", offline: "success", vuln: "success", succeeds: false},
		{name: "root partition cancellation", root: "cancelled", offline: "success", vuln: "success", succeeds: false},
		{name: "offline cancellation", root: "success", offline: "cancelled", vuln: "success", succeeds: false},
		{name: "vulnerability skipped", root: "success", offline: "success", vuln: "skipped", succeeds: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, err := toolingRun(t, t.TempDir(), []string{
				"ROOT_RESULT=" + tc.root,
				"OFFLINE_RESULT=" + tc.offline,
				"VULN_RESULT=" + tc.vuln,
			}, "bash", "-c", aggregatorScript)
			if got := err == nil; got != tc.succeeds {
				t.Fatalf("aggregator status with root=%s offline=%s vuln=%s: success=%t err=%v output=%s", tc.root, tc.offline, tc.vuln, got, err, out)
			}
		})
	}
	for _, dependency := range []string{"ROOT_RESULT", "OFFLINE_RESULT", "VULN_RESULT"} {
		for _, state := range []string{"", "failure", "cancelled", "skipped", "pending"} {
			env := []string{"ROOT_RESULT=success", "OFFLINE_RESULT=success", "VULN_RESULT=success", dependency + "=" + state}
			if out, err := toolingRun(t, t.TempDir(), env, "bash", "-c", aggregatorScript); err == nil {
				t.Errorf("aggregate accepted %s=%q: %s", dependency, state, out)
			}
		}
	}

}

func toolingPRWorkflowToolchain(t *testing.T, workflow string) string {
	t.Helper()
	quickJob, ok := toolingWorkflowJobs(t, workflow)["quick"]
	if !ok {
		t.Fatal("PR workflow is missing the quick job")
	}
	toolchain := regexp.MustCompile(`(?m)^[ \t]+GOTOOLCHAIN:[ \t]*([^ \t#]+)[ \t]*$`).FindStringSubmatch(quickJob)
	if len(toolchain) != 2 {
		t.Fatal("could not extract the PR quick workflow toolchain pin")
	}
	return toolchain[1]
}

func TestToolingPRWorkflowToolchainIsScopedToQuickJob(t *testing.T) {
	workflow := "jobs:\n  setup:\n    env:\n      GOTOOLCHAIN: go1.27.3\n  quick:\n    env:\n      GOTOOLCHAIN: go1.27.4\n  release:\n    env:\n      GOTOOLCHAIN: go1.28.1\n"
	if got := toolingPRWorkflowToolchain(t, workflow); got != "go1.27.4" {
		t.Fatalf("PR quick workflow toolchain = %q, want quick job pin go1.27.4", got)
	}
}

func TestPullRequestQuickWorkflowContract(t *testing.T) {
	workflowData, err := os.ReadFile("../.github/workflows/pr-fast.yml")
	if err != nil {
		t.Fatal(err)
	}
	workflow := string(workflowData)
	if !toolingManualWorkflowDispatchOnly(workflow) {
		t.Error("PR quick workflow must allow manual workflow_dispatch only")
	}
	if toolingActiveYAMLLineStart(workflow, "  pull_request:") >= 0 || toolingActiveYAMLLineStart(workflow, "  push:") >= 0 {
		t.Error("PR quick workflow must not start automatically")
	}
	orderedSteps := []string{
		"- name: Require trusted workflow ref",
		"- name: Validate dispatch inputs",
		"- name: Check out source",
		"- name: Confirm exact open PR candidate",
		"- name: Determine validation scope",
	}
	stepIndexes := make([]int, len(orderedSteps))
	for index, step := range orderedSteps {
		stepIndexes[index] = strings.Index(workflow, step)
		if stepIndexes[index] < 0 {
			t.Errorf("PR quick workflow is missing ordered step %q", step)
		}
		if index > 0 && stepIndexes[index] >= 0 && stepIndexes[index-1] >= stepIndexes[index] {
			t.Errorf("PR quick workflow step %q must run after %q", orderedSteps[index], orderedSteps[index-1])
		}
	}
	if stepIndexes[2] >= 0 && stepIndexes[3] > stepIndexes[2] {
		checkoutEnd := stepIndexes[3]
		if !strings.Contains(workflow[stepIndexes[2]:checkoutEnd], "persist-credentials: false") {
			t.Error("PR quick workflow checkout must not persist its token")
		}
	}
	if stepIndexes[3] >= 0 && stepIndexes[4] > stepIndexes[3] {
		candidateStep := workflow[stepIndexes[3]:stepIndexes[4]]
		if !strings.Contains(candidateStep, "GH_TOKEN: ${{ github.token }}") || strings.Count(workflow, "GH_TOKEN:") != 1 {
			t.Error("PR quick workflow token must be scoped only to exact PR metadata verification")
		}
	}
	moduleData, err := os.ReadFile("../go.mod")
	if err != nil {
		t.Fatal(err)
	}
	moduleVersion := regexp.MustCompile(`(?m)^go[ \t]+([0-9]+\.[0-9]+\.[0-9]+)[ \t]*$`).FindSubmatch(moduleData)
	if len(moduleVersion) != 2 {
		t.Fatal("could not extract the root go.mod minimum version")
	}
	workflowToolchain := toolingPRWorkflowToolchain(t, workflow)
	if want := "go" + string(moduleVersion[1]); workflowToolchain != want {
		t.Errorf("PR quick workflow toolchain %q does not match root go.mod minimum %q", workflowToolchain, want)
	}
	for _, required := range []string{
		"name: Pull Request Checks",
		"name: Go checks",
		"name: Require trusted workflow ref",
		"[[ \"$GITHUB_REF\" != \"refs/heads/main\" ]]",
		"  workflow_dispatch:",
		"    inputs:",
		"      pr_number:",
		"      base_sha:",
		"      head_sha:",
		"PR_NUMBER: ${{ inputs.pr_number }}",
		"BASE_SHA: ${{ inputs.base_sha }}",
		"HEAD_SHA: ${{ inputs.head_sha }}",
		"[[ \"$PR_NUMBER\" =~ ^[1-9][0-9]*$ ]]",
		"[[ \"$BASE_SHA\" =~ ^[0-9a-f]{40}$ ]]",
		"[[ \"$HEAD_SHA\" =~ ^[0-9a-f]{40}$ ]]",
		"ref: refs/pull/${{ inputs.pr_number }}/head",
		"name: Confirm exact open PR candidate",
		"actual_head=\"$(git rev-parse HEAD)\"",
		"if [[ \"$actual_head\" != \"$HEAD_SHA\" ]]",
		"git cat-file -e \"${BASE_SHA}^{commit}\"",
		"permissions:\n  contents: read\n  pull-requests: read",
		"GH_TOKEN: ${{ github.token }}",
		"gh api \"repos/${GITHUB_REPOSITORY}/pulls/${PR_NUMBER}\" --jq '[.state, .base.sha, .head.sha] | @tsv'",
		"[[ \"$PR_STATE\" == \"open\" ]]",
		"[[ \"$API_BASE_SHA\" == \"$BASE_SHA\" ]]",
		"[[ \"$API_HEAD_SHA\" == \"$HEAD_SHA\" ]]",
		"run: git diff --check \"$BASE_SHA...$HEAD_SHA\"",
		"git diff --name-only --no-renames \"$BASE_SHA...$HEAD_SHA\"",
		"module_change_pattern='^(experiments/g01-scaleset/|experiments/g02-auth/handoff/|experiments/g02-auth/(go\\.mod|go\\.sum)$)'",
		"cd \"$module\" && GOTOOLCHAIN=\"$GOTOOLCHAIN\" go test -run '^$' -count=1 ./...",
		"go.work",
		"go.work.sum",
		"run: make toolchain",
		"run: make build",
		"run: make fmt-check",
		"run: make vet",
		"go test -run '^$' -count=1 ./...",
		"run: GOTOOLCHAIN=\"$GOTOOLCHAIN\" go test -run '^(TestPublicWorkflowCapacityContract|TestPullRequestQuickWorkflowContract|TestToolingPublicWorkflowTriggersRequireManualDispatchOnly|TestG01WorkflowModuleSelectionPredicate|TestToolingPRWorkflowToolchainIsScopedToQuickJob|TestG01PublicDispatchWorkflowFilesAreExactAndInertUntilProtected)$' -count=1 ./scripts",
		"run: make deps",
		"run: make licenses",
		"run: make vuln",
	} {
		if !strings.Contains(workflow, required) {
			t.Errorf("PR quick workflow is missing %q", required)
		}
	}
	if !toolingPRWorkflowCancelsInProgress(workflow) {
		t.Error("PR quick workflow must cancel in-progress runs")
	}
	for _, forbidden := range []string{
		"run: make test\n",
		"run: make test-race\n",
		"run: make fuzz-smoke\n",
		"run: make experiments\n",
		"pull_request_target:",
		"self-hosted",
		"secrets.",
	} {
		if strings.Contains(workflow, forbidden) {
			t.Errorf("PR quick workflow contains full/live check %q", forbidden)
		}
	}
}

func TestG01WorkflowModuleSelectionPredicate(t *testing.T) {
	workflowData, err := os.ReadFile("../.github/workflows/pr-fast.yml")
	if err != nil {
		t.Fatal(err)
	}
	assignment := regexp.MustCompile(`(?m)^\s*module_change_pattern='([^']+)'`).FindStringSubmatch(string(workflowData))
	if len(assignment) != 2 || assignment[1] == "" {
		t.Fatal("could not extract the G01 module_change_pattern assignment")
	}
	matches := func(path string) bool {
		t.Helper()
		_, err := toolingRun(t, "..", []string{
			"G01_MODULE_CHANGE_PATTERN=" + assignment[1],
			"G01_SYNTHETIC_PATH=" + path,
		}, "bash", "-c", `printf '%s\n' "$G01_SYNTHETIC_PATH" | grep -Eq "$G01_MODULE_CHANGE_PATTERN"`)
		return err == nil
	}
	for _, path := range []string{
		"experiments/g01-scaleset/livecanary/controller_handoff.go",
		"experiments/g02-auth/handoff/handoff.go",
		"experiments/g02-auth/go.mod",
		"experiments/g02-auth/go.sum",
	} {
		if !matches(path) {
			t.Errorf("G01 selection predicate rejected required path %q", path)
		}
	}
	for _, path := range []string{
		"experiments/g02-auth/broker.go",
		"experiments/r1-credentials/go.mod",
		"docs/EXECUTION.md",
		"experiments/g02-auth/go.mod.bak",
		"experiments/g02-auth/go.sum.sig",
		"experiments/g02-auth/go.mod/nested",
		"experiments/g02-auth/go.sum/nested",
		"experiments/g02-auth/nested/go.mod",
	} {
		if matches(path) {
			t.Errorf("G01 selection predicate accepted forbidden path %q", path)
		}
	}
}

func TestG01SDKComparisonDropsUnusedLocalHandoffModuleEdge(t *testing.T) {
	scriptData, err := os.ReadFile("../experiments/g01-scaleset/compare-sdk.sh")
	if err != nil {
		t.Fatal(err)
	}
	script := string(scriptData)
	dropEdge := "go mod edit -droprequire=github.com/1XP-AI/gh-runnerd/experiments/g02-auth -dropreplace=github.com/1XP-AI/gh-runnerd/experiments/g02-auth"
	dropIndex := strings.Index(script, dropEdge)
	tidyIndex := strings.Index(script, "go mod tidy")
	if dropIndex < 0 || tidyIndex < 0 || dropIndex > tidyIndex {
		t.Fatal("SDK comparison must remove the unused local G02 edge before tidying its standalone copy")
	}
	if !strings.Contains(script, `go mod edit -require="github.com/actions/scaleset@$sdk_version"`) {
		t.Fatal("SDK comparison no longer selects the requested SDK version")
	}
}

func toolingWorkflowJobs(t *testing.T, workflow string) map[string]string {
	t.Helper()
	lines := strings.Split(workflow, "\n")
	jobsLine := -1
	for index, line := range lines {
		if line == "jobs:" {
			jobsLine = index
			break
		}
	}
	if jobsLine < 0 {
		t.Fatal("workflow is missing jobs mapping")
	}
	starts := make(map[string]int)
	var names []string
	for index := jobsLine + 1; index < len(lines); index++ {
		line := lines[index]
		if len(line) > 0 && line[0] != ' ' && strings.TrimSpace(line) != "" {
			break
		}
		if len(line)-len(strings.TrimLeft(line, " ")) != 2 {
			continue
		}
		name := strings.TrimSpace(line)
		if !strings.HasSuffix(name, ":") || strings.ContainsAny(name, " \t") {
			continue
		}
		name = strings.TrimSuffix(name, ":")
		if _, exists := starts[name]; exists {
			t.Fatalf("workflow has duplicate job identifier %q", name)
		}
		starts[name] = index
		names = append(names, name)
	}
	if len(starts) == 0 {
		t.Fatal("workflow has no jobs")
	}
	blocks := make(map[string]string, len(starts))
	for index, name := range names {
		start := starts[name]
		end := len(lines)
		if index+1 < len(names) {
			end = starts[names[index+1]]
		}
		blocks[name] = strings.Join(lines[start:end], "\n")
	}
	return blocks
}

func toolingActiveYAMLMappingKeyCount(block, wanted string, wantedIndent int) int {
	count := 0
	for _, rawLine := range strings.Split(block, "\n") {
		line := toolingG01CanaryActiveYAMLLine(rawLine)
		if strings.TrimSpace(line) == "" {
			continue
		}
		indent := len(line) - len(strings.TrimLeft(line, " "))
		if wantedIndent >= 0 && indent != wantedIndent {
			continue
		}
		key, _, found := toolingG01CanaryMappingEntry(line)
		if found && key == wanted {
			count++
		}
	}
	return count
}

func toolingWorkflowJobNames(jobs map[string]string) []string {
	names := make([]string, 0, len(jobs))
	for name := range jobs {
		names = append(names, name)
	}
	return names
}

func toolingWorkflowRunScript(t *testing.T, job string) string {
	t.Helper()
	lines := strings.Split(job, "\n")
	for index, line := range lines {
		if line != "        run: |" {
			continue
		}
		var script []string
		for _, bodyLine := range lines[index+1:] {
			if bodyLine != "" && len(bodyLine)-len(strings.TrimLeft(bodyLine, " ")) <= 8 {
				break
			}
			if bodyLine == "" {
				script = append(script, "")
				continue
			}
			if !strings.HasPrefix(bodyLine, "          ") {
				t.Fatalf("workflow run body is not indented consistently: %q", bodyLine)
			}
			script = append(script, strings.TrimPrefix(bodyLine, "          "))
		}
		if len(script) == 0 {
			t.Fatal("workflow run block is empty")
		}
		return strings.Join(script, "\n")
	}
	t.Fatal("workflow job is missing a literal run block")
	return ""
}

func TestToolingEstablishedModulesAreRequired(t *testing.T) {
	for _, module := range []string{"g01-scaleset", "g02-auth", "r1-credentials"} {
		root := toolingFixture(t)
		if err := os.Rename(filepath.Join(root, "experiments", module, "go.mod"), filepath.Join(root, "experiments", module, "absent.mod")); err != nil {
			t.Fatal(err)
		}
		if out, err := toolingRun(t, root, nil, "bash", "scripts/check-offline-experiments.sh"); err == nil {
			t.Errorf("missing established %s passed: %s", module, out)
		}
	}
}

func TestToolingOfflineModuleSelection(t *testing.T) {
	root := toolingFixture(t)
	out, err := toolingRun(t, root, []string{"OFFLINE_EXPERIMENT_MODULE=experiments/r1-credentials"}, "bash", "scripts/check-offline-experiments.sh")
	if err != nil {
		t.Fatalf("selected offline module failed: %s", out)
	}
	if !strings.Contains(out, "offline experiment: experiments/r1-credentials") || !strings.Contains(out, "offline experiment checks passed: 1 module(s)") {
		t.Fatalf("selected offline module was not isolated: %s", out)
	}
	if strings.Contains(out, "g01-scaleset") || strings.Contains(out, "g02-auth") {
		t.Fatalf("selected offline module ran an unrelated module: %s", out)
	}
	if out, err := toolingRun(t, root, []string{"OFFLINE_EXPERIMENT_MODULE=unsupported"}, "bash", "scripts/check-offline-experiments.sh"); err == nil || !strings.Contains(out, "unsupported module") {
		t.Fatalf("unsupported offline module was accepted: %s", out)
	}
	if err := os.Rename(filepath.Join(root, "experiments", "g01-scaleset", "go.mod"), filepath.Join(root, "experiments", "g01-scaleset", "absent.mod")); err != nil {
		t.Fatal(err)
	}
	if out, err := toolingRun(t, root, []string{"OFFLINE_EXPERIMENT_MODULE=experiments/r1-credentials"}, "bash", "scripts/check-offline-experiments.sh"); err == nil || !strings.Contains(out, "required module experiments/g01-scaleset is missing") {
		t.Fatalf("selected offline module skipped inventory validation: %s", out)
	}
}

func TestToolingTaggedCLIRegressionRuns(t *testing.T) {
	root := toolingFixture(t)
	for _, command := range []string{"g01-live", "g01-worker"} {
		name := "experiments/g01-scaleset/cmd/" + command + "/regression_test.go"
		toolingFile(t, root, name, "//go:build g01_live && g01_worker\n\npackage main\n\nimport \"testing\"\n\nfunc TestTaggedFailure(t *testing.T) { t.Fatal(\"tagged-CLI-regression\") }\n", 0600)
		if out, err := toolingRun(t, root, nil, "bash", "scripts/check-offline-experiments.sh"); err == nil || !strings.Contains(out, "tagged-CLI-regression") {
			t.Fatalf("tagged %s failure was skipped: %s", command, out)
		}
		if err := os.Remove(filepath.Join(root, name)); err != nil {
			t.Fatal(err)
		}
	}
}

func TestToolingTaggedPairCLIRegressionsRun(t *testing.T) {
	root := toolingFixture(t)
	for _, tc := range []struct {
		command string
		tag     string
	}{
		{command: "g01-live", tag: "g01_live && g01_pair_fixture"},
		{command: "g01-worker", tag: "g01_worker && g01_pair_fixture"},
	} {
		name := "experiments/g01-scaleset/cmd/" + tc.command + "/pair_regression_test.go"
		source := "//go:build " + tc.tag + "\n\npackage main\n\nimport \"testing\"\n\nfunc TestTaggedPairFailure(t *testing.T) { t.Fatal(\"tagged-pair-CLI-regression\") }\n"
		toolingFile(t, root, name, source, 0600)
		if out, err := toolingRun(t, root, nil, "bash", "scripts/check-offline-experiments.sh"); err == nil || !strings.Contains(out, "tagged-pair-CLI-regression") {
			t.Fatalf("tagged pair %s failure was skipped: %s", tc.command, out)
		}
		if err := os.Remove(filepath.Join(root, name)); err != nil {
			t.Fatal(err)
		}
	}
}

func TestToolingTaggedPairFixturePartitionsRun(t *testing.T) {
	root := toolingFixture(t)
	const pairedCollectionSentinel = "tagged-pair-fixture-paired-collection-regression"
	const listenerSentinel = "tagged-pair-fixture-listener-regression"
	const exampleSentinel = "tagged-pair-fixture-example-regression"
	const fuzzSentinel = "tagged-pair-fixture-fuzz-seed-regression"
	const terminalSentinel = "tagged-pair-fixture-terminal-regression"
	const terminalHeavySentinel = "tagged-pair-fixture-terminal-heavy-regression"
	const terminalFutureSentinel = "tagged-pair-fixture-terminal-future-regression"
	const storageSentinel = "tagged-pair-fixture-storage-regression"
	const storageJournalSentinel = "tagged-pair-fixture-storage-journal-regression"
	pairedCollectionPath := "experiments/g01-scaleset/livecanary/pair_fixture_paired_collection_regression_test.go"
	listenerPath := "experiments/g01-scaleset/livecanary/pair_fixture_listener_regression_test.go"
	examplePath := "experiments/g01-scaleset/livecanary/pair_fixture_example_regression_test.go"
	fuzzPath := "experiments/g01-scaleset/livecanary/pair_fixture_fuzz_regression_test.go"
	terminalPath := "experiments/g01-scaleset/livecanary/pair_fixture_terminal_regression_test.go"
	terminalHeavyPath := "experiments/g01-scaleset/livecanary/pair_fixture_terminal_heavy_regression_test.go"
	terminalFuturePath := "experiments/g01-scaleset/livecanary/pair_fixture_terminal_future_regression_test.go"
	storagePath := "experiments/g01-scaleset/livecanary/pair_fixture_storage_regression_test.go"
	storageJournalPath := "experiments/g01-scaleset/livecanary/pair_fixture_storage_journal_regression_test.go"
	nonPairedTestRegexes := []string{"^TestA", "^TestB", "^TestC", "^Test[D-F]", "^Test[G-J]", "^Test[K-P]", "^Test[Q-Z]", `^Test($|[^A-Za-z])`}
	nonPairedTestInvocation := func(testRegex string) string {
		return "go1.27.4\ttest -race -count=1 -timeout=120s -tags=g01_pair_fixture -run " + testRegex + " -skip ^Test(Paired|SessionReplacement|JITBoundary|ExperimentalAcquireLossCommand$|ExperimentalDrainCommand$|ExperimentalACKBoundaryCommand$) ./livecanary"
	}
	var nonPairedTestInvocations []string
	for _, testRegex := range nonPairedTestRegexes {
		nonPairedTestInvocations = append(nonPairedTestInvocations, nonPairedTestInvocation(testRegex))
	}
	listenerInvocation := nonPairedTestInvocation("^Test[K-P]")
	exampleFuzzInvocation := "go1.27.4\ttest -race -count=1 -timeout=120s -tags=g01_pair_fixture -run ^(Example|Fuzz) ./livecanary"
	taggedPositiveSource := func(testName, marker string) string {
		return `//go:build g01_pair_fixture && !g01_live && !g01_worker

package livecanary

import (
	"os"
	"testing"
)

func ` + testName + `(t *testing.T) {
	path := os.Getenv("TOOLING_SENTINEL_LOG")
	if path == "" {
		t.Fatal("TOOLING_SENTINEL_LOG is not set")
	}
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if _, err := file.WriteString("` + marker + `\n"); err != nil {
		t.Fatal(err)
	}
}
`
	}
	pairedCollectionPositiveSource := taggedPositiveSource("TestPairedCollectionFixturePass", "paired-collection-pass")
	listenerPositiveSource := taggedPositiveSource("TestListenerFixturePass", "listener-pass")
	taggedExampleSource := func(exampleName, marker, expected string) string {
		return `//go:build g01_pair_fixture && !g01_live && !g01_worker

package livecanary

import (
	"fmt"
	"os"
)

func ` + exampleName + `() {
	path := os.Getenv("TOOLING_SENTINEL_LOG")
	if path == "" {
		panic("TOOLING_SENTINEL_LOG is not set")
	}
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		panic(err)
	}
	defer file.Close()
	if _, err := file.WriteString("` + marker + `\n"); err != nil {
		panic(err)
	}
	fmt.Println("` + marker + `")
	// Output: ` + expected + `
}
`
	}
	taggedFuzzSource := func(fuzzName, marker, failure string) string {
		failureLine := ""
		if failure != "" {
			failureLine = `
	t.Fatal("` + failure + `")`
		}
		return `//go:build g01_pair_fixture && !g01_live && !g01_worker

package livecanary

import (
	"os"
	"testing"
)

func ` + fuzzName + `(f *testing.F) {
	f.Add("fixture-seed")
	f.Fuzz(func(t *testing.T, _ string) {
		path := os.Getenv("TOOLING_SENTINEL_LOG")
		if path == "" {
			t.Fatal("TOOLING_SENTINEL_LOG is not set")
		}
		file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		if _, err := file.WriteString("` + marker + `\n"); err != nil {
			t.Fatal(err)
		}` + failureLine + `
	})
}
`
	}
	examplePositiveSource := taggedExampleSource("Example_fixturePass", "example-pass", "example-pass")
	exampleSource := taggedExampleSource("Example_fixtureFailure", exampleSentinel, "unexpected-example-output")
	fuzzPositiveSource := taggedFuzzSource("FuzzRemainingFixturePass", "fuzz-pass", "")
	fuzzSource := taggedFuzzSource("FuzzRemainingFixtureFailure", fuzzSentinel, fuzzSentinel)
	terminalPositiveSource := taggedPositiveSource("TestPairedTerminalFixturePass", "terminal-pass")
	terminalHeavyPositiveSource := taggedPositiveSource("TestPairedTerminalFinalResultCapacity", "terminal-heavy-pass")
	terminalFuturePositiveSource := taggedPositiveSource("TestPairedTerminalFutureCoverage", "terminal-future-pass")
	storagePositiveSource := taggedPositiveSource("TestPairedTerminalFixtureStorageFailure", "storage-pass")
	storageJournalPositiveSource := taggedPositiveSource("TestPairedTerminalPostIntentJournalIdentity", "storage-journal-pass")
	pairedCollectionSource := `//go:build g01_pair_fixture && !g01_live && !g01_worker

package livecanary

import "testing"

func TestPairedCollectionFixtureFailure(t *testing.T) {
	t.Fatal("tagged-pair-fixture-paired-collection-regression")
}
`
	listenerSource := `//go:build g01_pair_fixture && !g01_live && !g01_worker

package livecanary

import "testing"

func TestListenerFixtureFailure(t *testing.T) {
	t.Fatal("tagged-pair-fixture-listener-regression")
}
`
	terminalSource := `//go:build g01_pair_fixture && !g01_live && !g01_worker

package livecanary

import "testing"

func TestPairedTerminalFixtureFailure(t *testing.T) {
	t.Fatal("tagged-pair-fixture-terminal-regression")
}
`
	storageSource := `//go:build g01_pair_fixture && !g01_live && !g01_worker

package livecanary

import "testing"

func TestPairedTerminalFixtureStorageFailure(t *testing.T) {
	t.Fatal("tagged-pair-fixture-storage-regression")
}
`
	storageJournalSource := `//go:build g01_pair_fixture && !g01_live && !g01_worker

package livecanary

import "testing"

func TestPairedTerminalPostIntentJournalIdentity(t *testing.T) {
	t.Fatal("tagged-pair-fixture-storage-journal-regression")
}
`
	terminalHeavySource := `//go:build g01_pair_fixture && !g01_live && !g01_worker

package livecanary

import "testing"

func TestPairedTerminalFinalResultCapacity(t *testing.T) {
	t.Fatal("tagged-pair-fixture-terminal-heavy-regression")
}
`
	terminalFutureSource := `//go:build g01_pair_fixture && !g01_live && !g01_worker

package livecanary

import "testing"

func TestPairedTerminalFutureCoverage(t *testing.T) {
	t.Fatal("tagged-pair-fixture-terminal-future-regression")
}
`
	wrapper, logPath, realGo := toolingGoWrapper(t, root)
	sentinelLogPath := filepath.Join(root, "tagged-sentinel.log")
	env := []string{"GO=" + wrapper, "TOOLING_REAL_GO=" + realGo, "TOOLING_GO_LOG=" + logPath, "TOOLING_SENTINEL_LOG=" + sentinelLogPath, "OFFLINE_EXPERIMENT_MODULE=experiments/g01-scaleset", "OFFLINE_EXPERIMENT_PROFILE=core"}
	// Each generated witness must fail through its own reviewed partition. The
	// log assertions prove the bounded tagged livecanary partitions, including a future
	// TestPairedTerminal name in the complementary remainder.
	partitions := []struct {
		path, sentinel, name, source, positiveSource, invocation string
	}{
		{
			pairedCollectionPath,
			pairedCollectionSentinel,
			"paired-collection",
			pairedCollectionSource,
			pairedCollectionPositiveSource,
			"go1.27.4\ttest -race -count=1 -timeout=120s -tags=g01_pair_fixture -run ^TestPaired -skip ^TestPairedTerminal ./livecanary",
		},
		{
			listenerPath,
			listenerSentinel,
			"listener",
			listenerSource,
			listenerPositiveSource,
			listenerInvocation,
		},
		{
			examplePath,
			exampleSentinel,
			"example",
			exampleSource,
			examplePositiveSource,
			exampleFuzzInvocation,
		},
		{
			fuzzPath,
			fuzzSentinel,
			"fuzz",
			fuzzSource,
			fuzzPositiveSource,
			exampleFuzzInvocation,
		},
		{
			terminalHeavyPath,
			terminalHeavySentinel,
			"terminal-heavy",
			terminalHeavySource,
			terminalHeavyPositiveSource,
			g01TerminalHeavyInvocation,
		},
		{
			terminalPath,
			terminalSentinel,
			"terminal-remainder",
			terminalSource,
			terminalPositiveSource,
			g01TerminalRemainderInvocation,
		},
		{
			terminalFuturePath,
			terminalFutureSentinel,
			"terminal-future",
			terminalFutureSource,
			terminalFuturePositiveSource,
			g01TerminalRemainderInvocation,
		},
		{
			storageJournalPath,
			storageJournalSentinel,
			"storage-journal",
			storageJournalSource,
			storageJournalPositiveSource,
			g01StorageJournalInvocation,
		},
		{
			storagePath,
			storageSentinel,
			"storage",
			storageSource,
			storagePositiveSource,
			g01TerminalStorageInvocation,
		},
	}
	for _, tc := range partitions {
		toolingFile(t, root, tc.path, tc.source, 0600)
		if err := os.WriteFile(logPath, nil, 0600); err != nil {
			t.Fatal(err)
		}
		if out, err := toolingRun(t, root, env, "bash", "scripts/check-offline-experiments.sh"); err == nil || !strings.Contains(out, tc.sentinel) {
			t.Errorf("tagged %s failure was skipped: %s", tc.name, out)
		}
		data, err := os.ReadFile(logPath)
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(strings.TrimSpace(string(data)), "\n")
		count := 0
		for _, line := range lines {
			if line == tc.invocation {
				count++
			}
		}
		if count != 1 {
			t.Errorf("tagged %s failure used invocation %q %d times; wrapper log:\n%s", tc.name, tc.invocation, count, data)
		}
		if err := os.Remove(filepath.Join(root, tc.path)); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range partitions {
		toolingFile(t, root, tc.path, tc.positiveSource, 0600)
	}
	if err := os.WriteFile(logPath, nil, 0600); err != nil {
		t.Fatal(err)
	}
	env = append(env, "GOTOOLCHAIN=auto")
	if out, err := toolingRun(t, root, env, "bash", "scripts/check-offline-experiments.sh"); err != nil {
		t.Fatalf("pair fixture positive control: %s", out)
	}
	data, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	sentinelData, err := os.ReadFile(sentinelLogPath)
	if err != nil {
		t.Fatal(err)
	}
	sentinelLines := strings.Split(strings.TrimSpace(string(sentinelData)), "\n")
	for _, marker := range []string{"paired-collection-pass", "listener-pass", "example-pass", "fuzz-pass", "terminal-heavy-pass", "terminal-pass", "terminal-future-pass", "storage-journal-pass", "storage-pass"} {
		count := 0
		for _, line := range sentinelLines {
			if line == marker {
				count++
			}
		}
		if count != 1 {
			t.Fatalf("positive sentinel %q ran %d times; sentinel log:\n%s", marker, count, sentinelData)
		}
	}
	log := string(data)
	lines := strings.Split(strings.TrimSpace(log), "\n")
	for _, invocation := range []string{
		"go1.27.4\ttest -race -count=1 -timeout=120s -tags=g01_pair_fixture -run ^TestPaired -skip ^TestPairedTerminal ./livecanary",
		g01ReplacementInvocation,
		g01TerminalHeavyInvocation,
		g01TerminalRemainderInvocation,
		g01StorageJournalInvocation,
		g01TerminalStorageInvocation,
		"go1.27.4\tvet -tags=g01_pair_fixture ./livecanary",
	} {
		count := 0
		for _, line := range lines {
			if line == invocation {
				count++
			}
		}
		if count != 1 {
			t.Fatalf("offline gate logged %q %d times; wrapper log:\n%s", invocation, count, log)
		}
	}
	for _, invocation := range append(nonPairedTestInvocations, exampleFuzzInvocation) {
		count := 0
		for _, line := range lines {
			if line == invocation {
				count++
			}
		}
		if count != 1 {
			t.Fatalf("offline gate logged %q %d times; wrapper log:\n%s", invocation, count, log)
		}
	}
	legacyCollectionInvocation := "go1.27.4\ttest -race -count=1 -timeout=120s -tags=g01_pair_fixture -skip ^TestPairedTerminal ./livecanary"
	for _, line := range lines {
		if line == legacyCollectionInvocation {
			t.Fatalf("offline gate retained the unsplit collection invocation: %s", line)
		}
		if line == g01LegacyTerminalInvocation {
			t.Fatalf("offline gate retained the unsplit terminal non-storage invocation: %s", line)
		}
		if line == g01LegacyStorageInvocation {
			t.Fatalf("offline gate retained the unsplit storage invocation: %s", line)
		}
	}
}

func TestG01PairedTerminalPartitionRegistry(t *testing.T) {
	script, err := os.ReadFile("check-offline-experiments.sh")
	if err != nil {
		t.Fatal(err)
	}
	body := string(script)
	heavy := toolingScriptAssignment(t, body, "terminal_heavy_regex")
	remainderSkip := toolingScriptAssignment(t, body, "terminal_remainder_skip_regex")
	storage := toolingScriptAssignment(t, body, "storage_regex")
	journal := toolingScriptAssignment(t, body, "storage_journal_regex")
	if heavy != g01TerminalHeavyRegex {
		t.Fatalf("terminal_heavy_regex = %q", heavy)
	}
	if remainderSkip != g01TerminalRemainderSkipRegex {
		t.Fatalf("terminal_remainder_skip_regex = %q", remainderSkip)
	}
	if storage != g01TerminalStorageRegex {
		t.Fatalf("storage_regex = %q", storage)
	}
	if journal != g01StorageJournalRegex {
		t.Fatalf("storage_journal_regex = %q", journal)
	}
	if !strings.Contains(body, `chmod 0700 "${g02_prep_dir}"`) || !strings.Contains(body, `trap 'trap - EXIT; rm -rf -- "${g02_prep_dir}"; exit 143' TERM`) {
		t.Fatal("G02 owned signal cleanup traps were removed")
	}
	all := toolingListLivecanary(t, "^TestPairedTerminal")
	heavyNames := toolingListLivecanary(t, heavy)
	storageNames := toolingListLivecanary(t, storage)
	journalNames := toolingListLivecanary(t, journal)
	heavySet := map[string]bool{}
	for _, name := range heavyNames {
		heavySet[name] = true
	}
	storageSet := map[string]bool{}
	for _, name := range storageNames {
		storageSet[name] = true
	}
	journalSet := map[string]bool{}
	for _, name := range journalNames {
		if !storageSet[name] {
			t.Fatalf("journal partition contains a non-storage test: %s", name)
		}
		journalSet[name] = true
	}
	var storageRemainderNames []string
	for _, name := range storageNames {
		if !journalSet[name] {
			storageRemainderNames = append(storageRemainderNames, name)
		}
	}
	var remainderNames []string
	for _, name := range all {
		if heavySet[name] || storageSet[name] {
			continue
		}
		remainderNames = append(remainderNames, name)
	}
	if out := toolingLivecanarySkipCheck(t, "^TestPairedTerminalFinalResultCapacity$", remainderSkip); !strings.Contains(out, "[no tests to run]") {
		t.Fatalf("remainder skip still selects a heavy name: %s", out)
	}
	if out := toolingLivecanarySkipCheck(t, "^TestPairedTerminalClosedReplayActualFile$", remainderSkip); !strings.Contains(out, "[no tests to run]") {
		t.Fatalf("remainder skip still selects a storage name: %s", out)
	}
	if len(all) != 31 {
		t.Fatalf("listed %d TestPairedTerminal names, want 31: %q", len(all), all)
	}
	if len(heavyNames) != 5 {
		t.Fatalf("heavy partition listed %d names, want 5: %q", len(heavyNames), heavyNames)
	}
	if len(remainderNames) != 20 {
		t.Fatalf("remainder partition listed %d names, want 20: %q", len(remainderNames), remainderNames)
	}
	if len(storageNames) != 6 {
		t.Fatalf("storage partition listed %d names, want 6: %q", len(storageNames), storageNames)
	}
	if len(journalNames) != 1 || len(storageRemainderNames) != 5 {
		t.Fatalf("storage split listed journal=%d remainder=%d, want 1 and 5", len(journalNames), len(storageRemainderNames))
	}
	if out := toolingLivecanarySkipCheck(t, journal, journal); !strings.Contains(out, "[no tests to run]") {
		t.Fatalf("storage skip still selects journal identity: %s", out)
	}
	seen := map[string]string{}
	assign := func(partition string, names []string) {
		t.Helper()
		for _, name := range names {
			if previous, ok := seen[name]; ok {
				t.Fatalf("%s selected in %s and %s", name, previous, partition)
			}
			seen[name] = partition
		}
	}
	assign("heavy", heavyNames)
	assign("remainder", remainderNames)
	assign("storage-journal", journalNames)
	assign("storage-remainder", storageRemainderNames)
	if len(seen) != 31 {
		t.Fatalf("partitions covered %d names, want 31", len(seen))
	}
	for _, name := range all {
		if _, ok := seen[name]; !ok {
			t.Fatalf("%s is not selected by any terminal partition", name)
		}
	}
	for _, name := range []string{
		"TestPairedTerminalRetainsOwnedScaleSet",
		"TestPairedTerminalRetentionRechecksOwnedSet",
		"TestPairedTerminalRetentionSurvivesApprovalRenewal",
	} {
		if seen[name] != "remainder" {
			t.Fatalf("%s assigned to %q, want remainder", name, seen[name])
		}
	}
	wantHeavy := []string{
		"TestPairedTerminalFinalResultCapacity",
		"TestPairedTerminalPendingChildCapacity",
		"TestPairedTerminalEligibilityUsesFreshExactFacts",
		"TestPairedTerminalCapturedAcknowledgementCancellation",
		"TestPairedTerminalMissingAcknowledgementsAndPostchecks",
	}
	if !toolingSameNames(heavyNames, wantHeavy) {
		t.Fatalf("heavy names = %q, want %q", heavyNames, wantHeavy)
	}
}

func toolingSameNames(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	counts := map[string]int{}
	for _, name := range want {
		counts[name]++
	}
	for _, name := range got {
		counts[name]--
		if counts[name] < 0 {
			return false
		}
	}
	return true
}

func toolingTestRunMatches(run, name string) bool {
	runParts, nameParts := strings.Split(run, "/"), strings.Split(name, "/")
	if len(runParts) > len(nameParts) {
		return false
	}
	for i, part := range runParts {
		if !regexp.MustCompile(part).MatchString(nameParts[i]) {
			return false
		}
	}
	return true
}

func toolingScriptAssignment(t *testing.T, body, name string) string {
	t.Helper()
	prefix := name + "='"
	for _, line := range strings.Split(body, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, prefix) && strings.HasSuffix(trimmed, "'") {
			return strings.TrimSuffix(strings.TrimPrefix(trimmed, prefix), "'")
		}
	}
	t.Fatalf("script missing %s assignment", name)
	return ""
}

func toolingListLivecanary(t *testing.T, run string) []string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "test", "-count=1", "-tags=g01_pair_fixture", "-list", run, "./livecanary")
	cmd.Dir = filepath.Join("..", "experiments", "g01-scaleset")
	cmd.Env = append(os.Environ(), "GOTOOLCHAIN=go1.27.4", "GOFLAGS=", "GOWORK=off")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("list run=%q: %s", run, out)
	}
	var names []string
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "Test") {
			names = append(names, line)
		}
	}
	return names
}

func toolingLivecanarySkipCheck(t *testing.T, run, skip string) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "test", "-count=1", "-timeout=15s", "-tags=g01_pair_fixture", "-run", run, "-skip", skip, "./livecanary")
	cmd.Dir = filepath.Join("..", "experiments", "g01-scaleset")
	cmd.Env = append(os.Environ(), "GOTOOLCHAIN=go1.27.4", "GOFLAGS=", "GOWORK=off")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("skip check run=%q skip=%q: %s", run, skip, out)
	}
	return string(out)
}

func TestToolingDefaultG01PartitionsRun(t *testing.T) {
	root := toolingFixture(t)
	const heavyName = "TestBaselineStatisticsPresenceAndEligibility"
	const handoffName = "TestControllerHandoffFixture"
	const heavySentinel = "default-g01-heavy-regression"
	const handoffSentinel = "default-g01-handoff-regression"
	const remainderSentinel = "default-g01-remainder-regression"
	const otherPackageSentinel = "default-g01-other-package-regression"
	const sameNameOtherPackageSentinel = "default-g01-same-name-other-package-regression"
	const sameNameHandoffOtherPackageSentinel = "default-g01-same-name-handoff-other-package-regression"
	const exampleSentinel = "default-g01-example-output-regression"
	const fuzzSentinel = "default-g01-fuzz-seed-regression"
	livecanaryBase := "experiments/g01-scaleset/livecanary"
	otherPackageBase := "experiments/g01-scaleset/otherfixture"
	defaultTestSource := func(pkg, testName, marker, failure string) string {
		failureLine := ""
		if failure != "" {
			failureLine = "\n\tt.Fatal(\"" + failure + "\")"
		}
		return `//go:build !g01_pair_fixture && !g01_live && !g01_worker

package ` + pkg + `

import (
	"os"
	"testing"
)

func ` + testName + `(t *testing.T) {
	path := os.Getenv("TOOLING_SENTINEL_LOG")
	if path == "" {
		t.Fatal("TOOLING_SENTINEL_LOG is not set")
	}
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if _, err := file.WriteString("` + marker + `\n"); err != nil {
		t.Fatal(err)
	}` + failureLine + `
}
`
	}
	defaultHandoffTestSource := func(pkg, marker, failure string) string {
		failureLine := ""
		if failure != "" {
			failureLine = "\n\tt.Fatal(\"" + failure + "\")"
		}
		return `//go:build !g01_pair_fixture && !g01_live && !g01_worker

package ` + pkg + `

import (
	"os"
	"strings"
	"testing"
)

func ` + handoffName + `(t *testing.T) {
	for _, arg := range os.Args {
		if strings.HasPrefix(arg, "-test.run=^TestControllerHandoff") {
			path := os.Getenv("TOOLING_SENTINEL_LOG")
			if path == "" {
				t.Fatal("TOOLING_SENTINEL_LOG is not set")
			}
			file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
			if err != nil {
				t.Fatal(err)
			}
			defer file.Close()
			if _, err := file.WriteString("` + marker + `\n"); err != nil {
				t.Fatal(err)
			}` + failureLine + `
			return
		}
	}
	t.Fatal("controller handoff fixture did not run in its isolated partition")
}
`
	}
	defaultExampleSource := func(marker, expected string) string {
		return `//go:build !g01_pair_fixture && !g01_live && !g01_worker

package livecanary

import (
	"fmt"
	"os"
)

func Example_defaultG01Fixture() {
	path := os.Getenv("TOOLING_SENTINEL_LOG")
	if path == "" {
		panic("TOOLING_SENTINEL_LOG is not set")
	}
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		panic(err)
	}
	defer file.Close()
	if _, err := file.WriteString("` + marker + `\n"); err != nil {
		panic(err)
	}
	fmt.Println("` + marker + `")
	// Output: ` + expected + `
}
`
	}
	defaultFuzzSource := func(marker, failure string) string {
		failureLine := ""
		if failure != "" {
			failureLine = "\n\t\tt.Fatal(\"" + failure + "\")"
		}
		return `//go:build !g01_pair_fixture && !g01_live && !g01_worker

package livecanary

import (
	"os"
	"testing"
)

func FuzzDefaultG01Fixture(f *testing.F) {
	f.Add("fixture-seed")
	f.Fuzz(func(t *testing.T, _ string) {
		path := os.Getenv("TOOLING_SENTINEL_LOG")
		if path == "" {
			t.Fatal("TOOLING_SENTINEL_LOG is not set")
		}
		file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		if _, err := file.WriteString("` + marker + `\n"); err != nil {
			t.Fatal(err)
		}` + failureLine + `
	})
}
`
	}
	type fixture struct {
		name, path, marker, positiveSource, failureSource string
	}
	fixtures := []fixture{
		{
			name:           "heavy",
			path:           livecanaryBase + "/default_heavy_regression_test.go",
			marker:         heavySentinel,
			positiveSource: defaultTestSource("livecanary", heavyName, heavySentinel, ""),
			failureSource:  defaultTestSource("livecanary", heavyName, heavySentinel, heavySentinel),
		},
		{
			name:           "handoff",
			path:           livecanaryBase + "/default_handoff_regression_test.go",
			marker:         handoffSentinel,
			positiveSource: defaultHandoffTestSource("livecanary", handoffSentinel, ""),
			failureSource:  defaultHandoffTestSource("livecanary", handoffSentinel, handoffSentinel),
		},
		{
			name:           "remainder",
			path:           livecanaryBase + "/default_remainder_regression_test.go",
			marker:         remainderSentinel,
			positiveSource: defaultTestSource("livecanary", "TestDefaultG01RemainderFixture", remainderSentinel, ""),
			failureSource:  defaultTestSource("livecanary", "TestDefaultG01RemainderFixture", remainderSentinel, remainderSentinel),
		},
		{
			name:           "other package",
			path:           otherPackageBase + "/default_other_package_regression_test.go",
			marker:         otherPackageSentinel,
			positiveSource: defaultTestSource("otherfixture", "TestDefaultG01OtherPackageFixture", otherPackageSentinel, ""),
			failureSource:  defaultTestSource("otherfixture", "TestDefaultG01OtherPackageFixture", otherPackageSentinel, otherPackageSentinel),
		},
		{
			name:           "same-name other package",
			path:           otherPackageBase + "/default_same_name_regression_test.go",
			marker:         sameNameOtherPackageSentinel,
			positiveSource: defaultTestSource("otherfixture", heavyName, sameNameOtherPackageSentinel, ""),
			failureSource:  defaultTestSource("otherfixture", heavyName, sameNameOtherPackageSentinel, sameNameOtherPackageSentinel),
		},
		{
			name:           "same-name handoff other package",
			path:           otherPackageBase + "/default_same_name_handoff_regression_test.go",
			marker:         sameNameHandoffOtherPackageSentinel,
			positiveSource: defaultHandoffTestSource("otherfixture", sameNameHandoffOtherPackageSentinel, ""),
			failureSource:  defaultHandoffTestSource("otherfixture", sameNameHandoffOtherPackageSentinel, sameNameHandoffOtherPackageSentinel),
		},
		{
			name:           "Example Output",
			path:           livecanaryBase + "/default_example_regression_test.go",
			marker:         exampleSentinel,
			positiveSource: defaultExampleSource(exampleSentinel, exampleSentinel),
			failureSource:  defaultExampleSource(exampleSentinel, "unexpected-default-g01-example-output"),
		},
		{
			name:           "Fuzz seed",
			path:           livecanaryBase + "/default_fuzz_regression_test.go",
			marker:         fuzzSentinel,
			positiveSource: defaultFuzzSource(fuzzSentinel, ""),
			failureSource:  defaultFuzzSource(fuzzSentinel, fuzzSentinel),
		},
	}
	toolingFile(t, root, otherPackageBase+"/fixture.go", "package otherfixture\n", 0600)
	for _, tc := range fixtures {
		toolingFile(t, root, tc.path, tc.positiveSource, 0600)
	}
	wrapper, logPath, realGo := toolingGoWrapper(t, root)
	sentinelLogPath := filepath.Join(root, "default-sentinel.log")
	env := []string{
		"GO=" + wrapper,
		"TOOLING_REAL_GO=" + realGo,
		"TOOLING_GO_LOG=" + logPath,
		"TOOLING_SENTINEL_LOG=" + sentinelLogPath,
	}
	// The default profile now starts one bounded process per disjoint G01 name
	// range; preserve each script-level timeout while allowing the full positive
	// control to run its expanded command set.
	if out, err := toolingRunWithTimeout(t, 90*time.Second, root, env, "bash", "scripts/check-offline-experiments.sh"); err != nil {
		t.Fatalf("default G01 positive control: %s", out)
	}
	sentinelData, err := os.ReadFile(sentinelLogPath)
	if err != nil {
		t.Fatal(err)
	}
	sentinelLines := strings.Split(strings.TrimSpace(string(sentinelData)), "\n")
	for _, tc := range fixtures {
		count := 0
		for _, line := range sentinelLines {
			if line == tc.marker {
				count++
			}
		}
		if count != 1 {
			t.Fatalf("positive %s sentinel %q ran %d times; sentinel log:\n%s", tc.name, tc.marker, count, sentinelData)
		}
	}
	logData, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	log := string(logData)
	lines := strings.Split(strings.TrimSpace(log), "\n")
	for _, invocation := range []string{
		"go1.27.4\ttest -race -count=1 -timeout=45s -run ^TestBaselineStatisticsPresenceAndEligibility$ ./...",
		"go1.27.4\ttest -race -count=1 -timeout=45s -run ^TestControllerHandoff ./...",
		"go1.27.4\ttest -race -count=1 -timeout=45s -run ^TestA -skip ^Test(BaselineStatisticsPresenceAndEligibility|ControllerHandoff.*)$ ./...",
		"go1.27.4\ttest -race -count=1 -timeout=45s -run ^TestB -skip ^Test(BaselineStatisticsPresenceAndEligibility|ControllerHandoff.*)$ ./...",
		"go1.27.4\ttest -race -count=1 -timeout=45s -run ^TestC -skip ^Test(BaselineStatisticsPresenceAndEligibility|ControllerHandoff.*)$ ./...",
		"go1.27.4\ttest -race -count=1 -timeout=45s -run ^Test[D-F] -skip ^Test(BaselineStatisticsPresenceAndEligibility|ControllerHandoff.*)$ ./...",
		"go1.27.4\ttest -race -count=1 -timeout=45s -run ^Test[G-J] -skip ^Test(BaselineStatisticsPresenceAndEligibility|ControllerHandoff.*)$ ./...",
		"go1.27.4\ttest -race -count=1 -timeout=45s -run ^Test[K-P] -skip ^Test(BaselineStatisticsPresenceAndEligibility|ControllerHandoff.*)$ ./...",
		"go1.27.4\ttest -race -count=1 -timeout=45s -run ^Test[Q-Z] -skip ^Test(BaselineStatisticsPresenceAndEligibility|ControllerHandoff.*)$ ./...",
		"go1.27.4\ttest -race -count=1 -timeout=45s -run ^Test($|[^A-Za-z]) -skip ^Test(BaselineStatisticsPresenceAndEligibility|ControllerHandoff.*)$ ./...",
		"go1.27.4\ttest -race -count=1 -timeout=45s -run ^(Example|Fuzz) ./...",
		"go1.27.4\ttest -race -count=1 -timeout=45s -run ^TestPairedBrokerPrepareReviewedG01LiveBinary$ ./...",
		"go1.27.4\ttest -race -count=1 -timeout=45s -run ^TestPairedBrokerRealCadenceChildExceedsThirtySeconds$ ./...",
		"go1.27.4\ttest -race -count=1 -timeout=45s -run ^Test(LegacyControllerEntryRejectsMalformedInputBeforeAdmission|LegacyPairedEntryRejectsMalformedInputBeforeAdmission|BrokerControllerClaimsAttemptBeforeProvenanceSideEffects)$ ./...",
		"go1.27.4\ttest -race -count=1 -timeout=45s -run ^TestBrokerExperimentV3(FinalGETFencesCalleeBeforeMintAndHandoff|ControllerRootMismatchRefusesBeforeManagementInputAndMint|CredentialInputFailureConsumesAttempt|WorkflowProvenanceTimeoutBlocksLaterInspect)$ ./...",
		"go1.27.4\ttest -race -count=1 -timeout=45s -run ^TestBrokerExperimentV3(ManagementTokenRevokedBeforeClaimCompletion|RevokesKnownRejectedManagementTokens|LostManagementTokenResponseBlocksLaterInspection|ManagementRequestJournalFailureRecordsNoDispatch|UncertainManagementTokenRevocationBlocksLaterInspection|DoesNotRevokeCallerVerificationTokenCollision)$ ./...",
		"go1.27.4\ttest -race -count=1 -timeout=45s -run ^TestBrokerExperimentV3(ReadOnlyPreflightRejectsBeforeWriteMint|StopsWhenReadOnlyTokenRevocationIsUncertain|RevokedRecordSyncFailureStopsBeforeWriteMint|DoubleRevocationJournalSyncFailureBlocksLaterInspect|LostReadTokenMintResponseBlocksLaterInspect|RevokesTokenFromRejectedReadIssuance|DoesNotRevokeVerificationTokenCollision|SelectionRejectsMissingStateBeforePipeOwnership)$ ./...",
		"go1.27.4\ttest -race -count=1 -timeout=45s -run ^TestBrokerExperimentV3(LostWorkflowProvenanceResponseBlocksLaterInspect|WorkflowProvenancePreRequestFailureRecordsNoDispatchForLaterInspect|HistoricalWorkflowProvenanceClaimReplayBinding|LegacyIncompleteClaimWithoutManagementLifecycleBlocksLaterInspect|PreRequestFailureRecordsNoDispatchForLaterInspect|RepeatsCalleeFenceAfterWritePreflight)$ ./...",
		"go1.27.4\ttest -race -count=1 -timeout=45s -run ^TestBrokerPaired ./...",
		"go1.27.4\ttest -race -count=1 -timeout=45s -run ^TestPaired -skip ^TestPairedBroker(PrepareReviewedG01LiveBinary|RealCadenceChildExceedsThirtySeconds)$ ./...",
		"go1.27.4\ttest -race -count=1 -timeout=45s -skip ^TestPaired|^TestBrokerPaired|^TestBrokerExperimentV3|^Test(LegacyControllerEntryRejectsMalformedInputBeforeAdmission|LegacyPairedEntryRejectsMalformedInputBeforeAdmission|BrokerControllerClaimsAttemptBeforeProvenanceSideEffects)$ ./...",
	} {
		count := 0
		for _, line := range lines {
			if line == invocation {
				count++
			}
		}
		if count != 1 {
			t.Fatalf("default G01 partition invocation %q ran %d times; wrapper log:\n%s", invocation, count, log)
		}
	}
	r1Invocation := "go1.27.4\ttest -race -count=1 -timeout=45s ./..."
	r1Count := 0
	for _, line := range lines {
		if line == r1Invocation {
			r1Count++
		}
	}
	if r1Count != 1 {
		t.Fatalf("offline gate ran the R1 fixture invocation %d times; wrapper log:\n%s", r1Count, log)
	}
	for _, invocation := range []string{
		"go1.27.4\ttest -race -count=1 -timeout=45s -skip ^TestPaired ./...",
		"go1.27.4\ttest -race -count=1 -timeout=45s -run ^TestPaired -skip ^TestPairedBrokerRealCadenceChildExceedsThirtySeconds$ ./...",
		"go1.27.4\ttest -race -count=1 -timeout=45s -skip ^TestPairedBrokerRealCadenceChildExceedsThirtySeconds$ ./...",
		"go1.27.4\ttest -race -count=1 -timeout=120s -run ^TestPairedBrokerRealCadenceChildExceedsThirtySeconds$ ./...",
	} {
		for _, line := range lines {
			if line == invocation {
				t.Fatalf("offline gate retained forbidden G02 invocation %q; wrapper log:\n%s", invocation, log)
			}
		}
	}
	for _, tc := range fixtures {
		toolingFile(t, root, tc.path, tc.failureSource, 0600)
		if err := os.WriteFile(logPath, nil, 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(sentinelLogPath, nil, 0600); err != nil {
			t.Fatal(err)
		}
		out, runErr := toolingRun(t, root, env, "bash", "scripts/check-offline-experiments.sh")
		if runErr == nil || !strings.Contains(out, tc.marker) {
			t.Errorf("default G01 %s failure was skipped: %s", tc.name, out)
		}
		data, readErr := os.ReadFile(sentinelLogPath)
		if readErr != nil {
			t.Fatal(readErr)
		}
		count := 0
		for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
			if line == tc.marker {
				count++
			}
		}
		if count != 1 {
			t.Errorf("default G01 %s sentinel %q ran %d times; sentinel log:\n%s", tc.name, tc.marker, count, data)
		}
		toolingFile(t, root, tc.path, tc.positiveSource, 0600)
	}
}

func TestToolingDefaultG02PartitionsRun(t *testing.T) {
	root := toolingFixture(t)
	const prepName = "TestPairedBrokerPrepareReviewedG01LiveBinary"
	const prepSentinel = "default-g02-prep-regression"
	const heavyName = "TestPairedBrokerRealCadenceChildExceedsThirtySeconds"
	const heavySentinel = "default-g02-heavy-regression"
	const legacyControllerName = "TestLegacyControllerEntryRejectsMalformedInputBeforeAdmission"
	const legacyControllerSentinel = "default-g02-legacy-controller-regression"
	const legacyPairedName = "TestLegacyPairedEntryRejectsMalformedInputBeforeAdmission"
	const legacyPairedSentinel = "default-g02-legacy-paired-regression"
	const controllerClaimsName = "TestBrokerControllerClaimsAttemptBeforeProvenanceSideEffects"
	const controllerClaimsSentinel = "default-g02-controller-claims-regression"
	const finalName = "TestBrokerExperimentV3FinalGETFencesCalleeBeforeMintAndHandoff"
	const finalRootMismatchName = "TestBrokerExperimentV3ControllerRootMismatchRefusesBeforeManagementInputAndMint"
	const finalInputFailureName = "TestBrokerExperimentV3CredentialInputFailureConsumesAttempt"
	const workflowTimeoutName = "TestBrokerExperimentV3WorkflowProvenanceTimeoutBlocksLaterInspect"
	const pairedBinaryPrefixName = "TestBrokerPairedTerminalRealDigestPrefixDoesNotTriggerFixtureSleep"
	const v3ManagementName = "TestBrokerExperimentV3ManagementTokenRevokedBeforeClaimCompletion"
	const v3ReadOnlyName = "TestBrokerExperimentV3ReadOnlyPreflightRejectsBeforeWriteMint"
	const v3SelectionName = "TestBrokerExperimentV3SelectionRejectsMissingStateBeforePipeOwnership"
	const v3ProvenanceName = "TestBrokerExperimentV3LostWorkflowProvenanceResponseBlocksLaterInspect"
	const finalSentinel = "default-g02-final-regression"
	const finalRootMismatchSentinel = "default-g02-final-root-mismatch-regression"
	const finalInputFailureSentinel = "default-g02-final-input-failure-regression"
	const workflowTimeoutSentinel = "default-g02-workflow-timeout-regression"
	const pairedBinaryPrefixSentinel = "default-g02-paired-binary-prefix-regression"
	const v3ManagementSentinel = "default-g02-v3-management-regression"
	const v3ReadOnlySentinel = "default-g02-v3-read-only-regression"
	const v3SelectionSentinel = "default-g02-v3-selection-regression"
	const v3ProvenanceSentinel = "default-g02-v3-provenance-regression"
	const pairedFamilyName = "TestPairedBrokerClaimFenceFixture"
	const pairedFamilySentinel = "default-g02-paired-family-regression"
	const remainderSentinel = "default-g02-remainder-regression"
	const otherPackageSentinel = "default-g02-other-package-regression"
	const sameNameOtherPackageSentinel = "default-g02-same-name-other-package-regression"
	const sameNamePairedFamilySentinel = "default-g02-same-name-paired-family-regression"
	const sameNamePrepSentinel = "default-g02-same-name-prep-regression"
	const exampleSentinel = "default-g02-example-output-regression"
	const fuzzSentinel = "default-g02-fuzz-seed-regression"
	g02Base := "experiments/g02-auth"
	remainderPackageBase := g02Base + "/remainderfixture"
	otherPackageBase := g02Base + "/otherfixture"
	sameNamePackageBase := g02Base + "/samefixture"
	pairedFamilyPackageBase := g02Base + "/pairedfixture"
	prepPackageBase := g02Base + "/prepfxture"
	defaultTestSource := func(pkg, testName, marker, failure string) string {
		failureLine := ""
		if failure != "" {
			failureLine = "\n\tt.Fatal(\"" + failure + "\")"
		}
		return `package ` + pkg + `

import (
	"os"
	"testing"
)

func ` + testName + `(t *testing.T) {
	path := os.Getenv("TOOLING_SENTINEL_LOG")
	if path == "" {
		t.Fatal("TOOLING_SENTINEL_LOG is not set")
	}
	invocation := os.Getenv("TOOLING_GO_INVOCATION")
	if invocation == "" {
		t.Fatal("TOOLING_GO_INVOCATION is not set")
	}
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if _, err := file.WriteString("` + marker + `\t" + invocation + "\n"); err != nil {
		t.Fatal(err)
	}` + failureLine + `
}
`
	}
	defaultExampleSource := func(marker, expected string) string {
		return `package fixture

import (
	"fmt"
	"os"
)

func Example_g02FixtureOutput() {
	path := os.Getenv("TOOLING_SENTINEL_LOG")
	if path == "" {
		panic("TOOLING_SENTINEL_LOG is not set")
	}
	invocation := os.Getenv("TOOLING_GO_INVOCATION")
	if invocation == "" {
		panic("TOOLING_GO_INVOCATION is not set")
	}
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		panic(err)
	}
	defer file.Close()
	if _, err := file.WriteString("` + marker + `\t" + invocation + "\n"); err != nil {
		panic(err)
	}
	fmt.Println("` + marker + `")
	// Output: ` + expected + `
}
`
	}
	defaultFuzzSource := func(marker, failure string) string {
		failureLine := ""
		if failure != "" {
			failureLine = "\n\t\tt.Fatal(\"" + failure + "\")"
		}
		return `package fixture

import (
	"os"
	"testing"
)

func FuzzG02Fixture(f *testing.F) {
	f.Add("fixture-seed")
	f.Fuzz(func(t *testing.T, _ string) {
		path := os.Getenv("TOOLING_SENTINEL_LOG")
		if path == "" {
			t.Fatal("TOOLING_SENTINEL_LOG is not set")
		}
		invocation := os.Getenv("TOOLING_GO_INVOCATION")
		if invocation == "" {
			t.Fatal("TOOLING_GO_INVOCATION is not set")
		}
		file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		if _, err := file.WriteString("` + marker + `\t" + invocation + "\n"); err != nil {
			t.Fatal(err)
		}` + failureLine + `
	})
}
`
	}
	type fixture struct {
		name, path, marker, positiveSource, failureSource string
		partition                                         int
	}
	fixtures := []fixture{
		{
			name:           "prep",
			path:           g02Base + "/default_prep_regression_test.go",
			marker:         prepSentinel,
			positiveSource: defaultTestSource("fixture", prepName, prepSentinel, ""),
			failureSource:  defaultTestSource("fixture", prepName, prepSentinel, prepSentinel),
			partition:      0,
		},
		{
			name:           "heavy",
			path:           g02Base + "/default_heavy_regression_test.go",
			marker:         heavySentinel,
			positiveSource: defaultTestSource("fixture", heavyName, heavySentinel, ""),
			failureSource:  defaultTestSource("fixture", heavyName, heavySentinel, heavySentinel),
			partition:      1,
		},
		{
			name:           "legacy controller",
			path:           g02Base + "/default_legacy_controller_regression_test.go",
			marker:         legacyControllerSentinel,
			positiveSource: defaultTestSource("fixture", legacyControllerName, legacyControllerSentinel, ""),
			failureSource:  defaultTestSource("fixture", legacyControllerName, legacyControllerSentinel, legacyControllerSentinel),
			partition:      2,
		},
		{
			name:           "legacy paired",
			path:           g02Base + "/default_legacy_paired_regression_test.go",
			marker:         legacyPairedSentinel,
			positiveSource: defaultTestSource("fixture", legacyPairedName, legacyPairedSentinel, ""),
			failureSource:  defaultTestSource("fixture", legacyPairedName, legacyPairedSentinel, legacyPairedSentinel),
			partition:      2,
		},
		{
			name:           "controller claims",
			path:           g02Base + "/default_controller_claims_regression_test.go",
			marker:         controllerClaimsSentinel,
			positiveSource: defaultTestSource("fixture", controllerClaimsName, controllerClaimsSentinel, ""),
			failureSource:  defaultTestSource("fixture", controllerClaimsName, controllerClaimsSentinel, controllerClaimsSentinel),
			partition:      2,
		},
		{
			name:           "final fence",
			path:           g02Base + "/default_final_regression_test.go",
			marker:         finalSentinel,
			positiveSource: defaultTestSource("fixture", finalName, finalSentinel, ""),
			failureSource:  defaultTestSource("fixture", finalName, finalSentinel, finalSentinel),
			partition:      3,
		},
		{
			name:           "final root mismatch",
			path:           g02Base + "/default_final_root_mismatch_regression_test.go",
			marker:         finalRootMismatchSentinel,
			positiveSource: defaultTestSource("fixture", finalRootMismatchName, finalRootMismatchSentinel, ""),
			failureSource:  defaultTestSource("fixture", finalRootMismatchName, finalRootMismatchSentinel, finalRootMismatchSentinel),
			partition:      3,
		},
		{
			name:           "final input failure",
			path:           g02Base + "/default_final_input_failure_regression_test.go",
			marker:         finalInputFailureSentinel,
			positiveSource: defaultTestSource("fixture", finalInputFailureName, finalInputFailureSentinel, ""),
			failureSource:  defaultTestSource("fixture", finalInputFailureName, finalInputFailureSentinel, finalInputFailureSentinel),
			partition:      3,
		},
		{
			name:           "workflow provenance timeout",
			path:           g02Base + "/default_workflow_timeout_regression_test.go",
			marker:         workflowTimeoutSentinel,
			positiveSource: defaultTestSource("fixture", workflowTimeoutName, workflowTimeoutSentinel, ""),
			failureSource:  defaultTestSource("fixture", workflowTimeoutName, workflowTimeoutSentinel, workflowTimeoutSentinel),
			partition:      3,
		},
		{
			name:           "v3 management lifecycle",
			path:           g02Base + "/default_v3_management_regression_test.go",
			marker:         v3ManagementSentinel,
			positiveSource: defaultTestSource("fixture", v3ManagementName, v3ManagementSentinel, ""),
			failureSource:  defaultTestSource("fixture", v3ManagementName, v3ManagementSentinel, v3ManagementSentinel),
			partition:      4,
		},
		{
			name:           "v3 read-only lifecycle",
			path:           g02Base + "/default_v3_read_only_regression_test.go",
			marker:         v3ReadOnlySentinel,
			positiveSource: defaultTestSource("fixture", v3ReadOnlyName, v3ReadOnlySentinel, ""),
			failureSource:  defaultTestSource("fixture", v3ReadOnlyName, v3ReadOnlySentinel, v3ReadOnlySentinel),
			partition:      5,
		},
		{
			name:           "v3 selection before pipe ownership",
			path:           g02Base + "/default_v3_selection_regression_test.go",
			marker:         v3SelectionSentinel,
			positiveSource: defaultTestSource("fixture", v3SelectionName, v3SelectionSentinel, ""),
			failureSource:  defaultTestSource("fixture", v3SelectionName, v3SelectionSentinel, v3SelectionSentinel),
			partition:      5,
		},
		{
			name:           "v3 provenance recovery",
			path:           g02Base + "/default_v3_provenance_regression_test.go",
			marker:         v3ProvenanceSentinel,
			positiveSource: defaultTestSource("fixture", v3ProvenanceName, v3ProvenanceSentinel, ""),
			failureSource:  defaultTestSource("fixture", v3ProvenanceName, v3ProvenanceSentinel, v3ProvenanceSentinel),
			partition:      6,
		},
		{
			name:           "paired binary prefix",
			path:           g02Base + "/default_paired_binary_prefix_regression_test.go",
			marker:         pairedBinaryPrefixSentinel,
			positiveSource: defaultTestSource("fixture", pairedBinaryPrefixName, pairedBinaryPrefixSentinel, ""),
			failureSource:  defaultTestSource("fixture", pairedBinaryPrefixName, pairedBinaryPrefixSentinel, pairedBinaryPrefixSentinel),
			partition:      7,
		},
		{
			name:           "paired family",
			path:           g02Base + "/default_paired_family_regression_test.go",
			marker:         pairedFamilySentinel,
			positiveSource: defaultTestSource("fixture", pairedFamilyName, pairedFamilySentinel, ""),
			failureSource:  defaultTestSource("fixture", pairedFamilyName, pairedFamilySentinel, pairedFamilySentinel),
			partition:      8,
		},
		{
			name:           "remainder",
			path:           remainderPackageBase + "/default_remainder_regression_test.go",
			marker:         remainderSentinel,
			positiveSource: defaultTestSource("remainderfixture", "TestDefaultG02RemainderFixture", remainderSentinel, ""),
			failureSource:  defaultTestSource("remainderfixture", "TestDefaultG02RemainderFixture", remainderSentinel, remainderSentinel),
			partition:      9,
		},
		{
			name:           "other package",
			path:           otherPackageBase + "/default_other_package_regression_test.go",
			marker:         otherPackageSentinel,
			positiveSource: defaultTestSource("otherfixture", "TestDefaultG02OtherPackageFixture", otherPackageSentinel, ""),
			failureSource:  defaultTestSource("otherfixture", "TestDefaultG02OtherPackageFixture", otherPackageSentinel, otherPackageSentinel),
			partition:      9,
		},
		{
			name:           "same-name other package",
			path:           sameNamePackageBase + "/default_same_name_regression_test.go",
			marker:         sameNameOtherPackageSentinel,
			positiveSource: defaultTestSource("samefixture", heavyName, sameNameOtherPackageSentinel, ""),
			failureSource:  defaultTestSource("samefixture", heavyName, sameNameOtherPackageSentinel, sameNameOtherPackageSentinel),
			partition:      1,
		},
		{
			name:           "same-name paired family other package",
			path:           pairedFamilyPackageBase + "/default_same_name_paired_family_regression_test.go",
			marker:         sameNamePairedFamilySentinel,
			positiveSource: defaultTestSource("pairedfixture", pairedFamilyName, sameNamePairedFamilySentinel, ""),
			failureSource:  defaultTestSource("pairedfixture", pairedFamilyName, sameNamePairedFamilySentinel, sameNamePairedFamilySentinel),
			partition:      8,
		},
		{
			name:           "same-name prep other package",
			path:           prepPackageBase + "/default_same_name_prep_regression_test.go",
			marker:         sameNamePrepSentinel,
			positiveSource: defaultTestSource("prepfixture", prepName, sameNamePrepSentinel, ""),
			failureSource:  defaultTestSource("prepfixture", prepName, sameNamePrepSentinel, sameNamePrepSentinel),
			partition:      0,
		},
		{
			name:           "Example Output",
			path:           g02Base + "/default_example_regression_test.go",
			marker:         exampleSentinel,
			positiveSource: defaultExampleSource(exampleSentinel, exampleSentinel),
			failureSource:  defaultExampleSource(exampleSentinel, "unexpected-default-g02-example-output"),
			partition:      9,
		},
		{
			name:           "Fuzz seed",
			path:           g02Base + "/default_fuzz_regression_test.go",
			marker:         fuzzSentinel,
			positiveSource: defaultFuzzSource(fuzzSentinel, ""),
			failureSource:  defaultFuzzSource(fuzzSentinel, fuzzSentinel),
			partition:      9,
		},
	}
	toolingFile(t, root, remainderPackageBase+"/fixture.go", "package remainderfixture\n", 0600)
	toolingFile(t, root, otherPackageBase+"/fixture.go", "package otherfixture\n", 0600)
	toolingFile(t, root, sameNamePackageBase+"/fixture.go", "package samefixture\n", 0600)
	toolingFile(t, root, pairedFamilyPackageBase+"/fixture.go", "package pairedfixture\n", 0600)
	toolingFile(t, root, prepPackageBase+"/fixture.go", "package prepfixture\n", 0600)
	for _, tc := range fixtures {
		toolingFile(t, root, tc.path, tc.positiveSource, 0600)
	}
	wrapper, logPath, realGo := toolingGoWrapper(t, root)
	sentinelLogPath := filepath.Join(root, "default-g02-sentinel.log")
	env := []string{
		"GO=" + wrapper,
		"TOOLING_REAL_GO=" + realGo,
		"TOOLING_GO_LOG=" + logPath,
		"TOOLING_SENTINEL_LOG=" + sentinelLogPath,
	}
	g02Invocations := []string{
		"go1.27.4\ttest -race -count=1 -timeout=45s -run ^TestPairedBrokerPrepareReviewedG01LiveBinary$ ./...",
		"go1.27.4\ttest -race -count=1 -timeout=45s -run ^TestPairedBrokerRealCadenceChildExceedsThirtySeconds$ ./...",
		"go1.27.4\ttest -race -count=1 -timeout=45s -run ^Test(LegacyControllerEntryRejectsMalformedInputBeforeAdmission|LegacyPairedEntryRejectsMalformedInputBeforeAdmission|BrokerControllerClaimsAttemptBeforeProvenanceSideEffects)$ ./...",
		"go1.27.4\ttest -race -count=1 -timeout=45s -run ^TestBrokerExperimentV3(FinalGETFencesCalleeBeforeMintAndHandoff|ControllerRootMismatchRefusesBeforeManagementInputAndMint|CredentialInputFailureConsumesAttempt|WorkflowProvenanceTimeoutBlocksLaterInspect)$ ./...",
		"go1.27.4\ttest -race -count=1 -timeout=45s -run ^TestBrokerExperimentV3(ManagementTokenRevokedBeforeClaimCompletion|RevokesKnownRejectedManagementTokens|LostManagementTokenResponseBlocksLaterInspection|ManagementRequestJournalFailureRecordsNoDispatch|UncertainManagementTokenRevocationBlocksLaterInspection|DoesNotRevokeCallerVerificationTokenCollision)$ ./...",
		"go1.27.4\ttest -race -count=1 -timeout=45s -run ^TestBrokerExperimentV3(ReadOnlyPreflightRejectsBeforeWriteMint|StopsWhenReadOnlyTokenRevocationIsUncertain|RevokedRecordSyncFailureStopsBeforeWriteMint|DoubleRevocationJournalSyncFailureBlocksLaterInspect|LostReadTokenMintResponseBlocksLaterInspect|RevokesTokenFromRejectedReadIssuance|DoesNotRevokeVerificationTokenCollision|SelectionRejectsMissingStateBeforePipeOwnership)$ ./...",
		"go1.27.4\ttest -race -count=1 -timeout=45s -run ^TestBrokerExperimentV3(LostWorkflowProvenanceResponseBlocksLaterInspect|WorkflowProvenancePreRequestFailureRecordsNoDispatchForLaterInspect|HistoricalWorkflowProvenanceClaimReplayBinding|LegacyIncompleteClaimWithoutManagementLifecycleBlocksLaterInspect|PreRequestFailureRecordsNoDispatchForLaterInspect|RepeatsCalleeFenceAfterWritePreflight)$ ./...",
		"go1.27.4\ttest -race -count=1 -timeout=45s -run ^TestBrokerPaired ./...",
		"go1.27.4\ttest -race -count=1 -timeout=45s -run ^TestPaired -skip ^TestPairedBroker(PrepareReviewedG01LiveBinary|RealCadenceChildExceedsThirtySeconds)$ ./...",
		"go1.27.4\ttest -race -count=1 -timeout=45s -skip ^TestPaired|^TestBrokerPaired|^TestBrokerExperimentV3|^Test(LegacyControllerEntryRejectsMalformedInputBeforeAdmission|LegacyPairedEntryRejectsMalformedInputBeforeAdmission|BrokerControllerClaimsAttemptBeforeProvenanceSideEffects)$ ./...",
	}
	// This positive control intentionally runs the full default module list.
	// The bounded G01 partitions add enough subprocesses to exceed the old limit.
	if out, err := toolingRunWithTimeout(t, 90*time.Second, root, env, "bash", "scripts/check-offline-experiments.sh"); err != nil {
		t.Fatalf("default G02 positive control: %s", out)
	}
	sentinelData, err := os.ReadFile(sentinelLogPath)
	if err != nil {
		t.Fatal(err)
	}
	sentinelLines := strings.Split(strings.TrimSpace(string(sentinelData)), "\n")
	for _, tc := range fixtures {
		expected := tc.marker + "\t" + strings.Replace(g02Invocations[tc.partition], "\t", " ", 1)
		markerCount, routeCount := 0, 0
		for _, line := range sentinelLines {
			if strings.HasPrefix(line, tc.marker+"\t") {
				markerCount++
			}
			if line == expected {
				routeCount++
			}
		}
		if markerCount != 1 || routeCount != 1 {
			t.Fatalf("positive %s sentinel %q ran %d times, with %d under expected invocation %q; sentinel log:\n%s", tc.name, tc.marker, markerCount, routeCount, expected, sentinelData)
		}
	}
	logData, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	log := string(logData)
	lines := strings.Split(strings.TrimSpace(log), "\n")
	for _, invocation := range g02Invocations {
		count := 0
		for _, line := range lines {
			if line == invocation {
				count++
			}
		}
		if count != 1 {
			t.Fatalf("default G02 partition invocation %q ran %d times; wrapper log:\n%s", invocation, count, log)
		}
	}
	for _, invocation := range []string{
		"go1.27.4\ttest -race -count=1 -timeout=45s -run ^TestPaired -skip ^TestPairedBrokerRealCadenceChildExceedsThirtySeconds$ ./...",
		"go1.27.4\ttest -race -count=1 -timeout=45s -skip ^TestPairedBrokerRealCadenceChildExceedsThirtySeconds$ ./...",
		"go1.27.4\ttest -race -count=1 -timeout=120s -run ^TestPairedBrokerRealCadenceChildExceedsThirtySeconds$ ./...",
		"go1.27.4\ttest -race -count=1 -timeout=120s -skip ^TestPairedBrokerRealCadenceChildExceedsThirtySeconds$ ./...",
	} {
		for _, line := range lines {
			if line == invocation {
				t.Fatalf("offline gate retained forbidden G02 invocation %q; wrapper log:\n%s", invocation, log)
			}
		}
	}
	r1Invocation := "go1.27.4\ttest -race -count=1 -timeout=45s ./..."
	r1Count := 0
	for _, line := range lines {
		if line == r1Invocation {
			r1Count++
		}
	}
	if r1Count != 1 {
		t.Fatalf("offline gate ran the R1 fixture invocation %d times; wrapper log:\n%s", r1Count, log)
	}
	// The full default module list was proven above. Keep negative fixtures
	// scoped to G02 so unrelated suites cannot consume their failure-path budget.
	g02Env := append([]string(nil), env...)
	g02Env = append(g02Env, "OFFLINE_EXPERIMENT_MODULE=experiments/g02-auth")
	for partition, invocation := range g02Invocations {
		var group []fixture
		for _, tc := range fixtures {
			if tc.partition == partition {
				group = append(group, tc)
			}
		}
		if len(group) == 0 {
			t.Fatalf("default G02 partition %d has no failure fixture", partition)
		}
		for _, tc := range group {
			toolingFile(t, root, tc.path, tc.failureSource, 0600)
		}
		if err := os.WriteFile(logPath, nil, 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(sentinelLogPath, nil, 0600); err != nil {
			t.Fatal(err)
		}
		out, runErr := toolingRun(t, root, g02Env, "bash", "scripts/check-offline-experiments.sh")
		if errors.Is(runErr, context.DeadlineExceeded) {
			t.Fatalf("default G02 partition %d timed out before reporting its fixture failure: %s", partition, out)
		}
		if runErr == nil {
			t.Errorf("default G02 partition %d failure passed unexpectedly: %s", partition, out)
		}
		data, readErr := os.ReadFile(sentinelLogPath)
		if readErr != nil {
			t.Fatal(readErr)
		}
		for _, tc := range group {
			expected := tc.marker + "\t" + strings.Replace(invocation, "\t", " ", 1)
			markerCount, routeCount := 0, 0
			for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
				if strings.HasPrefix(line, tc.marker+"\t") {
					markerCount++
				}
				if line == expected {
					routeCount++
				}
			}
			if !strings.Contains(out, tc.marker) {
				t.Errorf("default G02 %s failure did not reach partition %d: %s", tc.name, partition, out)
			}
			if markerCount != 1 || routeCount != 1 {
				t.Errorf("default G02 %s sentinel %q ran %d times, with %d under expected invocation %q; sentinel log:\n%s", tc.name, tc.marker, markerCount, routeCount, expected, data)
			}
		}
		failureLogData, readErr := os.ReadFile(logPath)
		if readErr != nil {
			t.Fatal(readErr)
		}
		invocationCount := 0
		for _, line := range strings.Split(strings.TrimSpace(string(failureLogData)), "\n") {
			if line == invocation {
				invocationCount++
			}
		}
		if invocationCount != 1 {
			t.Errorf("default G02 partition %d invocation %q ran %d times; wrapper log:\n%s", partition, invocation, invocationCount, failureLogData)
		}
		for _, tc := range group {
			toolingFile(t, root, tc.path, tc.positiveSource, 0600)
		}
	}
}

func TestG02OwnedPrepDirRemovedAfterPrepFailure(t *testing.T) {
	root := toolingFixture(t)
	script, err := os.ReadFile("check-offline-experiments.sh")
	if err != nil {
		t.Fatal(err)
	}
	body := string(script)
	if !strings.Contains(body, `trap 'rm -rf -- "${g02_prep_dir}"' EXIT`) {
		t.Fatal("G02 prep dir has no exact owned EXIT trap")
	}
	for _, line := range strings.Split(body, "\n") {
		if strings.Contains(line, "timeout=120s") && strings.Contains(line, "real_pair_cadence_regex") {
			t.Fatal("cadence partition timeout was widened instead of isolating fixture preparation")
		}
	}
	tmp := filepath.Join(root, "owned-tmp")
	if err := os.Mkdir(tmp, 0700); err != nil {
		t.Fatal(err)
	}
	const prepSentinel = "default-g02-prep-failure-cleanup"
	const cadenceSentinel = "default-g02-cadence-should-not-run"
	toolingFile(t, root, "experiments/g02-auth/default_prep_regression_test.go", `package fixture

import (
	"os"
	"testing"
)

func TestPairedBrokerPrepareReviewedG01LiveBinary(t *testing.T) {
	path := os.Getenv("TOOLING_SENTINEL_LOG")
	if path == "" {
		t.Fatal("TOOLING_SENTINEL_LOG is not set")
	}
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if _, err := file.WriteString("`+prepSentinel+`\n"); err != nil {
		t.Fatal(err)
	}
	t.Fatal("`+prepSentinel+`")
}
`, 0600)
	toolingFile(t, root, "experiments/g02-auth/default_heavy_regression_test.go", `package fixture

import (
	"os"
	"testing"
)

func TestPairedBrokerRealCadenceChildExceedsThirtySeconds(t *testing.T) {
	path := os.Getenv("TOOLING_SENTINEL_LOG")
	if path == "" {
		t.Fatal("TOOLING_SENTINEL_LOG is not set")
	}
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if _, err := file.WriteString("`+cadenceSentinel+`\n"); err != nil {
		t.Fatal(err)
	}
}
`, 0600)
	wrapper, logPath, realGo := toolingGoWrapper(t, root)
	sentinelLogPath := filepath.Join(root, "prep-failure-sentinel.log")
	env := []string{
		"GO=" + wrapper,
		"TOOLING_REAL_GO=" + realGo,
		"TOOLING_GO_LOG=" + logPath,
		"TOOLING_SENTINEL_LOG=" + sentinelLogPath,
		"TMPDIR=" + tmp,
		"OFFLINE_EXPERIMENT_MODULE=experiments/g02-auth",
	}
	out, runErr := toolingRun(t, root, env, "bash", "scripts/check-offline-experiments.sh")
	if runErr == nil {
		t.Fatalf("prep failure passed: %s", out)
	}
	if !strings.Contains(out, prepSentinel) {
		t.Fatalf("prep failure did not propagate: %s", out)
	}
	sentinelData, readErr := os.ReadFile(sentinelLogPath)
	if readErr != nil {
		t.Fatal(readErr)
	}
	sentinels := string(sentinelData)
	if strings.Count(sentinels, prepSentinel+"\n") != 1 {
		t.Fatalf("prep sentinel ran %d times; sentinel log:\n%s", strings.Count(sentinels, prepSentinel+"\n"), sentinelData)
	}
	if strings.Contains(sentinels, cadenceSentinel) {
		t.Fatalf("cadence ran after prep failure; sentinel log:\n%s", sentinelData)
	}
	entries, err := os.ReadDir(tmp)
	if err != nil {
		t.Fatal(err)
	}
	var leftover []string
	for _, entry := range entries {
		if entry.IsDir() {
			leftover = append(leftover, entry.Name())
		}
	}
	if len(leftover) != 0 {
		t.Fatalf("owned prep dir leaked after prep failure: %q", leftover)
	}
}

func TestG02OwnedPrepCleanupContract(t *testing.T) {
	script, err := os.ReadFile("check-offline-experiments.sh")
	if err != nil {
		t.Fatal(err)
	}
	body := string(script)
	mktempAt := strings.Index(body, "g02_prep_dir=$(mktemp -d)")
	exitTrapAt := strings.Index(body, `trap 'rm -rf -- "${g02_prep_dir}"' EXIT`)
	intTrapAt := strings.Index(body, `trap 'trap - EXIT; rm -rf -- "${g02_prep_dir}"; exit 130' INT`)
	termTrapAt := strings.Index(body, `trap 'trap - EXIT; rm -rf -- "${g02_prep_dir}"; exit 143' TERM`)
	hupTrapAt := strings.Index(body, `trap 'trap - EXIT; rm -rf -- "${g02_prep_dir}"; exit 129' HUP`)
	chmodAt := strings.Index(body, `chmod 0700 "${g02_prep_dir}"`)
	if mktempAt < 0 || exitTrapAt < 0 || intTrapAt < 0 || termTrapAt < 0 || hupTrapAt < 0 || chmodAt < 0 {
		t.Fatal("G02 prep dir is missing owned EXIT/INT/TERM/HUP cleanup traps")
	}
	if !(mktempAt < exitTrapAt && exitTrapAt < intTrapAt && intTrapAt < termTrapAt && termTrapAt < hupTrapAt && hupTrapAt < chmodAt) {
		t.Fatal("cleanup traps must be registered immediately after mktemp and before chmod")
	}
	for _, line := range strings.Split(body, "\n") {
		if strings.Contains(line, "timeout=120s") && strings.Contains(line, "real_pair_cadence_regex") {
			t.Fatal("cadence partition timeout was widened instead of isolating fixture preparation")
		}
	}
}

func TestG02OwnedPrepDirRemovedAfterSuccess(t *testing.T) {
	root, tmp, env := toolingG02CleanupEnv(t, "")
	out, err := toolingRun(t, root, env, "bash", "scripts/check-offline-experiments.sh")
	if err != nil {
		t.Fatalf("success cleanup failed: %s", out)
	}
	if leftover := toolingLeftoverDirs(t, tmp); len(leftover) != 0 {
		t.Fatalf("owned prep dir leaked after success: %q", leftover)
	}
}

func TestG02OwnedPrepDirRemovedAfterExit91(t *testing.T) {
	root, tmp, env := toolingG02CleanupEnv(t, `#!/bin/sh
set -eu
printf '%s\t%s\n' "${GOTOOLCHAIN:-}" "$*" >> "$TOOLING_GO_LOG"
if [ -n "${G01_PAIR_BRIDGE_PREP_DIR:-}" ]; then
	case "$*" in
	*" -run ^TestPairedBrokerPrepareReviewedG01LiveBinary$ "*)
		printf '%s\n' "${G01_PAIR_BRIDGE_PREP_DIR}" > "$TOOLING_PREP_DIR_FILE"
		exit 91
		;;
	esac
fi
exec "$TOOLING_REAL_GO" "$@"
`)
	out, err := toolingRun(t, root, env, "bash", "scripts/check-offline-experiments.sh")
	if toolingExitCode(err) != 91 {
		t.Fatalf("exit 91 status=%d err=%v out=%s", toolingExitCode(err), err, out)
	}
	toolingMustRemoveOwnedPrep(t, env, tmp)
	toolingMustNotInvokeCadence(t, env)
}

func TestG02OwnedPrepDirRemovedAfterSignal(t *testing.T) {
	for _, tc := range []struct {
		name   string
		signal string
		status int
	}{
		{name: "TERM", signal: "TERM", status: 143},
		{name: "INT", signal: "INT", status: 130},
		{name: "HUP", signal: "HUP", status: 129},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, tmp, env := toolingG02CleanupEnv(t, `#!/bin/sh
set -eu
printf '%s\t%s\n' "${GOTOOLCHAIN:-}" "$*" >> "$TOOLING_GO_LOG"
if [ -n "${G01_PAIR_BRIDGE_PREP_DIR:-}" ]; then
	case "$*" in
	*" -run ^TestPairedBrokerPrepareReviewedG01LiveBinary$ "*)
		printf '%s\n' "${G01_PAIR_BRIDGE_PREP_DIR}" > "$TOOLING_PREP_DIR_FILE"
		printf '%s\n' "$PPID" > "$TOOLING_G02_SHELL_PID_FILE"
		printf '%s\n' "$$" > "$TOOLING_WRAPPER_PID_FILE"
		while [ ! -f "$TOOLING_HOLD_RELEASE" ]; do
			sleep 1
		done
		exit 0
		;;
	esac
fi
exec "$TOOLING_REAL_GO" "$@"
`)
			holdRelease := toolingEnvValue(env, "TOOLING_HOLD_RELEASE")
			if holdRelease == "" {
				t.Fatal("hold release path is missing")
			}
			ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, "bash", "scripts/check-offline-experiments.sh")
			cmd.Dir = root
			cmd.Env = append(os.Environ(), "GOTOOLCHAIN=go1.27.4", "GOFLAGS=", "GOWORK=off")
			cmd.Env = append(cmd.Env, env...)
			var out bytes.Buffer
			cmd.Stdout = &out
			cmd.Stderr = &out
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			reaped := false
			t.Cleanup(func() {
				_ = os.WriteFile(holdRelease, []byte("1\n"), 0600)
				if !reaped && cmd.Process != nil {
					_ = cmd.Process.Kill()
					_, _ = cmd.Process.Wait()
				}
			})
			g02PID := toolingWaitPIDFile(t, toolingEnvValue(env, "TOOLING_G02_SHELL_PID_FILE"), 40*time.Second)
			toolingRequireOwnedG02Shell(t, cmd.Process.Pid, g02PID)
			toolingSignalExactPID(t, g02PID, tc.signal)
			if err := os.WriteFile(holdRelease, []byte("1\n"), 0600); err != nil {
				t.Fatal(err)
			}
			waitErr := cmd.Wait()
			reaped = true
			if toolingExitCode(waitErr) != tc.status {
				t.Fatalf("%s status=%d err=%v out=%s", tc.name, toolingExitCode(waitErr), waitErr, out.String())
			}
			toolingMustRemoveOwnedPrep(t, env, tmp)
			toolingMustNotInvokeCadence(t, env)
		})
	}
}

func toolingG02CleanupEnv(t *testing.T, wrapperBody string) (root, tmp string, env []string) {
	t.Helper()
	root = toolingFixture(t)
	tmp = filepath.Join(root, "owned-tmp")
	if err := os.Mkdir(tmp, 0700); err != nil {
		t.Fatal(err)
	}
	realGo, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	logPath := filepath.Join(root, "go-wrapper.log")
	prepDirFile := filepath.Join(root, "g02-prep-dir")
	g02PIDFile := filepath.Join(root, "g02-shell.pid")
	wrapperPIDFile := filepath.Join(root, "g02-wrapper.pid")
	holdRelease := filepath.Join(root, "g02-hold-release")
	if wrapperBody == "" {
		wrapper, _, _ := toolingGoWrapper(t, root)
		env = []string{
			"GO=" + wrapper,
			"TOOLING_REAL_GO=" + realGo,
			"TOOLING_GO_LOG=" + logPath,
			"TOOLING_PREP_DIR_FILE=" + prepDirFile,
			"TOOLING_G02_SHELL_PID_FILE=" + g02PIDFile,
			"TOOLING_WRAPPER_PID_FILE=" + wrapperPIDFile,
			"TOOLING_HOLD_RELEASE=" + holdRelease,
			"TMPDIR=" + tmp,
			"OFFLINE_EXPERIMENT_MODULE=experiments/g02-auth",
		}
		return root, tmp, env
	}
	toolingFile(t, root, "logging-go", wrapperBody, 0700)
	env = []string{
		"GO=" + filepath.Join(root, "logging-go"),
		"TOOLING_REAL_GO=" + realGo,
		"TOOLING_GO_LOG=" + logPath,
		"TOOLING_PREP_DIR_FILE=" + prepDirFile,
		"TOOLING_G02_SHELL_PID_FILE=" + g02PIDFile,
		"TOOLING_WRAPPER_PID_FILE=" + wrapperPIDFile,
		"TOOLING_HOLD_RELEASE=" + holdRelease,
		"TMPDIR=" + tmp,
		"OFFLINE_EXPERIMENT_MODULE=experiments/g02-auth",
	}
	return root, tmp, env
}

func toolingEnvValue(env []string, key string) string {
	prefix := key + "="
	for _, kv := range env {
		if strings.HasPrefix(kv, prefix) {
			return strings.TrimPrefix(kv, prefix)
		}
	}
	return ""
}

func toolingExitCode(err error) int {
	if err == nil {
		return 0
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return ee.ExitCode()
	}
	return -1
}

func toolingLeftoverDirs(t *testing.T, tmp string) []string {
	t.Helper()
	entries, err := os.ReadDir(tmp)
	if err != nil {
		t.Fatal(err)
	}
	var leftover []string
	for _, entry := range entries {
		if entry.IsDir() {
			leftover = append(leftover, entry.Name())
		}
	}
	return leftover
}

func toolingMustRemoveOwnedPrep(t *testing.T, env []string, tmp string) {
	t.Helper()
	prepDir := strings.TrimSpace(toolingReadFile(t, toolingEnvValue(env, "TOOLING_PREP_DIR_FILE")))
	if prepDir == "" {
		t.Fatal("owned prep dir path was not recorded")
	}
	if _, err := os.Stat(prepDir); !os.IsNotExist(err) {
		t.Fatalf("owned prep dir leaked: %s err=%v", prepDir, err)
	}
	if leftover := toolingLeftoverDirs(t, tmp); len(leftover) != 0 {
		t.Fatalf("owned prep dir leaked under TMPDIR: %q", leftover)
	}
}

func toolingMustNotInvokeCadence(t *testing.T, env []string) {
	t.Helper()
	logPath := toolingEnvValue(env, "TOOLING_GO_LOG")
	data, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	cadence := "go1.27.4\ttest -race -count=1 -timeout=45s -run ^TestPairedBrokerRealCadenceChildExceedsThirtySeconds$ ./..."
	for _, line := range strings.Split(string(data), "\n") {
		if line == cadence {
			t.Fatalf("cadence ran after G02 prep cleanup path; wrapper log:\n%s", data)
		}
	}
}

func toolingReadFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func toolingWaitPIDFile(t *testing.T, path string, d time.Duration) int {
	t.Helper()
	deadline := time.Now().Add(d)
	for time.Now().Before(deadline) {
		data, err := os.ReadFile(path)
		if err == nil {
			text := strings.TrimSpace(string(data))
			if text != "" {
				pid, convErr := strconv.Atoi(text)
				if convErr != nil {
					t.Fatal(convErr)
				}
				return pid
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for pid file %s", path)
	return 0
}

func toolingRequireOwnedG02Shell(t *testing.T, scriptPID, g02PID int) {
	t.Helper()
	if scriptPID <= 1 || g02PID <= 1 {
		t.Fatalf("refusing to signal pid script=%d g02=%d", scriptPID, g02PID)
	}
	self := os.Getpid()
	if g02PID == self || scriptPID == self {
		t.Fatal("refusing to signal the test process")
	}
	out, err := exec.Command("ps", "-o", "pid=,ppid=,command=", "-p", strconv.Itoa(g02PID)).CombinedOutput()
	if err != nil {
		t.Fatalf("ps g02 pid %d: %s", g02PID, out)
	}
	fields := strings.Fields(string(out))
	if len(fields) < 3 {
		t.Fatalf("unexpected ps output for %d: %q", g02PID, out)
	}
	ppid, err := strconv.Atoi(fields[1])
	if err != nil {
		t.Fatal(err)
	}
	if ppid != scriptPID {
		t.Fatalf("g02 pid %d parent=%d, want script pid %d; ps=%q", g02PID, ppid, scriptPID, out)
	}
	cmd := strings.ToLower(strings.Join(fields[2:], " "))
	for _, forbidden := range []string{"runner.listener", "actions-runner", "launchd", "docker", "lima", "colima", "keychain"} {
		if strings.Contains(cmd, forbidden) {
			t.Fatalf("refusing to signal non-owned process %d command=%q", g02PID, cmd)
		}
	}
	if !strings.Contains(cmd, "check-offline-experiments.sh") {
		t.Fatalf("g02 pid %d is not the offline-experiment subshell: %q", g02PID, cmd)
	}
}

func toolingSignalExactPID(t *testing.T, pid int, spec string) {
	t.Helper()
	if pid <= 1 {
		t.Fatalf("refusing to signal pid %d", pid)
	}
	switch spec {
	case "TERM", "INT", "HUP":
	default:
		t.Fatalf("unsupported signal spec %q", spec)
	}
	out, err := exec.Command("kill", "-s", spec, strconv.Itoa(pid)).CombinedOutput()
	if err != nil {
		t.Fatalf("kill -s %s %d: %s", spec, pid, out)
	}
}

func TestToolingLicenseIdentityAndStaleRows(t *testing.T) {
	root := toolingFixture(t)
	toolingFile(t, root, "go.mod", "module example.test/audit\n\ngo 1.27.4\n\nrequire example.test/dependency v1.2.0\n\nreplace example.test/dependency => ./replacement\n", 0600)
	toolingFile(t, root, "replacement/go.mod", "module example.test/dependency\n\ngo 1.27.4\n", 0600)
	toolingFile(t, root, "replacement/LICENSE", "Synthetic license fixture\n", 0600)
	base := "## Runtime modules\n\n| Module | Version | Replacement | License | Source |\n| --- | --- | --- | --- | --- |\n| `example.test/audit` | `local` | `none` | MIT | root |\n"
	good := "| `example.test/dependency` | `v1.2.0` | `./replacement` | MIT | local fixture |\n"
	for _, tc := range []struct {
		name, row string
		valid     bool
	}{{"matching", good, true}, {"old version", strings.ReplaceAll(good, "v1.2.0", "v1.1.0"), false}, {"unrecorded replacement", strings.ReplaceAll(good, "./replacement", "none"), false}, {"stale module", good + "| `example.test/removed` | `v1.0.0` | `none` | MIT | stale |\n", false}, {"duplicate", good + good, false}} {
		toolingFile(t, root, "docs/DEPENDENCIES.md", base+tc.row, 0600)
		out, err := toolingRun(t, root, nil, "bash", "scripts/check-licenses.sh")
		if (err == nil) != tc.valid {
			t.Errorf("license %s acceptance=%t: %s", tc.name, err == nil, out)
		}
	}
}

func TestToolingExperimentalCommandHelpersOwnedRouting(t *testing.T) {
	for _, failPrep := range []bool{false, true} {
		t.Run(strconv.FormatBool(failPrep), func(t *testing.T) {
			root := toolingFixture(t)
			log := filepath.Join(root, "phase-routing.log")
			toolingFile(t, root, "phase-go", `#!/bin/sh
set -eu
case "$*" in
 *'TestExperimentalPrepareCommandHelpers$'*)
  test -n "${G01_PHASE_HELPER_DIR:-}"
  test -d "$G01_PHASE_HELPER_DIR"
  test "$G01_PHASE_CONTROLLER_TEST_BINARY" = "$G01_PHASE_HELPER_DIR/controller.test"
  test "$G01_PHASE_BROKER_TEST_BINARY" = "$G01_PHASE_HELPER_DIR/broker.test"
  printf 'prepare %s\n' "$G01_PHASE_HELPER_DIR" >> "$PHASE_ROUTE_LOG"
  if [ "$PHASE_FAIL_PREP" = 1 ]; then exit 29; fi
  printf '#!/bin/sh\nexit 0\n' > "$G01_PHASE_CONTROLLER_TEST_BINARY"
  cp "$G01_PHASE_CONTROLLER_TEST_BINARY" "$G01_PHASE_BROKER_TEST_BINARY"
  chmod 0700 "$G01_PHASE_CONTROLLER_TEST_BINARY" "$G01_PHASE_BROKER_TEST_BINARY"
  ;;
 *'-tags=g01_pair_fixture -run ^TestSessionReplacement ./livecanary'*)
  test -x "$G01_PHASE_CONTROLLER_TEST_BINARY"
  test -x "$G01_PHASE_BROKER_TEST_BINARY"
  printf 'replacement %s\n' "$G01_PHASE_HELPER_DIR" >> "$PHASE_ROUTE_LOG"
  ;;
 *'-tags=g01_pair_fixture -run ^TestExperimentalAcquireLossCommand$ ./livecanary'*)
  test -x "$G01_PHASE_CONTROLLER_TEST_BINARY"
  test -x "$G01_PHASE_BROKER_TEST_BINARY"
  printf 'acquire-loss %s\n' "$G01_PHASE_HELPER_DIR" >> "$PHASE_ROUTE_LOG"
  ;;
 *'-tags=g01_pair_fixture -run ^TestExperimentalDrainCommand$ ./livecanary'*)
  test -x "$G01_PHASE_CONTROLLER_TEST_BINARY"
  test -x "$G01_PHASE_BROKER_TEST_BINARY"
  printf 'drain %s\n' "$G01_PHASE_HELPER_DIR" >> "$PHASE_ROUTE_LOG"
  ;;
 *'-tags=g01_pair_fixture -run ^TestExperimentalACKBoundaryCommand$ ./livecanary'*)
  test -x "$G01_PHASE_CONTROLLER_TEST_BINARY"
  test -x "$G01_PHASE_BROKER_TEST_BINARY"
  printf 'ack %s\n' "$G01_PHASE_HELPER_DIR" >> "$PHASE_ROUTE_LOG"
  ;;
 *'-tags=g01_pair_fixture -run ^TestJITBoundaryStorageAndCancellationEveryAppend$ ./livecanary'*)
  test -x "$G01_PHASE_CONTROLLER_TEST_BINARY"
  test -x "$G01_PHASE_BROKER_TEST_BINARY"
  printf 'jit-storage %s\n' "$G01_PHASE_HELPER_DIR" >> "$PHASE_ROUTE_LOG"
  ;;
 *'TestJITBoundaryExpiryAtEveryAppend$/'*'./livecanary'*)
  test -x "$G01_PHASE_CONTROLLER_TEST_BINARY"
  test -x "$G01_PHASE_BROKER_TEST_BINARY"
  printf 'jit-expiry %s\n' "$G01_PHASE_HELPER_DIR" >> "$PHASE_ROUTE_LOG"
  ;;
 *'-tags=g01_pair_fixture -run ^TestJITBoundary(PreparationRequiresOriginalFreshCreate|AtomicPrefixBeforeCredentialInput|ConcurrentConsumesOnce|HistoryCannotResumeOrRenew|StrictJournalSchemaAndRawReferences|ProofCannotCrossOpen|DirectRunAndCredentialShapes|CloneOwnsNestedPayload)$ ./livecanary'*)
  test -x "$G01_PHASE_CONTROLLER_TEST_BINARY"
  test -x "$G01_PHASE_BROKER_TEST_BINARY"
  printf 'jit-admission %s\n' "$G01_PHASE_HELPER_DIR" >> "$PHASE_ROUTE_LOG"
  ;;
 *'-tags=g01_pair_fixture -run ^TestJITBoundaryPhysicalMutationsStop$ ./livecanary'*)
  test -x "$G01_PHASE_CONTROLLER_TEST_BINARY"
  test -x "$G01_PHASE_BROKER_TEST_BINARY"
  printf 'jit-physical %s\n' "$G01_PHASE_HELPER_DIR" >> "$PHASE_ROUTE_LOG"
  ;;
 *'-tags=g01_pair_fixture -run ^TestJITBoundary -skip ^TestJITBoundary(StorageAndCancellationEveryAppend|ExpiryAtEveryAppend|PreparationRequiresOriginalFreshCreate|AtomicPrefixBeforeCredentialInput|ConcurrentConsumesOnce|HistoryCannotResumeOrRenew|StrictJournalSchemaAndRawReferences|ProofCannotCrossOpen|DirectRunAndCredentialShapes|CloneOwnsNestedPayload|PhysicalMutationsStop)$ ./livecanary'*)
  test -x "$G01_PHASE_CONTROLLER_TEST_BINARY"
  test -x "$G01_PHASE_BROKER_TEST_BINARY"
  printf 'jit-boundary %s\n' "$G01_PHASE_HELPER_DIR" >> "$PHASE_ROUTE_LOG"
  ;;
 *'-tags=g01_pair_fixture -run ^Test[D-F] -skip ^Test(Paired|SessionReplacement|JITBoundary|ExperimentalAcquireLossCommand$|ExperimentalDrainCommand$|ExperimentalACKBoundaryCommand$) ./livecanary'*)
  if [ ! -x "${G01_PHASE_CONTROLLER_TEST_BINARY:-}" ] || [ ! -x "${G01_PHASE_BROKER_TEST_BINARY:-}" ]; then
   printf 'missing-current-source-command-helpers\n' >&2
   exit 31
  fi
  printf 'consume %s\n' "$G01_PHASE_HELPER_DIR" >> "$PHASE_ROUTE_LOG"
  ;;
esac
exit 0
`, 0700)
			fail := "0"
			if failPrep {
				fail = "1"
			}
			output, err := toolingRun(t, root, []string{"OFFLINE_EXPERIMENT_MODULE=experiments/g01-scaleset", "GO=" + filepath.Join(root, "phase-go"), "PHASE_ROUTE_LOG=" + log, "PHASE_FAIL_PREP=" + fail}, "bash", "scripts/check-offline-experiments.sh")
			if (err != nil) != failPrep {
				t.Fatalf("helper preparation routing: failure=%t err=%v output=%s", failPrep, err, output)
			}
			data, e := os.ReadFile(log)
			if e != nil {
				t.Fatalf("no helper preparation: %v output=%s", e, output)
			}
			lines := strings.Split(strings.TrimSpace(string(data)), "\n")
			want := 18
			if failPrep {
				want = 1
			}
			if len(lines) != want || !strings.HasPrefix(lines[0], "prepare ") {
				t.Fatalf("helper routing %s", data)
			}
			dir := strings.TrimPrefix(lines[0], "prepare ")
			if _, e := os.Stat(dir); !os.IsNotExist(e) {
				t.Fatal("owned helper directory survived completion")
			}
			if !failPrep {
				wantRoutes := []string{"replacement", "acquire-loss", "drain", "ack", "jit-storage"}
				for range 8 {
					wantRoutes = append(wantRoutes, "jit-expiry")
				}
				wantRoutes = append(wantRoutes, "jit-admission", "jit-physical", "jit-boundary", "consume")
				for i, route := range wantRoutes {
					if lines[i+1] != route+" "+dir {
						t.Fatalf("fixture partition route %d = %q, want %q", i+1, lines[i+1], route+" "+dir)
					}
				}
			}
		})
	}
}

func TestToolingSessionReplacementPartitionDisjoint(t *testing.T) {
	data, err := os.ReadFile("check-offline-experiments.sh")
	if err != nil {
		t.Fatal(err)
	}
	separate := regexp.MustCompile(toolingScriptAssignment(t, string(data), "replacement_regex"))
	acquireLoss := regexp.MustCompile(toolingScriptAssignment(t, string(data), "acquire_loss_command_regex"))
	drain := regexp.MustCompile(toolingScriptAssignment(t, string(data), "drain_command_regex"))
	ack := regexp.MustCompile(toolingScriptAssignment(t, string(data), "ack_command_regex"))
	jit := regexp.MustCompile(toolingScriptAssignment(t, string(data), "jit_boundary_regex"))
	storage := regexp.MustCompile(toolingScriptAssignment(t, string(data), "jit_boundary_storage_regex"))
	expiry := regexp.MustCompile(toolingScriptAssignment(t, string(data), "jit_boundary_expiry_regex"))
	admission := regexp.MustCompile(toolingScriptAssignment(t, string(data), "jit_boundary_admission_regex"))
	physical := regexp.MustCompile(toolingScriptAssignment(t, string(data), "jit_boundary_physical_regex"))
	heavy := regexp.MustCompile(toolingScriptAssignment(t, string(data), "jit_boundary_heavy_regex"))
	skip := regexp.MustCompile(toolingScriptAssignment(t, string(data), "non_paired_skip_regex"))
	nonPairedSelectors := []*regexp.Regexp{
		regexp.MustCompile(toolingScriptAssignment(t, string(data), "non_paired_a_regex")),
		regexp.MustCompile(toolingScriptAssignment(t, string(data), "non_paired_b_regex")),
		regexp.MustCompile(toolingScriptAssignment(t, string(data), "non_paired_c_regex")),
		regexp.MustCompile(toolingScriptAssignment(t, string(data), "non_paired_d_to_f_regex")),
		regexp.MustCompile(toolingScriptAssignment(t, string(data), "non_paired_g_to_j_regex")),
		regexp.MustCompile(toolingScriptAssignment(t, string(data), "non_paired_k_to_p_regex")),
		regexp.MustCompile(toolingScriptAssignment(t, string(data), "non_paired_q_to_z_regex")),
		regexp.MustCompile(toolingScriptAssignment(t, string(data), "non_paired_other_test_regex")),
	}
	nonPairedExampleFuzz := regexp.MustCompile(toolingScriptAssignment(t, string(data), "non_paired_example_fuzz_regex"))
	paired := regexp.MustCompile(toolingScriptAssignment(t, string(data), "paired_collection_regex"))
	for _, name := range []string{"TestJITBoundaryPhysicalMutationsStop", "TestJITBoundaryPreparationRequiresOriginalFreshCreate", "TestJITBoundaryStrictJournalSchemaAndRawReferences", "TestJITBoundaryStorageAndCancellationEveryAppend", "TestJITBoundaryExpiryAtEveryAppend", "TestJITBoundaryProtocol", "TestJITBoundaryFutureNegative", "TestSessionReplacementProtocol", "TestSessionReplacementFutureNegative", "TestExperimentalActualCommandBrokerReceiver", "TestExperimentalAcquireLossCommand", "TestExperimentalAcquireLossCommandFuture", "TestExperimentalDrainCommand", "TestExperimentalDrainCommandFuture", "TestExperimentalACKBoundaryCommand", "TestExperimentalACKBoundaryCommandFuture", "TestPairedTerminalFutureCoverage", "Test", "Test_", "ExampleFuture", "FuzzFuture"} {
		count := 0
		if ack.MatchString(name) {
			count++
		}
		if drain.MatchString(name) {
			count++
		}
		if acquireLoss.MatchString(name) {
			count++
		}
		if separate.MatchString(name) {
			count++
		}
		if jit.MatchString(name) && !heavy.MatchString(name) {
			count++
		}
		if storage.MatchString(name) {
			count++
		}
		if expiry.MatchString(name) {
			count++
		}
		if admission.MatchString(name) {
			count++
		}
		if physical.MatchString(name) {
			count++
		}
		for _, selector := range nonPairedSelectors {
			if selector.MatchString(name) && !skip.MatchString(name) {
				count++
			}
		}
		if nonPairedExampleFuzz.MatchString(name) {
			count++
		}
		if paired.MatchString(name) {
			count++
		}
		if count != 1 {
			t.Fatalf("%s covered %d times", name, count)
		}
	}
	nonPairedVariables := []string{"non_paired_a_regex", "non_paired_b_regex", "non_paired_c_regex", "non_paired_d_to_f_regex", "non_paired_g_to_j_regex", "non_paired_k_to_p_regex", "non_paired_q_to_z_regex", "non_paired_other_test_regex"}
	for _, variable := range nonPairedVariables {
		if strings.Count(string(data), "\t\"${"+variable+"}\"") != 1 {
			t.Fatalf("non-paired selector %s is not registered exactly once", variable)
		}
	}
	for _, requirement := range []struct {
		name, text string
		count      int
	}{
		{"tagged examples and fuzz", `-run "${non_paired_example_fuzz_regex}" ./livecanary`, 1},
		{"default examples and fuzz", `-run "${non_paired_example_fuzz_regex}" ./...`, 1},
		{"name-range loops", `for test_regex in "${non_paired_test_regexes[@]}"; do`, 2},
		{"default name ranges", `-run "${test_regex}" -skip "${default_heavy_and_handoff_skip_regex}" ./...`, 1},
		{"tagged name ranges", `-run "${test_regex}" -skip "${non_paired_skip_regex}" ./livecanary`, 1},
		{"ack command", `-run "${ack_command_regex}" ./livecanary`, 1},
		{"drain command", `-run "${drain_command_regex}" ./livecanary`, 1},
		{"acquire-loss command", `-run "${acquire_loss_command_regex}" ./livecanary`, 1},
		{"replacement command", `-run "${replacement_regex}" ./livecanary`, 1},
		{"JIT storage command", `-run "${jit_boundary_storage_regex}" ./livecanary`, 1},
		{"JIT expiry loop", `for test_regex in "${jit_boundary_expiry_test_regexes[@]}"; do`, 1},
		{"JIT expiry invocation", `-run "${test_regex}" ./livecanary`, 1},
		{"JIT admission command", `-run "${jit_boundary_admission_regex}" ./livecanary`, 1},
		{"JIT physical command", `-run "${jit_boundary_physical_regex}" ./livecanary`, 1},
		{"JIT complement command", `-run "${jit_boundary_regex}" -skip "${jit_boundary_heavy_regex}" ./livecanary`, 1},
	} {
		if got := strings.Count(string(data), requirement.text); got != requirement.count {
			t.Fatalf("%s command count = %d, want %d", requirement.name, got, requirement.count)
		}
	}
}

// Exercise the real checker with an inert recording Go. No inherited behavioral
// suite runs here; argv and owned helper lifetime are the observable contract.
func toolingG01ProfileCalls(t *testing.T, profile, module, fail string) ([]string, error) {
	t.Helper()
	root := toolingFixture(t)
	log := filepath.Join(root, "profile.log")
	toolingFile(t, root, "recording go", `#!/bin/sh
set -eu
printf '%s\t%s\t' "$GOTOOLCHAIN" "${G01_PHASE_HELPER_DIR:-}" >> "$PROFILE_LOG"
printf '%s\t' "$@" >> "$PROFILE_LOG"
printf '\n' >> "$PROFILE_LOG"
case "$*" in
 *'TestExperimentalPrepareCommandHelpers$'*)
  test -d "$G01_PHASE_HELPER_DIR"
  test "$G01_PHASE_GO" = "$0"
  test "$G01_PHASE_CONTROLLER_TEST_BINARY" = "$G01_PHASE_HELPER_DIR/controller.test"
  test "$G01_PHASE_BROKER_TEST_BINARY" = "$G01_PHASE_HELPER_DIR/broker.test"
  case "$(LC_ALL=C ls -ld "$G01_PHASE_HELPER_DIR")" in drwx------*) ;; *) exit 38;; esac
  printf '#!/bin/sh\nexit 0\n' > "$G01_PHASE_CONTROLLER_TEST_BINARY"
  cp "$G01_PHASE_CONTROLLER_TEST_BINARY" "$G01_PHASE_BROKER_TEST_BINARY"
  chmod 0700 "$G01_PHASE_CONTROLLER_TEST_BINARY" "$G01_PHASE_BROKER_TEST_BINARY"
  ;;
 *'-tags=g01_pair_fixture'*)
  test -x "$G01_PHASE_CONTROLLER_TEST_BINARY"
  test -x "$G01_PHASE_BROKER_TEST_BINARY"
  ;;
esac
if [ -n "$PROFILE_FAIL" ] && [ "$*" = "$PROFILE_FAIL" ]; then exit 37; fi
`, 0700)
	out, runErr := toolingRun(t, root, []string{
		"GO=" + filepath.Join(root, "recording go"), "PROFILE_LOG=" + log,
		"PROFILE_FAIL=" + fail, "OFFLINE_EXPERIMENT_PROFILE=" + profile,
		"OFFLINE_EXPERIMENT_MODULE=" + module,
	}, "bash", "scripts/check-offline-experiments.sh")
	data, err := os.ReadFile(log)
	if os.IsNotExist(err) && runErr != nil {
		return nil, runErr
	}
	if err != nil {
		t.Fatalf("profile log: %v output=%s", err, out)
	}
	var calls []string
	prepDir := ""
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		parts := strings.Split(strings.TrimRight(line, "\t"), "\t")
		if len(parts) < 3 || parts[0] != "go1.27.4" {
			t.Fatalf("unbounded/unpinned profile call %q", line)
		}
		if parts[1] != "" {
			if prepDir != "" && prepDir != parts[1] {
				t.Fatal("profile crossed helper directories")
			}
			prepDir = parts[1]
		}
		calls = append(calls, strings.Join(parts[2:], "\t"))
	}
	if prepDir != "" {
		if _, err := os.Stat(prepDir); !os.IsNotExist(err) {
			t.Fatalf("profile left owned helper directory %s", prepDir)
		}
		t.Logf("profile=%s cleaned owned helper directory %s", profile, prepDir)
	}
	return calls, runErr
}

func toolingG01ProfilePreparation(call string) bool {
	return strings.Contains(call, "\t^TestExperimentalPrepareCommandHelpers$\t")
}

func TestToolingG01ProfileRouting(t *testing.T) {
	profiles := map[string][]string{}
	for _, profile := range []string{"", "all", "core", "jit"} {
		calls, err := toolingG01ProfileCalls(t, profile, "experiments/g01-scaleset", "")
		if err != nil {
			t.Fatalf("profile %q failed: %v", profile, err)
		}
		prep := 0
		for _, call := range calls {
			if toolingG01ProfilePreparation(call) {
				prep++
				continue
			}
			profiles[profile] = append(profiles[profile], call)
		}
		if prep != 1 {
			t.Fatalf("profile %q prepares helpers %d times", profile, prep)
		}
		t.Logf("profile=%q behavioral argv (%d):\n%s", profile, len(profiles[profile]), strings.Join(profiles[profile], "\n"))
	}
	if !toolingSameNames(profiles[""], profiles["all"]) {
		t.Fatal("default no longer executes the complete all profile")
	}
	union := append(append([]string{}, profiles["core"]...), profiles["jit"]...)
	if !toolingSameNames(profiles["all"], union) {
		t.Error("core+jit behavioral command multiset differs from all")
	}
	if len(profiles["jit"]) != 12 {
		t.Errorf("jit has %d behavioral calls, want exactly twelve", len(profiles["jit"]))
	}
	for profile, calls := range profiles {
		acquireLoss, drain, ack := 0, 0, 0
		for _, call := range calls {
			if strings.HasPrefix(call, "test\t") && strings.Contains(call, "\t-tags=g01_pair_fixture\t") {
				if !strings.Contains(call, "\t-race\t-count=1\t-timeout=120s\t-tags=g01_pair_fixture\t") {
					t.Errorf("profile %q has an unbounded tagged test command %q", profile, call)
				}
				if !strings.Contains(call, "\t-run\t") {
					t.Errorf("profile %q has a catch-all tagged test command without a positive selector %q", profile, call)
				}
			}
			if strings.Contains(call, "\t^TestExperimentalACKBoundaryCommand$\t") {
				ack++
				if !strings.Contains(call, "test\t-race\t-count=1\t-timeout=120s\t-tags=g01_pair_fixture\t-run\t") {
					t.Error("unbounded ACK command")
				}
			}
			if strings.Contains(call, "\t^TestExperimentalDrainCommand$\t") {
				drain++
				if !strings.Contains(call, "test\t-race\t-count=1\t-timeout=120s\t-tags=g01_pair_fixture\t-run\t") {
					t.Errorf("unbounded drain command %q", call)
				}
			}
			if strings.Contains(call, "\t^TestExperimentalAcquireLossCommand$\t") {
				acquireLoss++
				if !strings.Contains(call, "test\t-race\t-count=1\t-timeout=120s\t-tags=g01_pair_fixture\t-run\t") {
					t.Errorf("unbounded acquire-loss command %q", call)
				}
			}
			jit := strings.Contains(call, "\t^TestJITBoundary")
			if profile == "jit" && (!jit || !strings.Contains(call, "-timeout=120s\t-tags=g01_pair_fixture\t")) || profile == "core" && jit {
				t.Errorf("misrouted %s command %q", profile, call)
			}
		}
		want := 1
		if profile == "jit" {
			want = 0
		}
		if ack != want {
			t.Errorf("profile %q ACK calls=%d want=%d", profile, ack, want)
		}
		if drain != want {
			t.Errorf("profile %q drain calls=%d want=%d", profile, drain, want)
		}
		if acquireLoss != want {
			t.Errorf("profile %q acquire-loss calls=%d want=%d", profile, acquireLoss, want)
		}
	}
	// Name discovery compiles/lists current tagged tests without executing them.
	// Include future family members and Example/Fuzz names to guard complements.
	names := toolingListLivecanary(t, "^Test")
	var expirySubtests []string
	for _, phase := range []struct {
		name string
		last int
	}{{"before-jit", 15}, {"jit-loss", 16}} {
		for target := 1; target <= phase.last; target++ {
			expirySubtests = append(expirySubtests, fmt.Sprintf("TestJITBoundaryExpiryAtEveryAppend/%s/%02d", phase.name, target))
		}
	}
	expirySubtests = append(expirySubtests, "TestJITBoundaryExpiryAtEveryAppend/slow-append")
	filtered := names[:0]
	for _, name := range names {
		if name != "TestJITBoundaryExpiryAtEveryAppend" {
			filtered = append(filtered, name)
		}
	}
	names = append(filtered, expirySubtests...)
	names = append(names, "TestJITBoundaryFuture", "TestSessionReplacementFuture", "TestPairedTerminalFuture", "TestFuture", "Test", "Test_", "TestExperimentalACKBoundaryCommandFuture", "ExampleFuture", "FuzzFuture")
	for _, name := range names {
		if name == "TestExperimentalPrepareCommandHelpers" {
			continue // Independent setup; also validates provenance in the remainder.
		}
		counts := map[string]int{}
		for _, profile := range []string{"core", "jit"} {
			for _, call := range profiles[profile] {
				args := strings.Split(call, "\t")
				if len(args) == 0 || args[0] != "test" || !toolingContainsString(args, "-tags=g01_pair_fixture") {
					continue
				}
				run, skip := ".", "^$"
				for i := 0; i+1 < len(args); i++ {
					if args[i] == "-run" {
						run = args[i+1]
					}
					if args[i] == "-skip" {
						skip = args[i+1]
					}
				}
				if toolingTestRunMatches(run, name) && !toolingTestRunMatches(skip, name) {
					counts[profile]++
				}
			}
		}
		want := "core"
		if strings.HasPrefix(name, "TestJITBoundary") {
			want = "jit"
		}
		if counts[want] != 1 || counts["core"]+counts["jit"] != 1 {
			t.Errorf("tagged name %s routes %v, want once in %s", name, counts, want)
		}
	}
	t.Logf("routed %d current/synthetic tagged names", len(names))
}

func TestToolingG01ProfileRejectsBeforeGo(t *testing.T) {
	for _, profile := range []string{"unknown", "core", "jit"} {
		for _, module := range []string{"", "experiments/g01-scaleset", "experiments/g02-auth", "experiments/r1-credentials", "unsupported"} {
			if profile != "unknown" && module == "experiments/g01-scaleset" {
				continue
			}
			calls, err := toolingG01ProfileCalls(t, profile, module, "")
			if err == nil || len(calls) != 0 {
				t.Errorf("profile=%q module=%q: err=%v calls=%v; want rejection before Go", profile, module, err, calls)
			}
		}
	}
}

func TestToolingG01ProfileFailuresCleanUp(t *testing.T) {
	for _, profile := range []string{"core", "jit"} {
		calls, err := toolingG01ProfileCalls(t, profile, "experiments/g01-scaleset", "")
		if err != nil {
			t.Fatal(err)
		}
		// Every call after helper allocation, including preparation and vet, must
		// stop the checker immediately and remove only its owned helper pair.
		prepared, acquireLoss, drain, ack := false, false, false, false
		for i, call := range calls {
			acquireLoss = acquireLoss || strings.Contains(call, "\t^TestExperimentalAcquireLossCommand$\t")
			drain = drain || strings.Contains(call, "\t^TestExperimentalDrainCommand$\t")
			ack = ack || strings.Contains(call, "\t^TestExperimentalACKBoundaryCommand$\t")
			prepared = prepared || toolingG01ProfilePreparation(call)
			if !prepared {
				continue
			}
			fail := strings.TrimSpace(strings.ReplaceAll(call, "\t", " "))
			got, err := toolingG01ProfileCalls(t, profile, "experiments/g01-scaleset", fail)
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.ExitCode() != 37 || len(got) != i+1 {
				t.Fatalf("%s call %d failure: err=%v count=%d want=%d", profile, i, err, len(got), i+1)
			}
		}
		if ack != (profile == "core") {
			t.Error("ACK failure cleanup coverage missing or leaked into jit")
		}
		if drain != (profile == "core") {
			t.Error("drain failure cleanup coverage missing or leaked into jit")
		}
		if acquireLoss != (profile == "core") {
			t.Error("acquire-loss failure cleanup coverage missing or leaked into jit")
		}
	}
}
