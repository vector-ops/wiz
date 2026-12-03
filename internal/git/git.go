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

func Fetch(args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*60)
	defer cancel()

	var fArgs []string

	fArgs = append(fArgs, "fetch")
	fArgs = append(fArgs, args...)

	cmd := exec.CommandContext(ctx, "git", fArgs...)

	return cmd.Run()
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

	ref.Owner = parts[0]
	ref.Name = strings.TrimRight(parts[1], ".git")
	ref.Host = uri.Host
	ref.URL = raw

	return ref, nil
}
