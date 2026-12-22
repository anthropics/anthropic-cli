package core

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"iter"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/anthropics/anthropic-cli/v2/internal/securefs"
)

// URLFetcher materializes a URL-referenced resource into a local directory and
// reports the immutable revision it resolved to.
type URLFetcher interface {
	// Fetch downloads rawURL. When pin carries a revision the fetcher must
	// return exactly that rather than whatever the URL's branch currently
	// points at.
	Fetch(ctx context.Context, rawURL string, pin URLPin) (*FetchedURL, error)
}

// URLPin is what the lockfile remembers about a URL so a later apply lands
// on the same content without asking the host again.
type URLPin struct {
	// Revision is the immutable identifier the URL resolved to — a commit SHA
	// for GitHub.
	Revision string
	// Subpath is where in that revision the resource lives. A tree URL does
	// not say where the branch name ends and the path begins; this records
	// the answer so a pinned fetch need not rediscover it.
	Subpath string
}

// FetchedURL is a URL-referenced resource materialized on local disk.
type FetchedURL struct {
	// Dir is the local directory the URL was materialized into.
	Dir string
	URLPin
}

// maxArchiveBytes caps a downloaded tarball. URL-sourced resources are
// documentation-sized; anything larger is a misaimed URL, and decompressing it
// unbounded would be a gift to whoever controls that repo.
const maxArchiveBytes = 64 << 20 // 64 MiB

// maxArchiveEntries caps the files and directories in it, which may be empty.
const maxArchiveEntries = 100_000

// GitHubFetcher fetches resources from github.com tree URLs. Other hosts get a
// clear error rather than a half-working guess. Build one with
// NewGitHubFetcher; the zero value has no cache to record fetches in.
type GitHubFetcher struct {
	HTTPClient *http.Client
	// Token authenticates against private repositories. Read from GITHUB_TOKEN
	// or GH_TOKEN by NewGitHubFetcher.
	Token string
	// CacheDir holds extracted archives across applies.
	CacheDir string
	// apiBase overrides the GitHub API root; tests point it at a local server.
	apiBase string

	// cache memoizes fetches within one run, keyed by repository, commit and
	// subpath.
	cache map[string]*FetchedURL
}

// NewGitHubFetcher returns a fetcher that keeps extracted archives under
// cacheDir and authenticates with GITHUB_TOKEN, or GH_TOKEN when that is unset.
func NewGitHubFetcher(cacheDir string) *GitHubFetcher {
	token := os.Getenv("GITHUB_TOKEN")
	if token == "" {
		token = os.Getenv("GH_TOKEN")
	}
	return &GitHubFetcher{
		HTTPClient: &http.Client{Timeout: 60 * time.Second},
		Token:      token,
		CacheDir:   cacheDir,
		cache:      map[string]*FetchedURL{},
	}
}

const githubAPIBase = "https://api.github.com"

// apiRoot is the GitHub API root this fetcher talks to.
func (g *GitHubFetcher) apiRoot() string {
	if g.apiBase != "" {
		return g.apiBase
	}
	return githubAPIBase
}

// repoEndpoint is the API URL for tail under the repository ref names.
func (g *GitHubFetcher) repoEndpoint(ref githubRef, tail string) string {
	return fmt.Sprintf("%s/repos/%s/%s/%s", g.apiRoot(), url.PathEscape(ref.Owner), url.PathEscape(ref.Repo), tail)
}

var (
	fullSHA         = regexp.MustCompile(`^[0-9a-f]{40}$`)
	githubOwnerName = regexp.MustCompile(`^[A-Za-z0-9](?:[A-Za-z0-9_-]{0,37}[A-Za-z0-9])?$`)
	githubRepoName  = regexp.MustCompile(`^[A-Za-z0-9._-]{1,100}$`)
)

type githubRef struct {
	Owner string
	Repo  string
	// Rest is everything after /tree/: a git ref followed by a path within the
	// repository. Where one ends and the other begins is ambiguous; resolve
	// settles it.
	Rest []string
}

// parseGitHubURL understands the forms a person actually pastes: a repo root,
// a branch tree, or a subdirectory within a branch tree.
func parseGitHubURL(rawURL string) (githubRef, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return githubRef{}, fmt.Errorf("not a valid URL: %w", err)
	}
	host := strings.ToLower(u.Host)
	if host != "github.com" && host != "www.github.com" {
		return githubRef{}, fmt.Errorf("only github.com URLs are supported, got %q", u.Host)
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) < 2 {
		return githubRef{}, fmt.Errorf("expected a URL like https://github.com/owner/repo/tree/<ref>/<path>")
	}
	ref := githubRef{Owner: parts[0], Repo: strings.TrimSuffix(parts[1], ".git")}
	if !githubOwnerName.MatchString(ref.Owner) {
		return githubRef{}, fmt.Errorf("invalid GitHub owner %q", ref.Owner)
	}
	if !githubRepoName.MatchString(ref.Repo) || ref.Repo == "." || ref.Repo == ".." {
		return githubRef{}, fmt.Errorf("invalid GitHub repository %q", ref.Repo)
	}
	if len(parts) == 2 {
		return ref, nil
	}
	if parts[2] != "tree" && parts[2] != "blob" {
		return githubRef{}, fmt.Errorf("expected /tree/<ref>/<path> after the repository, got /%s/", parts[2])
	}
	if len(parts) < 4 {
		return githubRef{}, fmt.Errorf("missing a git ref after /%s/", parts[2])
	}
	ref.Rest = parts[3:]
	// A ".." would send the extracted subdirectory outside the cache and
	// let a URL in a config file bundle up any directory on the machine.
	if slices.Contains(ref.Rest, "..") {
		return githubRef{}, fmt.Errorf("path segments may not contain \"..\"")
	}
	return ref, nil
}

// split interprets the first n segments as the git ref and the rest as a path
// within the repository.
func (r githubRef) split(n int) (gitRef, subpath string) {
	return strings.Join(r.Rest[:n], "/"), path.Join(r.Rest[n:]...)
}

// Fetch implements URLFetcher. An unpinned URL is resolved against the GitHub
// API first; a pinned one goes straight to its recorded commit. Every error it
// returns starts with rawURL, so the user can tell which reference failed.
func (g *GitHubFetcher) Fetch(ctx context.Context, rawURL string, pin URLPin) (*FetchedURL, error) {
	fetched, err := g.fetch(ctx, rawURL, pin)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", rawURL, err)
	}
	return fetched, nil
}

// fetch does the work of Fetch; its errors leave out the URL, which Fetch adds.
func (g *GitHubFetcher) fetch(ctx context.Context, rawURL string, pin URLPin) (*FetchedURL, error) {
	ref, err := parseGitHubURL(rawURL)
	if err != nil {
		return nil, err
	}

	if pin.Revision == "" {
		pin, err = g.resolve(ctx, ref)
		if err != nil {
			return nil, err
		}
	}
	// The pin comes from a committed lockfile, so it is exactly as trustworthy
	// as a URL somebody else wrote: a revision lands in a cache path and an API
	// URL, and a subpath picks which directory gets bundled and uploaded.
	sha := pin.Revision
	if !fullSHA.MatchString(sha) {
		return nil, fmt.Errorf("%q is not a full commit SHA", sha)
	}
	if pin.Subpath != "" && !filepath.IsLocal(filepath.FromSlash(pin.Subpath)) {
		return nil, fmt.Errorf("subpath %q escapes the repository", pin.Subpath)
	}

	cacheKey := ref.Owner + "/" + ref.Repo + "@" + sha + ":" + pin.Subpath
	if hit, ok := g.cache[cacheKey]; ok {
		return hit, nil
	}

	cacheDir, err := securefs.Trust(g.CacheDir)
	if err != nil {
		return nil, err
	}
	cache := securefs.RootAt(cacheDir, securefs.OwnerOnly)
	entry := cacheEntry(ref, sha)
	if _, found, _ := cache.Stat(path.Join(entry...)); !found {
		if err := g.downloadTarball(ctx, ref, sha, cache, entry); err != nil {
			return nil, err
		}
	}
	dir := path.Join(append(entry, pin.Subpath)...)
	if st, _, err := cache.Stat(dir); err != nil || st.Kind != securefs.KindDir {
		return nil, fmt.Errorf("no directory %q at commit %s", pin.Subpath, sha[:12])
	}

	out := &FetchedURL{Dir: filepath.Join(g.CacheDir, filepath.FromSlash(dir)), URLPin: pin}
	g.cache[cacheKey] = out
	return out, nil
}

// resolve turns a tree URL into a commit SHA and the in-repo path under it.
//
// Where the git ref ends and the path begins is genuinely ambiguous:
// "tree/feature/new-skill/pdf" is branch "feature" with path
// "new-skill/pdf", or branch "feature/new-skill" with path "pdf". GitHub's
// own UI settles it against the repository's refs, and so does this: ask the
// API shortest candidate first — one call for the overwhelmingly common
// "tree/main/...", a few more only for a branch with slashes in it. The
// answer is recorded in the pin so it is only ever asked once.
func (g *GitHubFetcher) resolve(ctx context.Context, ref githubRef) (URLPin, error) {
	if len(ref.Rest) == 0 {
		sha, err := g.resolveCommit(ctx, ref, "HEAD")
		return URLPin{Revision: sha}, err
	}

	var firstErr error
	for n := 1; n <= len(ref.Rest); n++ {
		candidate, subpath := ref.split(n)
		if fullSHA.MatchString(candidate) {
			return URLPin{Revision: candidate, Subpath: subpath}, nil
		}
		sha, err := g.resolveCommit(ctx, ref, candidate)
		if err == nil {
			return URLPin{Revision: sha, Subpath: subpath}, nil
		}
		if firstErr == nil {
			firstErr = err
		}
	}
	// Report the first failure: for the common case of a plain branch name
	// that is the accurate diagnosis, and the later attempts are noise.
	return URLPin{}, firstErr
}

func (g *GitHubFetcher) request(ctx context.Context, endpoint, accept string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", accept)
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if g.Token != "" {
		req.Header.Set("Authorization", "Bearer "+g.Token)
	}
	resp, err := g.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode/100 != 2 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		resp.Body.Close()
		hint := ""
		if g.Token == "" {
			switch resp.StatusCode {
			case http.StatusNotFound:
				hint = " (set GITHUB_TOKEN if the repository is private)"
			case http.StatusForbidden:
				hint = " (unauthenticated GitHub API requests are rate-limited; set GITHUB_TOKEN)"
			}
		}
		return nil, fmt.Errorf("GET %s: %s%s: %s", endpoint, resp.Status, hint, strings.TrimSpace(string(body)))
	}
	return resp, nil
}

func escapeRefPath(gitRef string) string {
	parts := strings.Split(gitRef, "/")
	for i, part := range parts {
		parts[i] = url.PathEscape(part)
	}
	return strings.Join(parts, "/")
}

func (g *GitHubFetcher) resolveCommit(ctx context.Context, ref githubRef, gitRef string) (string, error) {
	resp, err := g.request(ctx, g.repoEndpoint(ref, "commits/"+escapeRefPath(gitRef)), "application/vnd.github+json")
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var commit struct {
		SHA string `json:"sha"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&commit); err != nil {
		return "", fmt.Errorf("decoding commit for %s/%s@%s: %w", ref.Owner, ref.Repo, gitRef, err)
	}
	if commit.SHA == "" {
		return "", fmt.Errorf("no commit found for %s/%s@%s", ref.Owner, ref.Repo, gitRef)
	}
	return commit.SHA, nil
}

// cacheEntry is the directory the repository at sha is unpacked into, as names
// below the cache: one directory per repository and one per full SHA, because
// two commits can share a shorter prefix, and joining owner and repo with a
// hyphen cannot tell a-b/c from a/b-c. Its own name keeps the hyphenated
// 12-character form: a skill at a repository root with no name of its own is
// displayed under this name, and a skill's display name cannot change once it
// is created.
func cacheEntry(ref githubRef, sha string) []string {
	// Escaping turns the "/" into "%2F", so the repository is one path element
	// that no other owner and repo can spell.
	return []string{url.QueryEscape(ref.Owner + "/" + ref.Repo), sha, ref.Owner + "-" + ref.Repo + "-" + sha[:12]}
}

func (g *GitHubFetcher) downloadTarball(ctx context.Context, ref githubRef, sha string, cache *securefs.Root, entry []string) error {
	resp, err := g.request(ctx, g.repoEndpoint(ref, "tarball/"+sha), "application/vnd.github+json")
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	parent, name := cache, entry[len(entry)-1]
	for _, dir := range entry[:len(entry)-1] {
		if parent, err = parent.EnsureRoot(dir); err != nil {
			return err
		}
	}
	files := tarGzFiles(io.LimitReader(resp.Body, maxArchiveBytes), parent)
	_, err = parent.WriteTree(name, files, securefs.AtMost(maxArchiveEntries), securefs.AtMost(maxArchiveBytes))
	if err != nil {
		// A concurrent apply may have won the race; that's fine.
		if _, found, _ := parent.Stat(name); !found {
			return fmt.Errorf("extracting %s/%s@%s: %w", ref.Owner, ref.Repo, sha[:12], err)
		}
	}
	return nil
}

// tarHeaderBytes is the size of a single 512-byte tar header block debited
// from the decompressed byte budget for every entry read from an archive.
const tarHeaderBytes = 512

// tarGzFiles reads the regular files of a GitHub tarball, which wraps everything
// in a single owner-repo-sha directory. It skips names that root does not take,
// such as the "Icon\r" that macOS leaves in folders.
func tarGzFiles(r io.Reader, root *securefs.Root) iter.Seq2[securefs.TreeEntry, error] {
	return tarGzFilesWithLimits(r, root, maxArchiveEntries, maxArchiveBytes)
}

type budgetReader struct {
	r     io.Reader
	left  int64
	limit int64
}

func (b *budgetReader) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	if b.left <= 0 {
		var one [1]byte
		n, err := b.r.Read(one[:])
		if n == 0 && err == io.EOF {
			return 0, io.EOF
		}
		return 0, fmt.Errorf("archive exceeds the %d MiB limit", b.limit>>20)
	}
	if int64(len(p)) > b.left {
		p = p[:b.left]
	}
	n, err := b.r.Read(p)
	b.left -= int64(n)
	return n, err
}

func tarGzFilesWithLimits(r io.Reader, root *securefs.Root, maxEntries int, maxBytes int64) iter.Seq2[securefs.TreeEntry, error] {
	return func(yield func(securefs.TreeEntry, error) bool) {
		gz, err := gzip.NewReader(r)
		if err != nil {
			yield(nil, err)
			return
		}
		defer gz.Close()
		// Bound raw decompressed bytes read from gzip so extended headers (e.g.
		// PAX/GNU long names) or trailing padding cannot expand unboundedly.
		tr := tar.NewReader(&budgetReader{r: gz, left: maxBytes, limit: maxBytes})
		left := maxBytes
		entries := 0
		for {
			header, err := tr.Next()
			if err == io.EOF {
				return
			}
			if err != nil {
				yield(nil, err)
				return
			}
			// Count every tar header against entry and decompressed-byte limits
			// before skipping non-regular or invalid-path entries.
			entries++
			if entries > maxEntries {
				yield(nil, fmt.Errorf("archive exceeds the %d entry limit", maxEntries))
				return
			}
			entryBytes := int64(tarHeaderBytes)
			if header.Size > 0 {
				entryBytes += header.Size
			}
			if left -= entryBytes; left < 0 {
				yield(nil, fmt.Errorf("archive exceeds the %d MiB limit", maxBytes>>20))
				return
			}
			if header.Typeflag != tar.TypeReg {
				continue
			}
			_, name, _ := strings.Cut(header.Name, "/")
			if _, _, err := root.Stat(name); errors.Is(err, securefs.InvalidPath) {
				continue
			}
			if !yield(securefs.TreeFile{Path: name, Content: tr}, nil) {
				return
			}
		}
	}
}
