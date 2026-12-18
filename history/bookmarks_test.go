package history

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestQueryBookmarks(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Bookmarks")
	assert.Empty(t, queryBookmarks(path, "go"))

	const bookmarks = `{"roots": {
		"bookmark_bar": {"children": [
			{"type":"folder", "name":"Guides", "children":[
				{"type":"url", "id":"42", "name":"Go Documentation",
				 "url":"https://go.dev/doc/", "date_added":"13217472000000000"}
			]}
		]},
		"other": {"children": [
			{"type":"url", "id":"43", "name":"Example", "url":"https://example.org/"}
		]}
	}}`
	require.NoError(t, os.WriteFile(path, []byte(bookmarks), 0600))

	doc := &EntryDao{ID: -42, Title: "Go Documentation", URL: "https://go.dev/doc/", LastVisitTime: 13217472000000000}
	example := &EntryDao{ID: -43, Title: "Example", URL: "https://example.org/"}
	assert.Equal(t, []*EntryDao{doc}, queryBookmarks(path, "GO DOC"))
	assert.Equal(t, []*EntryDao{doc}, queryBookmarks(path, "GO.DEV"))
	assert.Equal(t, []*EntryDao{doc, example}, queryBookmarks(path, ""))
	assert.Empty(t, queryBookmarks(path, "Guides"))
}

func TestMergeBookmarks(t *testing.T) {
	history := []*EntryDao{
		{ID: 1, URL: "https://example.org/", LastVisitTime: 20},
		{ID: 2, URL: "https://example.org/old", LastVisitTime: 10},
	}
	bookmarks := []*EntryDao{
		{ID: -1, URL: "https://example.org/", LastVisitTime: 40},
		{ID: -2, URL: "https://example.org/new", LastVisitTime: 30},
	}
	assert.Equal(t, []*EntryDao{bookmarks[1], history[0]}, mergeBookmarks(history, bookmarks, 2))
}
