// Package cli — update.go implements the `flow update` and
// `flow update --check` commands. It compares the running version
// (injected at build time via -ldflags) against the latest GitHub
// release and self-updates via `go install` or binary download.
//
// The design mirrors Claude Code: a startup version check notifies
// the user when a newer version is available, and `flow update`
// performs the actual upgrade.
package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

// githubRelease is the subset of the GitHub Releases API response
// needed for version comparison.
type githubRelease struct {
	TagName string `json:"tag_name"`
	HTMLURL string `json:"html_url"`
	Assets  []struct {
		Name               string `json:"name"`
		BrowserDownloadURL string `json:"browser_download_url"`
	} `json:"assets"`
}

// Default module path used by `go install`. Matches the Go module
// declared in go.mod. The repository must exist at this URL for the
// `go install` path to work.
const defaultModulePath = "github.com/oct004/harness-sdd/cmd/flow"

// NewUpdateCmd constructs the `flow update` subcommand.
func NewUpdateCmd() *cobra.Command {
	var (
		checkOnly bool
		binary    bool
	)
	cmd := &cobra.Command{
		Use:   "update",
		Short: "Check for and install the latest version of flow",
		Long: "Compares the running version against the latest GitHub " +
			"release. When a newer version exists, `flow update` " +
			"self-upgrades via `go install` (or binary download with " +
			"--binary). Use --check to only report whether an update " +
			"is available without installing it.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runUpdate(cmd.Context(), cmd.OutOrStdout(), cmd.ErrOrStderr(),
				updateOpts{
					checkOnly: checkOnly,
					binary:    binary,
				})
		},
	}
	cmd.Flags().BoolVar(&checkOnly, "check", false,
		"only report whether an update is available; do not install")
	cmd.Flags().BoolVar(&binary, "binary", false,
		"download the platform binary instead of running go install")
	return cmd
}

type updateOpts struct {
	checkOnly bool
	binary    bool
}

// runUpdate contains the body of the update command so it can be
// tested without cobra.
func runUpdate(ctx context.Context, stdout, stderr io.Writer, opts updateOpts) error {
	logger := LoggerFromContext(ctx)
	if logger == nil {
		logger = slog.Default()
	}

	current := Version // injected at build time; "dev" for dev builds
	fmt.Fprintf(stdout, "current version: %s\n", current)

	release, err := fetchLatestRelease(ctx, defaultModulePath)
	if err != nil {
		fmt.Fprintf(stderr, "update: cannot check for updates: %v\n", err)
		fmt.Fprintln(stderr, "update: make sure you are connected to the internet")
		return exitWithCode(1, err)
	}

	latest := strings.TrimPrefix(release.TagName, "v")
	fmt.Fprintf(stdout, "latest version:  %s\n", latest)

	if current == "dev" {
		fmt.Fprintln(stdout, "update: running a development build — use `go install` to upgrade")
		return nil
	}

	if !isNewer(current, latest) {
		fmt.Fprintln(stdout, "flow is up to date ✓")
		return nil
	}

	fmt.Fprintf(stdout, "a new version is available: %s -> %s\n", current, latest)

	if opts.checkOnly {
		fmt.Fprintf(stdout, "run `flow update` to upgrade: %s\n", release.HTMLURL)
		return nil
	}

	// Perform the upgrade.
	if opts.binary {
		return updateViaBinary(ctx, stderr, release)
	}

	return updateViaGoInstall(ctx, stderr, logger)
}

// updateViaGoInstall runs `go install <module>@latest`. This is the
// preferred path because it rebuilds for the host platform and keeps
// the binary in $GOPATH/bin.
func updateViaGoInstall(ctx context.Context, stderr io.Writer, logger *slog.Logger) error {
	goBin, err := exec.LookPath("go")
	if err != nil {
		fmt.Fprintln(stderr, "update: go not found in PATH; try --binary to download a prebuilt binary")
		return exitWithCode(1, err)
	}

	module := defaultModulePath + "@latest"
	logger.Info("update: running go install", slog.String("module", module))

	cmd := exec.CommandContext(ctx, goBin, "install", module)
	cmd.Stdout = stderr
	cmd.Stderr = stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(stderr, "update: go install failed: %v\n", err)
		return exitWithCode(1, err)
	}

	// Show where the binary was installed.
	gopath := os.Getenv("GOPATH")
	if gopath == "" {
		home, _ := os.UserHomeDir()
		gopath = filepath.Join(home, "go")
	}
	binPath := filepath.Join(gopath, "bin", binName())
	fmt.Fprintf(stderr, "update: installed to %s\n", binPath)
	fmt.Fprintln(stderr, "update: restart flow to use the new version")
	return nil
}

// updateViaBinary downloads the platform-specific binary from the
// GitHub release assets and replaces the running binary.
func updateViaBinary(ctx context.Context, stderr io.Writer, release *githubRelease) error {
	assetName := binaryAssetName()
	var downloadURL string
	for _, a := range release.Assets {
		if strings.EqualFold(a.Name, assetName) {
			downloadURL = a.BrowserDownloadURL
			break
		}
	}
	if downloadURL == "" {
		fmt.Fprintf(stderr, "update: no binary asset for %s/%s in release %s\n",
			runtime.GOOS, runtime.GOARCH, release.TagName)
		return exitWithCode(1, fmt.Errorf("no matching asset"))
	}

	// Download to a temp file, then replace.
	tmp, err := os.CreateTemp("", "flow-update-*"+binExt())
	if err != nil {
		return exitWithCode(1, fmt.Errorf("temp file: %w", err))
	}
	defer os.Remove(tmp.Name())

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, downloadURL, nil)
	if err != nil {
		return exitWithCode(1, err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return exitWithCode(1, fmt.Errorf("download: %w", err))
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return exitWithCode(1, fmt.Errorf("download: HTTP %d", resp.StatusCode))
	}
	if _, err := io.Copy(tmp, resp.Body); err != nil {
		return exitWithCode(1, fmt.Errorf("download: %w", err))
	}
	tmp.Close()

	// Find the current executable.
	exe, err := os.Executable()
	if err != nil {
		return exitWithCode(1, fmt.Errorf("cannot locate current executable: %w", err))
	}

	// Replace via rename; fall back to copy on locked files (Windows).
	if err := os.Rename(tmp.Name(), exe); err != nil {
		if err := copyFile(tmp.Name(), exe); err != nil {
			return exitWithCode(1, fmt.Errorf("replace binary: %w", err))
		}
	}

	fmt.Fprintf(stderr, "update: installed %s to %s\n", release.TagName, exe)
	fmt.Fprintln(stderr, "update: restart flow to use the new version")
	return nil
}

// fetchLatestRelease queries the GitHub Releases API for the latest
// release of the given module path.
func fetchLatestRelease(ctx context.Context, modulePath string) (*githubRelease, error) {
	repo := strings.TrimSuffix(modulePath, "/cmd/flow")
	repo = strings.TrimPrefix(repo, "github.com/")

	url := fmt.Sprintf("https://api.github.com/repos/%s/releases/latest", repo)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "flow-cli")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub API returned %d", resp.StatusCode)
	}

	var release githubRelease
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return nil, fmt.Errorf("parse release: %w", err)
	}
	return &release, nil
}

// isNewer compares two semver strings (without leading 'v'). Returns
// true when latest > current. Reuses parseSemver from doctor.go
// (major, minor, ok). Non-semver strings always return false.
func isNewer(current, latest string) bool {
	curMaj, curMin, curOk := parseSemver(current)
	latMaj, latMin, latOk := parseSemver(latest)
	if !curOk || !latOk {
		return false
	}
	if latMaj > curMaj {
		return true
	}
	if latMaj < curMaj {
		return false
	}
	return latMin > curMin
}

// binaryAssetName returns the expected GitHub release asset name for
// the current platform, e.g. "flow-windows-amd64.exe".
func binaryAssetName() string {
	name := fmt.Sprintf("flow-%s-%s", runtime.GOOS, runtime.GOARCH)
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return name
}

// binName returns the executable name for the current platform.
func binName() string {
	if runtime.GOOS == "windows" {
		return "flow.exe"
	}
	return "flow"
}

func binExt() string {
	if runtime.GOOS == "windows" {
		return ".exe"
	}
	return ""
}

// copyFile copies src path to dst path by reading and writing.
func copyFile(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, data, 0o755)
}

// InitUpdateChecker starts a background version check that prints a
// message to stderr when a newer version is available. Callers should
// invoke this once at startup.
//
// The check is skipped when Version == "dev" (development builds).
func InitUpdateChecker(stderr io.Writer) {
	if Version == "dev" {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()

		release, err := fetchLatestRelease(ctx, defaultModulePath)
		if err != nil {
			return // silent
		}
		latest := strings.TrimPrefix(release.TagName, "v")
		if isNewer(Version, latest) {
			fmt.Fprintf(stderr, "\nflow %s -> %s is available. Run `flow update` to upgrade.\n\n",
				Version, latest)
		}
	}()
}
