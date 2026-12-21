package upgrade

import (
	"os"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/qq563778000-lgtm/zhi-ops/core/utils/common"
)

var backupTimestampSuffixRe = regexp.MustCompile(`-(\d{14})$`)

type backupEntry struct {
	name      string
	version   string
	timestamp string
	modTime   int64
}

func DropBackupCopies(installDir, backupCopies string) error {
	copies, _ := strconv.Atoi(strings.TrimSpace(backupCopies))
	if copies <= 0 {
		return nil
	}
	backupDir := path.Join(installDir, "zhiops/tmp/upgrade")
	upgradeDir, err := os.ReadDir(backupDir)
	if err != nil {
		return err
	}
	var entries []backupEntry
	for _, item := range upgradeDir {
		if !item.IsDir() || (!strings.HasPrefix(item.Name(), "v") && !strings.HasPrefix(item.Name(), EdgeTag+"-")) {
			continue
		}
		entry := backupEntry{
			name:    item.Name(),
			version: item.Name(),
		}
		if m := backupTimestampSuffixRe.FindStringSubmatch(item.Name()); len(m) == 2 {
			entry.timestamp = m[1]
			entry.version = strings.TrimSuffix(item.Name(), "-"+m[1])
		}
		if info, statErr := item.Info(); statErr == nil {
			entry.modTime = info.ModTime().UnixNano()
		}
		entries = append(entries, entry)
	}
	if len(entries) <= copies {
		return nil
	}
	sort.Slice(entries, func(i, j int) bool {
		// Prefer explicit timestamp suffix (newest first), then semantic version, then mtime.
		if entries[i].timestamp != "" && entries[j].timestamp != "" && entries[i].timestamp != entries[j].timestamp {
			return entries[i].timestamp > entries[j].timestamp
		}
		if entries[i].version != entries[j].version {
			return common.ComparePanelVersion(entries[i].version, entries[j].version)
		}
		return entries[i].modTime > entries[j].modTime
	})
	for i := copies; i < len(entries); i++ {
		_ = os.RemoveAll(path.Join(backupDir, entries[i].name))
	}
	return nil
}
