package ozsuite

import (
	"fmt"
	"hash/fnv"
	"os"
	"path/filepath"
	"slices"
	"sync"
)

// AssetVersion is a short version of the public assets, added to their URLs
// as ?v=.
//
// The assets are served with a one year, immutable cache, so a browser keeps
// a stylesheet until its URL changes. The version is a hash of the files'
// content, read once: it changes exactly when an asset changes.
var AssetVersion = sync.OnceValue(func() string {
	h := fnv.New32a()
	css, _ := filepath.Glob("public/css/*.css")
	js, _ := filepath.Glob("public/js/*.js")
	for _, path := range slices.Concat(css, js) {
		content, _ := os.ReadFile(path)
		h.Write(content)
	}

	return fmt.Sprintf("%08x", h.Sum32())
})
