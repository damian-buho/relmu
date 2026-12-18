// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"golang.org/x/mod/semver"

	"kiota.ch/damian-buho/relmu/app/internal/i18n"
	"kiota.ch/damian-buho/relmu/app/internal/notices"
)

const latestReleaseURL = "https://kiota.ch/api/v1/repos/damian-buho/relmu/releases/latest"

const updateAttempts = 3

func (a *app) checkUpdatesCmd() *cobra.Command {
	var timeout time.Duration
	var url string
	cmd := &cobra.Command{
		Use:   "check-updates",
		Short: i18n.T("Compare this version with the latest release (one HTTPS request to kiota.ch)"),
		Example: exampleLines(
			i18n.T("is a newer relmu out?"), "relmu check-updates",
			i18n.T("only the answer, waiting up to 30 seconds on a slow line"), "relmu check-updates --quiet --timeout 30s"),
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if !a.quiet {
				fmt.Fprintln(a.stderr, i18n.Tf("Asking %s for the latest release…", url))
			}
			start := time.Now()
			var tag string
			var requests int
			err := a.spin(cmd.Context(), i18n.T("waiting for the answer…"), func() error {
				var err error
				tag, requests, err = latestTag(cmd.Context(), url, timeout, a)
				return err
			})
			if !a.quiet {
				fmt.Fprintln(a.stderr, i18n.Tf("%d request(s) in %s.", requests, time.Since(start).Round(time.Millisecond)))
			}
			if err != nil {
				return &exitError{code: exitNetworkErr, err: fmt.Errorf("%s", i18n.Tf("Can’t reach %s: %v. Check the network and run relmu check-updates again.", url, err))}
			}
			cur := installedVersion()
			order := compareVersions(cur, tag)
			a.log.Debug("version compared", "current", cur, "latest", tag, "order", order)
			if a.structured() {
				return a.printData(map[string]any{"current": cur, "latest": tag, "upToDate": order >= 0})
			}
			switch {
			case order == 0:
				fmt.Fprintln(a.stdout, i18n.Tf("relmu %s is the latest release.", cur))
			case order > 0:
				fmt.Fprintln(a.stdout, i18n.Tf("relmu %s is newer than the latest release, %s.", cur, tag))
			default:
				fmt.Fprintln(a.stdout, i18n.Tf("relmu %s is installed; the latest release is %s.", cur, tag))
			}
			return nil
		},
	}
	cmd.Flags().DurationVar(&timeout, "timeout", 10*time.Second, i18n.T("`duration` each request may take, such as 10s"))
	cmd.Flags().StringVar(&url, "url", latestReleaseURL, i18n.T("release API to ask"))
	_ = cmd.Flags().MarkHidden("url")
	return common(cmd, "timeout")
}

// installedVersion is the build version without the app/ module prefix go install and git describe add.
func installedVersion() string { return strings.TrimPrefix(buildVersion(), "app/") }

// described turns a git describe build (v0.108.2-21-g6b513e7) into a semver past its tag
// (v0.108.3-0.21.g6b513e7), so it reads as newer than the tag it counts from.
func described(v string) string {
	v = strings.TrimSuffix(strings.TrimPrefix(v, "app/"), "-dirty")
	i := strings.LastIndex(v, "-g")
	if i < 0 {
		return v
	}
	head, hash := v[:i], v[i+2:]
	j := strings.LastIndexByte(head, '-')
	if j < 0 {
		return v
	}
	tag, commits := head[:j], head[j+1:]
	parts := strings.Split(strings.TrimPrefix(tag, "v"), ".")
	if !semver.IsValid(tag) || strings.Contains(tag, "-") || len(parts) != 3 {
		return v
	}
	if _, err := strconv.Atoi(commits); err != nil {
		return v
	}
	patch, err := strconv.Atoi(parts[2])
	if err != nil {
		return v
	}
	return fmt.Sprintf("v%s.%s.%d-0.%s.g%s", parts[0], parts[1], patch+1, commits, hash)
}

// compareVersions orders cur against the latest tag by semver; a build with no valid version reads as older.
func compareVersions(cur, latest string) int {
	cur, latest = described(cur), described(latest)
	if cur == latest {
		return 0
	}
	if !semver.IsValid(cur) || !semver.IsValid(latest) {
		return -1
	}
	return semver.Compare(cur, latest)
}

// latestTag asks a Forgejo latest-release endpoint, retrying with exponential backoff and jitter.
func latestTag(ctx context.Context, url string, timeout time.Duration, a *app) (string, int, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	client := updateClient(timeout)
	var lastErr error
	for attempt := 1; attempt <= updateAttempts; attempt++ {
		tag, err := fetchTag(ctx, client, url)
		a.log.Debug("release request", "attempt", attempt, "url", url, "tag", tag, "error", err)
		if err == nil {
			return tag, attempt, nil
		}
		lastErr = err
		if attempt == updateAttempts {
			break
		}
		wait := time.Duration(250<<attempt)*time.Millisecond + jitter(250*time.Millisecond)
		select {
		case <-ctx.Done():
			return "", attempt, ctx.Err()
		case <-time.After(wait):
		}
	}
	return "", updateAttempts, lastErr
}

// updateClient keeps the default transport, so HTTPS_PROXY, ALL_PROXY and NO_PROXY apply.
func updateClient(timeout time.Duration) *http.Client { return &http.Client{Timeout: timeout} }

// jitter is a random duration below limit; zero if the system source fails.
func jitter(limit time.Duration) time.Duration {
	n, err := rand.Int(rand.Reader, big.NewInt(int64(limit)))
	if err != nil {
		return 0
	}
	return time.Duration(n.Int64())
}

func fetchTag(ctx context.Context, client *http.Client, url string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	var body struct {
		TagName string `json:"tag_name"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return "", err
	}
	if body.TagName == "" {
		return "", fmt.Errorf("no tag_name in the answer")
	}
	return body.TagName, nil
}

func (a *app) noticesCmd() *cobra.Command {
	return textOnly(&cobra.Command{
		Use:   "notices",
		Short: i18n.T("Print the licences and notices of the code and data relmu ships"),
		Example: exampleLines(
			i18n.T("save every licence and attribution to a file"), "relmu notices > notices.txt"),
		Args: cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			a.log.Debug("notices", "modules", len(notices.Modules()), "bytes", len(notices.Text))
			_, err := io.WriteString(a.rawOut, notices.Text)
			return err
		},
	})
}
