package asset

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"sort"
	"strings"
	"sync"

	"github.com/goiridium/iridium/static"
)

// BuildHeader carries a BuildID: a panel link sends that of the page it is
// on, and the server answers every htmx request with its own.
const BuildHeader = "X-Iridium-Build"

// BuildID names the scripts and stylesheets this build of the app puts in a
// page: a hash of Iridium's bundle and of each registered asset's URL, which
// holds the version of a served file. Every start of the same build has the
// same one, so a page with another was opened before a deploy. An external
// asset counts by its URL alone: one that holds the time the app started
// makes each start look like a new build.
func BuildID() string {
	reg.mu.RLock()
	id := reg.buildID
	reg.mu.RUnlock()
	if id != "" {
		return id
	}

	reg.mu.Lock()
	defer reg.mu.Unlock()
	urls := make([]string, 0, len(reg.assets))
	for _, a := range reg.assets {
		urls = append(urls, a.servedURL())
	}
	// The order they are registered in may change from one start to the next.
	sort.Strings(urls)
	sum := sha256.Sum256([]byte(bundleHash() + "\n" + strings.Join(urls, "\n")))
	reg.buildID = hex.EncodeToString(sum[:])[:versionLength]
	return reg.buildID
}

// bundleHash is the hash of the files in Iridium's bundle. They are embedded,
// so they can always be read and never change while the app runs.
var bundleHash = sync.OnceValue(func() string {
	hash := sha256.New()
	_ = fs.WalkDir(static.FS, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		content, err := static.FS.ReadFile(name)
		fmt.Fprintf(hash, "%s %d\n%s", name, len(content), content)
		return err
	})
	return hex.EncodeToString(hash.Sum(nil))
})
