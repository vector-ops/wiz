package git

import (
	"context"
	"fmt"
	"net/url"
	"os/exec"
	"strings"
	"time"
)

type CloneOpts func() string

func Clone(url string, dst string, opts ...CloneOpts) error {
	// larger repo's might take longer to clone, network speed can slow down clones
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*60)
	defer cancel()

	var args []string

	args = append(args, "clone")

	for _, o := range opts {
		args = append(args, o())
	}

	args = append(args, url, dst)

	cmd := exec.CommandContext(ctx, "git", args...)

	return cmd.Run()
}

func Fetch(dir string, args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*60)
	defer cancel()

	var fArgs []string

	fArgs = append(fArgs, "fetch")
	fArgs = append(fArgs, args...)

	cmd := exec.CommandContext(ctx, "git", fArgs...)
	cmd.Dir = dir

	return cmd.Run()
}

func DefaultBranch(dir string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*60)
	defer cancel()

	cmd := exec.CommandContext(ctx, "git", "symbolic-ref", "--short", "HEAD")
	cmd.Dir = dir

	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(string(out)), nil
}

func DefaultBranchFromURL(uri string) (string, error) {

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*60)
	defer cancel()

	cmd := exec.CommandContext(ctx, "git", "ls-remote", "--symref", uri, "HEAD")

	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", err
	}

	refLine, _, _ := strings.Cut(string(out), "\n")
	ref := strings.Fields(refLine)

	if len(ref) == 0 {
		return "", fmt.Errorf("remote ref not found: %s", refLine)
	}

	return strings.TrimPrefix(ref[1], "refs/heads/"), nil
}

func Parse(uri *url.URL) (GitRepoRef, error) {

	ref := GitRepoRef{}

	raw := uri.String()

	// https://github.com/vector-ops/wiz.git
	// ssh://git@github.com/vector-ops/wiz.git

	parts := strings.Split(raw, uri.Host+"/")
	if len(parts) != 2 {
		return ref, fmt.Errorf("invalid url")
	}

	parts = strings.Split(parts[1], "/")

	if len(parts) != 2 {
		return ref, fmt.Errorf("url does not contain repository name")
	}

	branch, err := DefaultBranchFromURL(uri.String())
	if err != nil {
		return ref, err
	}

	ref.Owner = parts[0]
	ref.Name = strings.TrimRight(parts[1], ".git")
	ref.Host = uri.Host
	ref.URL = raw
	ref.DefaultBranch = branch

	return ref, nil
}
