// Package exclude manages a repository's .git/info/exclude file.
//
// Git reads ignore rules from two kinds of file. A .gitignore is committed
// and shared with everyone who clones the repository. .git/info/exclude uses
// the same pattern syntax but stays on the local machine and is never
// committed. Shadows writes only the second, so tracking a personal file
// never changes what the rest of the team sees.
//
// Callers name the package with each call, as in exclude.Add, so the
// function names leave out the word "exclude".
package exclude

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// FilePath returns the path to a repository's info/exclude file.
//
// info/exclude holds ignore patterns that are not committed to the repo.
// It's perfect for personal ignore rules that shouldn't affect the team.
//
// In an ordinary clone .git is a directory, and the file is .git/info/exclude.
// In a linked worktree (made by `git worktree add`) or a submodule, .git is a
// small text file instead. Its one line, "gitdir: <path>", names the real git
// directory somewhere else. A linked worktree's git directory also holds a
// "commondir" file naming the directory it shares with the main checkout, and
// info/exclude lives in that shared directory, because every worktree of a
// repository reads the same exclude file. FilePath follows the same two files
// git follows, so it returns the path `git rev-parse --git-path info/exclude`
// prints, without running git.
//
// Parameters:
//
//	repoPath: absolute path to the Git repository's work tree (the directory containing .git)
//
// Returns:
//   - path to the info/exclude file git reads for this work tree
//   - error if the directory has no .git, or a pointer file in the chain names nothing
func FilePath(repoPath string) (string, error) {
	gitDir, err := gitDirOf(repoPath)
	if err != nil {
		return "", err
	}

	commonDir, err := commonDirOf(gitDir)
	if err != nil {
		return "", err
	}

	// filepath.Join handles OS-specific path separators
	return filepath.Join(commonDir, "info", "exclude"), nil
}

// gitDirOf returns a work tree's git directory: .git itself where it is a
// directory, or the directory a .git file's "gitdir:" line names.
func gitDirOf(repoPath string) (string, error) {
	dotGit := filepath.Join(repoPath, ".git")

	// os.Stat follows symlinks and reports whether .git is a file or a directory
	info, err := os.Stat(dotGit)
	if err != nil {
		if os.IsNotExist(err) {
			return "", fmt.Errorf("not a git repository: %s", repoPath)
		}
		return "", fmt.Errorf("failed to access .git: %w", err)
	}

	if info.IsDir() {
		return dotGit, nil
	}

	// .git is a file, as in a linked worktree or a submodule.
	// Git writes a relative gitdir path relative to the work tree.
	target, err := readPointer(dotGit, "gitdir: ")
	if err != nil {
		return "", err
	}
	return resolvePointer(repoPath, target), nil
}

// commonDirOf returns the directory a git directory shares with the main
// checkout: the path its "commondir" file names, or the git directory itself
// where that file is absent, as in an ordinary clone or a submodule.
func commonDirOf(gitDir string) (string, error) {
	commonFile := filepath.Join(gitDir, "commondir")
	if _, err := os.Stat(commonFile); err != nil {
		if os.IsNotExist(err) {
			return gitDir, nil
		}
		return "", fmt.Errorf("failed to access %s: %w", commonFile, err)
	}

	// Git writes a relative commondir path relative to the git directory
	// holding the file, usually "../.." from .git/worktrees/<name>.
	target, err := readPointer(commonFile, "")
	if err != nil {
		return "", err
	}
	return resolvePointer(gitDir, target), nil
}

// readPointer reads the path a one-line pointer file names after prefix.
//
// The ".git" file of a linked worktree holds "gitdir: <path>", and a
// "commondir" file holds the bare path, so its prefix is "".
func readPointer(path, prefix string) (string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("failed to read %s: %w", path, err)
	}

	// strings.Cut splits at the first newline; the pointer is the first line
	firstLine, _, _ := strings.Cut(string(raw), "\n")

	// strings.CutPrefix reports whether the line started with prefix at all
	target, found := strings.CutPrefix(strings.TrimSpace(firstLine), prefix)
	if !found || target == "" {
		return "", fmt.Errorf("%s names no git directory", path)
	}
	return target, nil
}

// resolvePointer turns a pointer file's target into a usable path.
//
// Git writes forward slashes on every platform, so filepath.FromSlash converts
// them for Windows. An absolute target stands as it is. A relative target is
// joined onto base, which the caller passes as the directory that git measured
// the target from.
func resolvePointer(base, target string) string {
	target = filepath.FromSlash(target)
	if filepath.IsAbs(target) {
		return filepath.Clean(target)
	}
	return filepath.Join(base, target)
}

// Add adds a path pattern to .git/info/exclude.
//
// This ensures the file is ignored by Git in your local repository
// without modifying .gitignore (which would affect the whole team).
//
// Parameters:
//
//	repoPath: absolute path to the Git repository
//	pattern: the pattern to add (e.g., "tests/test_chris_*" or "scripts/my_helper.sh")
//
// Returns:
//   - error if the operation fails
//
// Notes:
//   - If the pattern already exists, this is a no-op (not an error)
//   - Creates .git/info/exclude if it doesn't exist
//   - Preserves existing entries in the file
func Add(repoPath, pattern string) (err error) {
	excludePath, err := FilePath(repoPath)
	if err != nil {
		return err
	}

	// Ensure the info directory exists in the shared git directory
	infoDir := filepath.Dir(excludePath)
	if err := os.MkdirAll(infoDir, 0o755); err != nil {
		return fmt.Errorf("failed to create %s: %w", infoDir, err)
	}

	// Check if pattern already exists
	exists, err := patternExists(excludePath, pattern)
	if err != nil {
		return err
	}
	if exists {
		// Pattern already in exclude file, nothing to do
		return nil
	}

	// Open file in append mode
	// os.O_APPEND: append to end of file
	// os.O_CREATE: create file if it doesn't exist
	// os.O_RDWR: open for reading and writing, so the last byte can be read
	// The | operator combines these flags (bitwise OR)
	//
	// 0644 permissions: owner can read/write, group and others can only read
	file, err := os.OpenFile(excludePath, os.O_APPEND|os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return fmt.Errorf("failed to open exclude file: %w", err)
	}
	// Close always runs on return; on this append-write a Close error can mean the
	// pattern never persisted, so surface it via the named return unless an earlier
	// error already applies.
	defer func() {
		if cerr := file.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("failed to close exclude file: %w", cerr)
		}
	}()

	// A file edited by hand may end without a newline. Appending straight after
	// that last line would join it and the pattern into one line, which matches
	// neither. So the pattern starts on a new line in that case.
	lead, err := newlineBefore(file)
	if err != nil {
		return err
	}

	// Write the pattern followed by a newline
	// _ ignores the number of bytes written (we don't need it)
	// We check the error though!
	if _, err := fmt.Fprintf(file, "%s%s\n", lead, pattern); err != nil {
		return fmt.Errorf("failed to write to exclude file: %w", err)
	}

	return nil
}

// newlineBefore returns "\n" when file has content whose last byte is not a
// newline, and "" otherwise, so an append always starts on its own line.
func newlineBefore(file *os.File) (string, error) {
	info, err := file.Stat()
	if err != nil {
		return "", fmt.Errorf("failed to check exclude file: %w", err)
	}
	if info.Size() == 0 {
		return "", nil
	}

	// ReadAt reads at an offset without moving the append position
	last := make([]byte, 1)
	if _, err := file.ReadAt(last, info.Size()-1); err != nil {
		return "", fmt.Errorf("failed to read the end of the exclude file: %w", err)
	}
	if last[0] == '\n' {
		return "", nil
	}
	return "\n", nil
}

// Remove removes a path pattern from .git/info/exclude.
//
// This is used when promoting a shadow file to the work repository.
// Once promoted, we want Git to start tracking it.
//
// Parameters:
//
//	repoPath: absolute path to the Git repository
//	pattern: the pattern to remove (must match exactly)
//
// Returns:
//   - error if the operation fails
//
// Notes:
//   - If the pattern doesn't exist, this is a no-op (not an error)
//   - Preserves all other entries in the file
func Remove(repoPath, pattern string) error {
	excludePath, err := FilePath(repoPath)
	if err != nil {
		return err
	}

	// Read all lines from the file
	lines, err := readLines(excludePath)
	if err != nil {
		return err
	}

	// Filter out the pattern we want to remove
	// We'll build a new slice without that line
	var newLines []string
	for _, line := range lines {
		if !lineMatches(line, pattern) {
			newLines = append(newLines, line)
		}
	}

	// Equal lengths mean no line matched, so there is nothing to write.
	// writeLines creates a missing file, so returning here also keeps an
	// absent exclude file absent.
	if len(newLines) == len(lines) {
		return nil
	}

	// Write the filtered lines back to the file
	// This overwrites the entire file
	return writeLines(excludePath, newLines)
}

// Contains checks if a pattern exists in .git/info/exclude.
//
// Useful for checking if a file is already being excluded before adding it.
func Contains(repoPath, pattern string) (bool, error) {
	excludePath, err := FilePath(repoPath)
	if err != nil {
		return false, err
	}

	return patternExists(excludePath, pattern)
}

// patternExists checks if a pattern exists in the exclude file.
//
// This is a helper function (unexported, starts with lowercase).
// It's only used within this package.
func patternExists(excludePath, pattern string) (bool, error) {
	// Read all lines
	lines, err := readLines(excludePath)
	if err != nil {
		return false, err
	}

	// Check each line
	for _, line := range lines {
		if lineMatches(line, pattern) {
			return true, nil
		}
	}

	return false, nil
}

// lineMatches reports whether a line of the exclude file holds pattern.
//
// strings.TrimSpace removes leading/trailing whitespace, so both "pattern"
// and "  pattern  " match. Finding a pattern and removing it both ask here,
// so a line that one of them matches is always a line the other matches.
func lineMatches(line, pattern string) bool {
	return strings.TrimSpace(line) == pattern
}

// readLines reads all lines of the exclude file and returns them as a slice of
// strings.
//
// Git treats a missing exclude file as one with no patterns, so a missing file
// gives no lines rather than an error. A nil slice is an empty slice in Go:
// len is 0 and a range loop over it runs zero times, so callers need no check.
func readLines(path string) ([]string, error) {
	// Open file for reading
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	// This is a read-only handle, so a Close error cannot lose data — ignore it.
	defer func() { _ = file.Close() }()

	// bufio.Scanner reads the file line by line efficiently
	// It's better than reading the whole file into memory for large files
	var lines []string
	scanner := bufio.NewScanner(file)

	// scanner.Scan() returns true if there's another line to read
	// It returns false when we reach EOF or encounter an error
	for scanner.Scan() {
		// scanner.Text() returns the current line as a string
		lines = append(lines, scanner.Text())
	}

	// Check if scanner stopped due to an error (not just EOF)
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading file: %w", err)
	}

	return lines, nil
}

// writeLines writes a slice of strings to a file, one per line.
//
// This overwrites the file completely.
func writeLines(path string, lines []string) (err error) {
	// os.O_WRONLY: open for writing
	// os.O_CREATE: create if doesn't exist
	// os.O_TRUNC: truncate (clear) the file if it exists
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	// On a write, a failed Close can mean buffered data never reached disk, so
	// surface it via the named return — unless an earlier error already applies.
	defer func() {
		if cerr := file.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("failed to close file: %w", cerr)
		}
	}()

	// bufio.Writer buffers writes for efficiency
	// Instead of writing each line individually to disk,
	// it batches them together
	writer := bufio.NewWriter(file)

	for _, line := range lines {
		// Write the line with a newline
		if _, err := fmt.Fprintln(writer, line); err != nil {
			return fmt.Errorf("failed to write line: %w", err)
		}
	}

	// Flush explicitly before the deferred Close; a flush error means the write
	// did not fully reach the file and must not be swallowed.
	if err := writer.Flush(); err != nil {
		return fmt.Errorf("failed to flush writes: %w", err)
	}

	return nil
}
