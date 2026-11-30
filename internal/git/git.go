package git

import (
	"context"
	"os/exec"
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
