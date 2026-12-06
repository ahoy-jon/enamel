package subsume

import (
	"archive/tar"
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
)

func cleanGitEnv() []string {
	var env []string
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "GIT_DIR=") ||
			strings.HasPrefix(kv, "GIT_WORK_TREE=") ||
			strings.HasPrefix(kv, "GIT_INDEX_FILE=") ||
			strings.HasPrefix(kv, "GIT_COMMON_DIR=") {
			continue
		}
		env = append(env, kv)
	}
	return env
}

func runGit(dir string, args ...string) ([]byte, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = cleanGitEnv()
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("git %s: %w (%s)", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return stdout.Bytes(), nil
}

func isHexSHA40(s string) bool {
	if len(s) != 40 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return true
}

// materializeRef extracts the enclosing CUE module (or package subtree) at git ref
// into a temporary directory using `git archive` and returns the directory matching
// workDir's relative position within the archive.
func materializeRef(workDir, ref string) (targetDir, commitSHA string, cleanup func(), err error) {
	if ref == "" || strings.HasPrefix(ref, "-") {
		return "", "", nil, fmt.Errorf("invalid git ref %q", ref)
	}

	out, err := runGit(workDir, "rev-parse", "--verify", "--end-of-options", ref+"^{commit}")
	if err != nil {
		return "", "", nil, err
	}
	commitSHA = strings.TrimSpace(string(out))
	if !isHexSHA40(commitSHA) {
		return "", "", nil, fmt.Errorf("unexpected commit SHA %q", commitSHA)
	}

	prefixBytes, err := runGit(workDir, "rev-parse", "--show-prefix")
	if err != nil {
		return "", "", nil, err
	}
	prefix := strings.Trim(strings.TrimSpace(string(prefixBytes)), "/")

	// Walk up the commit tree to find the nearest enclosing cue.mod/module.cue.
	archivePrefix := prefix
	probe := prefix
	for {
		spec := commitSHA + ":cue.mod/module.cue"
		if probe != "" {
			spec = commitSHA + ":" + probe + "/cue.mod/module.cue"
		}
		if _, err := runGit(workDir, "cat-file", "-e", spec); err == nil {
			archivePrefix = probe
			break
		}
		if probe == "" {
			break
		}
		next := path.Dir(probe)
		if next == "." {
			probe = ""
		} else {
			probe = next
		}
	}

	treeSpec := commitSHA
	if archivePrefix != "" {
		treeSpec = commitSHA + ":" + archivePrefix
	}

	tarBytes, err := runGit(workDir, "archive", "--format=tar", treeSpec)
	if err != nil {
		return "", "", nil, err
	}

	tmpDir, err := os.MkdirTemp("", "enamel-subsume-*")
	if err != nil {
		return "", "", nil, err
	}
	cleanup = func() { _ = os.RemoveAll(tmpDir) }

	if err := extractTarSafely(tarBytes, tmpDir); err != nil {
		cleanup()
		return "", "", nil, err
	}

	relWithinArchive := ""
	if archivePrefix == "" {
		relWithinArchive = prefix
	} else if prefix != archivePrefix {
		relWithinArchive = strings.TrimPrefix(prefix, archivePrefix+"/")
	}

	targetDir = tmpDir
	if relWithinArchive != "" {
		targetDir = filepath.Join(tmpDir, filepath.FromSlash(relWithinArchive))
	}
	return targetDir, commitSHA, cleanup, nil
}

func extractTarSafely(data []byte, destRoot string) error {
	cleanRoot := filepath.Clean(destRoot)
	tr := tar.NewReader(bytes.NewReader(data))

	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}

		cleanName := filepath.Clean(hdr.Name)
		if cleanName == "." {
			continue
		}
		if filepath.IsAbs(cleanName) || strings.HasPrefix(cleanName, ".."+string(filepath.Separator)) || cleanName == ".." {
			return fmt.Errorf("tar entry escapes destination: %q", hdr.Name)
		}

		dst := filepath.Join(cleanRoot, cleanName)
		if !strings.HasPrefix(dst, cleanRoot+string(filepath.Separator)) {
			return fmt.Errorf("tar entry escapes destination: %q", hdr.Name)
		}

		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(dst, 0o755); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
				return err
			}
			f, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, os.FileMode(hdr.Mode)&0o755)
			if err != nil {
				return err
			}
			if _, err := io.Copy(f, tr); err != nil {
				_ = f.Close()
				return err
			}
			if err := f.Close(); err != nil {
				return err
			}
		case tar.TypeSymlink:
			target := hdr.Linkname
			if filepath.IsAbs(target) {
				return fmt.Errorf("tar symlink has absolute target: %q -> %q", hdr.Name, target)
			}
			resolved := filepath.Clean(filepath.Join(filepath.Dir(dst), target))
			if resolved != cleanRoot && !strings.HasPrefix(resolved, cleanRoot+string(filepath.Separator)) {
				return fmt.Errorf("tar symlink escapes destination: %q -> %q", hdr.Name, target)
			}
			if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
				return err
			}
			if err := os.Symlink(target, dst); err != nil {
				return err
			}
		}
	}
}
