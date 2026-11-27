package git

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

type Worktree struct {
	Path   string
	Branch string
	Parent string

	create bool
}

// Create creates a worktree on `base` branch  at `dst` path
// with `branch`.
//
// If branch name is
//   - already present, it will create a worktree for it
//   - not present, it will create a new branch
//   - empty then the last element of `dst` is used as branch name
func Create(base, dst, branch string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	wt := Worktree{Path: dst, Parent: base, Branch: branch}
	args, err := wt.addArgs()
	if err != nil {
		return "", err
	}
	cmd := exec.CommandContext(ctx, "git", args...)

	cmd.Stdout = os.Stdout

	err = cmd.Run()
	if err != nil {
		return "", err
	}

	return wt.Path, nil
}

// Remove will remove the worktree at `dst`.
// It will return true if the worktree did exist and was removed, false otherwise.
func Remove(p string) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "git", "worktree", "remove", p)

	cmd.Stdout = os.Stdout

	err := cmd.Run()
	if err != nil {
		return false, err
	}

	return true, nil
}

// List returns all the worktrees for a git repository.
// `base` can be any branch of the repository.
func List(base string) ([]Worktree, error) {
	return nil, nil
}

func Move(wt Worktree, dst string) (bool, error) {
	return false, nil
}

func (wt Worktree) addArgs() ([]string, error) {

	wt.Path = filepath.Clean(wt.Path)
	if wt.Path == "" {
		return nil, fmt.Errorf("invalid path")
	}

	if wt.Branch == "" {
		wt.Branch = filepath.Base(wt.Path)
	}

	args := []string{"worktree", "add"}

	args = append(args, wt.Path)

	if wt.create {
		args = append(args, "-b")
	}

	args = append(args, wt.Branch)

	return args, nil
}
