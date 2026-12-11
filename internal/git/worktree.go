package git

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"
)

type Worktree struct {
	Path   string
	Branch string
	Parent string

	create bool
}

type GitRepoRef struct {
	URL           string
	Host          string
	Owner         string
	Name          string
	DefaultBranch string
}

func SetupWorktree(repo GitRepoRef, dst string) error {

	stat, err := createDir(dst)
	if err != nil {
		return err
	}

	if !stat.IsDir() {
		dst = filepath.Join(dst, repo.Name)
		err := os.Mkdir(dst, os.ModePerm)
		if err != nil {
			return err
		}
	}

	entries, err := os.ReadDir(dst)
	if err != nil {
		return err
	}

	if len(entries) != 0 {
		return fmt.Errorf("directory is not empty")
	}

	wg := sync.WaitGroup{}

	fmt.Println("Cloning repo...")

	var cloneErr error
	wg.Go(func() {
		cloneDst := filepath.Join(dst, ".bare")
		err := Clone(repo.URL, cloneDst, func() string { return "--bare" }, func() string { return "--single-branch" })
		if err != nil {
			cloneErr = err
			return
		}
	})

	err = os.WriteFile(filepath.Join(dst, ".git"), []byte("gitdir: ./.bare"), os.ModePerm)
	if err != nil {
		return err
	}

	wg.Wait()

	if cloneErr != nil {
		os.RemoveAll(dst)
		return cloneErr
	}

	fmt.Println("Configuring remote...")
	err = configRemote(dst)
	if err != nil {
		return err
	}

	fmt.Println("Fetching remote...")
	err = Fetch(dst, "--all")
	if err != nil {
		return err
	}

	fmt.Println("Creating", repo.DefaultBranch, "worktree...")

	_, err = CreateWorktree("", dst, repo.DefaultBranch, repo.DefaultBranch)
	if err != nil {
		return err
	}

	fmt.Println("All done!")
	fmt.Printf("Create worktrees using: \n`wiz add <path> [-b create] <branch>`\n\tor\n`git worktree add <path> [-b create] <branch>`\n")

	return nil
}

// CreateWorktree creates a worktree on `base` branch  at `dst` path
// with `branch`.
//
// If branch name is
//   - already present, it will create a worktree for it
//   - not present, it will create a new branch
//   - empty then the last element of `dst` is used as branch name
func CreateWorktree(base, repoDir, dst, branch string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	wt := Worktree{Path: dst, Parent: base, Branch: branch}
	args, err := wt.addArgs()
	if err != nil {
		return "", err
	}

	cmd := exec.CommandContext(ctx, "git", args...)

	cmd.Dir = repoDir

	cmd.Stdout = os.Stdout

	err = cmd.Run()
	if err != nil {
		return "", err
	}

	return wt.Path, nil
}

// RemoveWorktree will remove the worktree at `dst`.
// It will return true if the worktree did exist and was removed, false otherwise.
func RemoveWorktree(p string) (bool, error) {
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

// ListWorktrees returns all the worktrees for a git repository.
// `base` can be any branch of the repository.
func ListWorktrees(base string) ([]Worktree, error) {
	return nil, nil
}

func MoveWorktrees(wt Worktree, dst string) (bool, error) {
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

func configRemote(dst string) error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*60)
	defer cancel()

	var args []string

	args = append(args, "config", "remote.origin.fetch", "+refs/heads/*:refs/remotes/origin/*")

	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dst

	return cmd.Run()

}

func createDir(dst string) (os.FileInfo, error) {
	err := os.MkdirAll(dst, os.ModePerm)
	if err != nil {
		return nil, err
	}

	return os.Stat(dst)
}
