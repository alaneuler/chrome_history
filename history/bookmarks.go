package history

import (
	"encoding/json"
	"log/slog"
	"maps"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"
)

type bookmarkNode struct {
	Children  []bookmarkNode `json:"children"`
	DateAdded string         `json:"date_added"`
	ID        string         `json:"id"`
	Name      string         `json:"name"`
	Type      string         `json:"type"`
	URL       string         `json:"url"`
}

func queryBookmarks(path, query string) []*EntryDao {
	file, err := os.Open(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		slog.Error("Open Chrome bookmarks", "error", err)
		return nil
	}
	defer file.Close()

	var bookmarks struct {
		Roots map[string]bookmarkNode `json:"roots"`
	}
	if err := json.NewDecoder(file).Decode(&bookmarks); err != nil {
		slog.Error("Read Chrome bookmarks", "error", err)
		return nil
	}

	query = strings.ToLower(query)
	var entries []*EntryDao
	var visit func(bookmarkNode)
	visit = func(node bookmarkNode) {
		for _, child := range node.Children {
			visit(child)
		}
		if node.Type != "url" || node.URL == "" {
			return
		}
		if !strings.Contains(strings.ToLower(node.Name), query) &&
			!strings.Contains(strings.ToLower(node.URL), query) {
			return
		}

		// Use negative IDs for bookmarks, so they don't collide with
		// history items.
		id, _ := strconv.ParseInt(node.ID, 10, 64)
		added, _ := strconv.ParseInt(node.DateAdded, 10, 64)
		entries = append(entries, &EntryDao{
			ID:            -id,
			Title:         node.Name,
			URL:           node.URL,
			LastVisitTime: added,
		})
	}
	for _, name := range slices.Sorted(maps.Keys(bookmarks.Roots)) {
		visit(bookmarks.Roots[name])
	}
	return entries
}

// Combine bookmarks and history, but prefer history data when
// present.
func mergeBookmarks(history, bookmarks []*EntryDao, limit int) []*EntryDao {
	seen := make(map[string]bool)
	var entries []*EntryDao
	for _, entry := range filter(append(history, bookmarks...)) {
		if !seen[entry.URL] {
			entries = append(entries, entry)
			seen[entry.URL] = true
		}
	}
	sort.SliceStable(entries, func(i, j int) bool {
		return entries[i].LastVisitTime > entries[j].LastVisitTime
	})
	if limit > 0 && len(entries) > limit {
		return entries[:limit]
	}
	return entries
}
