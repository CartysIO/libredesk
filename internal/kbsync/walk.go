package kbsync

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// walkSourceDocs visits every importable markdown doc under the KB checkout.
func walkSourceDocs(sourceRoot string, visit func(path string, doc sourceDoc) error) (skipped int, err error) {
	docsDir := filepath.Join(sourceRoot, docsContentDir)
	walkErr := filepath.WalkDir(docsDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(strings.ToLower(d.Name()), ".md") {
			return nil
		}
		doc, err := docFromPath(sourceRoot, path)
		if err != nil {
			if errors.Is(err, ErrSkipDoc) {
				skipped++
				return nil
			}
			return fmt.Errorf("%s: %w", path, err)
		}
		return visit(path, doc)
	})
	return skipped, walkErr
}
