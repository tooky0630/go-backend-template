package scaffold

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const templateURL = "https://github.com/tooky0630/go-backend-template/archive/main.tar.gz"

// Run downloads the template and scaffolds a new project.
func Run(appName, targetDir string) error {
	resp, err := http.Get(templateURL)
	if err != nil {
		return fmt.Errorf("download template: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download template: HTTP %d", resp.StatusCode)
	}

	gzr, err := gzip.NewReader(resp.Body)
	if err != nil {
		return fmt.Errorf("decompress: %w", err)
	}
	defer gzr.Close()

	tr := tar.NewReader(gzr)

	var rootPrefix string

	for {
		header, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("read tar: %w", err)
		}

		// Detect root prefix from the first directory entry
		// GitHub archive format: go-backend-template-main/
		if rootPrefix == "" && header.Typeflag == tar.TypeDir {
			rootPrefix = header.Name
			continue
		}

		// Skip the root directory entry itself
		if header.Typeflag == tar.TypeDir && header.Name == rootPrefix {
			continue
		}

		// Strip root prefix to get relative path
		relPath := strings.TrimPrefix(header.Name, rootPrefix)
		if relPath == "" {
			continue
		}

		if shouldSkip(relPath) {
			continue
		}

		destPath := filepath.Join(targetDir, relPath)

		switch header.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(destPath, 0o755); err != nil {
				return fmt.Errorf("create dir %s: %w", destPath, err)
			}

		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
				return fmt.Errorf("create dir %s: %w", filepath.Dir(destPath), err)
			}

			content, err := io.ReadAll(tr)
			if err != nil {
				return fmt.Errorf("read %s: %w", relPath, err)
			}

			replaced := strings.ReplaceAll(string(content), "go-backend-template", appName)

			mode := header.FileInfo().Mode()
			if err := os.WriteFile(destPath, []byte(replaced), mode); err != nil {
				return fmt.Errorf("write %s: %w", destPath, err)
			}
		}
	}

	fmt.Printf("\nDone! Project %s created at %s\n\n", appName, targetDir)
	fmt.Println("Next steps:")
	fmt.Printf("  cd %s\n", appName)
	fmt.Println("  make dev")

	return nil
}

// shouldSkip returns true for files/dirs that should not be included in the scaffolded project.
func shouldSkip(relPath string) bool {
	parts := strings.Split(filepath.ToSlash(relPath), "/")
	if len(parts) == 0 {
		return false
	}

	root := parts[0]
	switch root {
	case "cli", "logs", "bin":
		return true
	}

	return false
}
