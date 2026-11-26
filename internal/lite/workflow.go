package lite

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	zlib "github.com/heartleo/zlib/internal/zlib"
)

// downloadOne fetches a book's detail (to resolve the current download URL),
// downloads it into dir, and renames the saved file to base.extension.
func bookRef(b zlib.Book) string {
	if b.Hash != "" {
		return b.ID + ":" + b.Hash
	}
	return b.ID
}

func downloadOne(ctx context.Context, req *mcp.CallToolRequest, c *zlib.Client, id, dir, base string) (downloadOut, error) {
	book, err := c.FetchBookContext(ctx, id)
	if err != nil {
		return downloadOut{}, fmt.Errorf("fetch book: %w", err)
	}
	if book.DownloadURL == "" {
		return downloadOut{}, fmt.Errorf("no download URL for book %s", id)
	}
	progress := progressFn(ctx, req, book.Name)
	dl, err := c.DownloadWithContext(ctx, book.DownloadURL, dir, progress)
	if err != nil {
		return downloadOut{}, err
	}
	ext := strings.ToLower(strings.TrimSpace(book.Extension))
	if ext == "" {
		ext = strings.TrimPrefix(strings.ToLower(filepath.Ext(dl.FilePath)), ".")
	}
	final := dl.FilePath
	if strings.TrimSpace(base) != "" {
		final = filepath.Join(dir, sanitize(base)+"."+ext)
		if dl.FilePath != final {
			if err := os.Rename(dl.FilePath, final); err != nil {
				return downloadOut{}, fmt.Errorf("rename to final name: %w", err)
			}
		}
	}
	abs, _ := filepath.Abs(final)
	return downloadOut{ID: id, Name: book.Name, Path: abs, Size: dl.Size}, nil
}

func progressFn(ctx context.Context, req *mcp.CallToolRequest, name string) func(int64, int64) {
	if req == nil || req.Params == nil || req.Session == nil {
		return nil
	}
	token := req.Params.GetProgressToken()
	if token == nil {
		return nil
	}
	last := int64(-1)
	return func(written, total int64) {
		if total <= 0 {
			return
		}
		step := min(written*100/total/10*10, 100)
		if step <= last {
			return
		}
		last = step
		_ = req.Session.NotifyProgress(ctx, &mcp.ProgressNotificationParams{
			ProgressToken: token, Progress: float64(step), Total: float64(100),
			Message: fmt.Sprintf("Downloading %s (%d%%)", name, step),
		})
	}
}

var illegalName = regexp.MustCompile(`[/\\:*?"<>|]`)

func sanitize(s string) string {
	s = strings.TrimSpace(s)
	s = illegalName.ReplaceAllString(s, "")
	s = strings.Trim(s, " .")
	if s == "" {
		return "book"
	}
	if len(s) > 120 {
		s = s[:120]
	}
	return s
}

// sizeMB parses strings like "1.89 MB", "816 KB", "5.06 GB" into megabytes.
func sizeMB(s string) float64 {
	s = strings.ToUpper(strings.TrimSpace(s))
	fields := strings.Fields(s)
	if len(fields) == 0 {
		return 0
	}
	v, _ := strconv.ParseFloat(fields[0], 64)
	unit := ""
	if len(fields) > 1 {
		unit = fields[1]
	}
	switch {
	case strings.HasPrefix(unit, "GB"):
		return v * 1024
	case strings.HasPrefix(unit, "KB"):
		return v / 1024
	case strings.HasPrefix(unit, "B") && !strings.HasPrefix(unit, "MB"):
		return v / (1024 * 1024)
	default: // MB and unknown
		return v
	}
}

// editionScore ranks a search result for the workflow. Higher is better.
// Rules: Chinese first; single book over bundles; moderate file size; clean name.
func editionScore(b zlib.Book) int {
	score := 0
	lang := strings.ToLower(b.Language)
	if lang == "" || strings.Contains(lang, "chinese") || strings.Contains(lang, "zh") {
		score += 40
	}
	name := strings.ToLower(b.Name)
	bundle := false
	for _, kw := range []string{"套装", "全集", "三部曲", "四部曲", "系列", "文集", "共", "盒装", "collection", "series", "box set", " omnibus"} {
		if strings.Contains(name, kw) {
			bundle = true
			break
		}
	}
	if !bundle {
		score += 30
	}
	mb := sizeMB(b.Size)
	// Prefer moderate sizes: big scans on the CDN time out repeatedly.
	switch {
	case mb >= 0.2 && mb <= 8:
		score += 20
	case mb > 8 && mb <= 15:
		score += 5
	case mb > 15:
		score -= 20
	}
	if strings.TrimSpace(b.Publisher) != "" {
		score += 5
	}
	return score
}

func pickEdition(books []zlib.Book, wantExt string, used map[string]bool) *zlib.Book {
	var best *zlib.Book
	bestScore := -1 << 30
	for i := range books {
		b := &books[i]
		if used[b.ID] {
			continue
		}
		if !strings.EqualFold(strings.TrimSpace(b.Extension), wantExt) {
			continue
		}
		s := editionScore(*b)
		if s > bestScore {
			bestScore = s
			best = b
		}
	}
	return best
}

func handleBookSet(ctx context.Context, req *mcp.CallToolRequest, in bookSetInput, downloadDir string) (*mcp.CallToolResult, bookSetOut, error) {
	title := strings.TrimSpace(in.Title)
	if title == "" {
		return fail[bookSetOut](fmt.Errorf("title must not be empty"))
	}
	parent := strings.TrimSpace(in.Dir)
	if parent == "" {
		parent = downloadDir
	}
	parentAbs, err := resolveDir(parent)
	if err != nil {
		return fail[bookSetOut](err)
	}

	c, err := newClient()
	if err != nil {
		return fail[bookSetOut](err)
	}
	defer c.CloseIdleConnections()

	res, err := c.SearchContext(ctx, title, 1, 30, nil)
	if err != nil {
		return fail[bookSetOut](fmt.Errorf("search: %w", err))
	}
	out := bookSetOut{Title: title}
	folder := sanitize(title)
	out.Folder = filepath.Join(parentAbs, folder)
	if err := os.MkdirAll(out.Folder, 0o755); err != nil {
		return fail[bookSetOut](err)
	}

	used := map[string]bool{}
	warnings := []string{}
	// EPUB first, then PDF: the two formats the shared workflow keeps.
	for _, ext := range []string{"epub", "pdf"} {
		b := pickEdition(res.Books, ext, used)
		if b == nil {
			warnings = append(warnings, "no "+strings.ToUpper(ext)+" edition found among results")
			continue
		}
		ref := bookRef(*b)
		used[b.ID] = true
		dl, err := downloadOne(ctx, req, c, ref, out.Folder, folder)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("%s download failed: %v", strings.ToUpper(ext), err))
			continue
		}
		out.Files = append(out.Files, dl)
	}
	out.Warnings = warnings
	return nil, out, nil
}
