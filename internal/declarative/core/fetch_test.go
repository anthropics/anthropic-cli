package core

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-cli/v2/internal/securefs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func tarGz(t *testing.T, entries []*tar.Header, bodies []string) *bytes.Reader {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for i, h := range entries {
		require.NoError(t, tw.WriteHeader(h))
		if h.Typeflag == tar.TypeReg {
			_, err := tw.Write([]byte(bodies[i]))
			require.NoError(t, err)
		}
	}
	require.NoError(t, tw.Close())
	require.NoError(t, gz.Close())
	return bytes.NewReader(buf.Bytes())
}

func TestParseGitHubURL(t *testing.T) {
	tests := []struct {
		url     string
		want    githubRef
		wantErr string
	}{
		{
			url:  "https://github.com/vercel-labs/agent-skills/tree/main/skills/composition-patterns",
			want: githubRef{Owner: "vercel-labs", Repo: "agent-skills", Rest: []string{"main", "skills", "composition-patterns"}},
		},
		{
			url:  "https://github.com/o/r",
			want: githubRef{Owner: "o", Repo: "r"},
		},
		{
			url:  "https://github.com/o/r/tree/v1.2.3",
			want: githubRef{Owner: "o", Repo: "r", Rest: []string{"v1.2.3"}},
		},
		{url: "https://gitlab.com/o/r", wantErr: "only github.com URLs"},
		{url: "https://github.com/o", wantErr: "expected a URL like"},
		{url: "https://github.com/o/r/releases/latest", wantErr: "expected /tree/"},
		{
			// Would otherwise resolve outside the download cache.
			url:     "https://github.com/o/r/tree/main/../../../etc",
			wantErr: `may not contain ".."`,
		},
		{url: "https://github.com/../r/tree/main", wantErr: "invalid GitHub owner"},
		{url: "https://github.com/./r/tree/main", wantErr: "invalid GitHub owner"},
		{url: "https://github.com/o/../tree/main", wantErr: "invalid GitHub repository"},
		{url: "https://github.com/o/.", wantErr: "invalid GitHub repository"},
		{url: "https://github.com/o/..git", wantErr: "invalid GitHub repository"},
		{url: "https://github.com/o/.git", wantErr: "invalid GitHub repository"},
	}
	for _, tc := range tests {
		t.Run(tc.url, func(t *testing.T) {
			got, err := parseGitHubURL(tc.url)
			if tc.wantErr != "" {
				require.ErrorContains(t, err, tc.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestGitHubRefSplit(t *testing.T) {
	ref := githubRef{Rest: []string{"team", "new-skill", "pdf"}}

	gitRef, subpath := ref.split(1)
	assert.Equal(t, "team", gitRef)
	assert.Equal(t, "new-skill/pdf", subpath)

	gitRef, subpath = ref.split(2)
	assert.Equal(t, "team/new-skill", gitRef)
	assert.Equal(t, "pdf", subpath)
}

// A branch name may contain slashes, so where the ref ends and the path begins
// can only be settled by asking the API.
func TestResolveTriesLongerRefsWhenTheShortOneIsNotABranch(t *testing.T) {
	var asked []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ref := strings.TrimPrefix(r.URL.Path, "/repos/o/skills/commits/")
		asked = append(asked, ref)
		if ref != "team/new-skill" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = w.Write([]byte(`{"sha":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}`))
	}))
	defer server.Close()

	g := &GitHubFetcher{HTTPClient: server.Client(), apiBase: server.URL}
	pin, err := g.resolve(context.Background(),
		githubRef{Owner: "o", Repo: "skills", Rest: []string{"team", "new-skill", "pdf"}})

	require.NoError(t, err)
	assert.Equal(t, []string{"team", "team/new-skill"}, asked)
	assert.Equal(t, URLPin{Revision: strings.Repeat("a", 40), Subpath: "pdf"}, pin)
}

func TestResolveReportsTheFirstFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	g := &GitHubFetcher{HTTPClient: server.Client(), apiBase: server.URL}
	_, err := g.resolve(context.Background(),
		githubRef{Owner: "o", Repo: "r", Rest: []string{"main", "skills"}})
	require.ErrorContains(t, err, "/commits/main")
}

// A pin read back from the lockfile is somebody else's input: it must not be
// able to aim the bundle at a directory outside the download.
func TestPinnedFetchRefusesAPinThatEscapes(t *testing.T) {
	g := &GitHubFetcher{CacheDir: t.TempDir(), cache: map[string]*FetchedURL{}}
	sha := strings.Repeat("e", 40)
	for _, pin := range []URLPin{
		{Revision: sha, Subpath: "../../etc"},
		{Revision: sha, Subpath: "/etc"},
		{Revision: "../../../../x", Subpath: "s"},
		{Revision: "deadbeef", Subpath: "s"},
	} {
		_, err := g.Fetch(context.Background(), "https://github.com/o/r/tree/main/s", pin)
		assert.Error(t, err, "%+v", pin)
	}
}

// A branch with slashes must keep resolving to the same directory once its
// commit is pinned. The pin records where the branch name ended, so a second
// apply neither asks the API again nor guesses.
func TestPinnedFetchUsesTheRecordedSubpathWithoutAskingTheAPI(t *testing.T) {
	sha := strings.Repeat("d", 40)
	cache := t.TempDir()
	writeTreeAt(t, filepath.Join(cache, "o%2Fr", sha, "o-r-"+sha[:12]), map[string]string{
		"pdf/SKILL.md":           "---\nname: pdf\n---\nbody\n",
		"new-skill/pdf/notes.md": "a decoy the old probing code would have had to rule out\n",
	})

	g := &GitHubFetcher{HTTPClient: nil, apiBase: "http://unreachable.invalid", CacheDir: cache, cache: map[string]*FetchedURL{}}
	got, err := g.Fetch(context.Background(),
		"https://github.com/o/r/tree/team/new-skill/pdf", URLPin{Revision: sha, Subpath: "pdf"})

	require.NoError(t, err)
	assert.Equal(t, filepath.Join(cache, "o%2Fr", sha, "o-r-"+sha[:12], "pdf"), got.Dir)
	assert.Equal(t, URLPin{Revision: sha, Subpath: "pdf"}, got.URLPin)
}

// tarballServer serves, for any commit of any repository, a one-skill archive
// whose SKILL.md holds that commit's SHA, and counts the downloads. The other
// three entries are never unpacked.
func tarballServer(t *testing.T) (*httptest.Server, *int) {
	t.Helper()
	downloads := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, sha, ok := strings.Cut(r.URL.Path, "/tarball/")
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		downloads++
		archive := tarGz(t, []*tar.Header{
			{Name: "o-r-x/", Typeflag: tar.TypeDir, Mode: 0o755},
			{Name: "o-r-x/skill/SKILL.md", Typeflag: tar.TypeReg, Size: int64(len(sha)), Mode: 0o644},
			{Name: "o-r-x/skill/link", Typeflag: tar.TypeSymlink, Linkname: "/etc/passwd", Mode: 0o777},
			{Name: "o-r-x/skill/Icon\r", Typeflag: tar.TypeReg, Mode: 0o644},
			{Name: "o-r-x/right-to-left\u200f.md", Typeflag: tar.TypeReg, Mode: 0o644},
		}, []string{"", sha, "", "", ""})
		_, _ = archive.WriteTo(w)
	}))
	t.Cleanup(server.Close)
	return server, &downloads
}

func fetchSkill(t *testing.T, g *GitHubFetcher, sha string) string {
	t.Helper()
	body, _ := fetchSkillFrom(t, g, "o/r", sha)
	return body
}

// fetchSkillFrom fetches the skill at sha from repo ("owner/name") and returns
// its SKILL.md and the directory it was read from.
func fetchSkillFrom(t *testing.T, g *GitHubFetcher, repo, sha string) (string, string) {
	t.Helper()
	got, err := g.Fetch(context.Background(), "https://github.com/"+repo+"/tree/main/skill", URLPin{Revision: sha, Subpath: "skill"})
	require.NoError(t, err)
	body, err := os.ReadFile(filepath.Join(got.Dir, "SKILL.md"))
	require.NoError(t, err)
	return string(body), got.Dir
}

func TestAFileThatIsNotUnpackedCountsTowardsTheLimit(t *testing.T) {
	dir, err := securefs.Trust(t.TempDir())
	require.NoError(t, err)
	archive := tarGz(t, []*tar.Header{{Name: "o-r-x/Icon\r", Typeflag: tar.TypeReg, Size: maxArchiveBytes + 1}}, []string{strings.Repeat("\x00", maxArchiveBytes+1)})
	for _, err = range tarGzFiles(archive, securefs.RootAt(dir, securefs.OwnerOnly)) {
	}
	assert.ErrorContains(t, err, "64 MiB")
}

func TestSkippedTarHeadersCountAgainstEntryAndByteLimits(t *testing.T) {
	dir, err := securefs.Trust(t.TempDir())
	require.NoError(t, err)
	root := securefs.RootAt(dir, securefs.OwnerOnly)

	t.Run("non-regular entries hit entry cap", func(t *testing.T) {
		headers := make([]*tar.Header, 11)
		bodies := make([]string, 11)
		for i := range headers {
			headers[i] = &tar.Header{Name: "o-r-x/dir/", Typeflag: tar.TypeDir, Mode: 0o755}
		}
		archive := tarGz(t, headers, bodies)
		var gotErr error
		for _, err := range tarGzFilesWithLimits(archive, root, 10, maxArchiveBytes) {
			if err != nil {
				gotErr = err
			}
		}
		require.ErrorContains(t, gotErr, "10 entry limit")
	})

	t.Run("invalid-path regular entries hit entry cap", func(t *testing.T) {
		headers := make([]*tar.Header, 11)
		bodies := make([]string, 11)
		for i := range headers {
			headers[i] = &tar.Header{Name: "o-r-x/Icon\r", Typeflag: tar.TypeReg, Mode: 0o644}
		}
		archive := tarGz(t, headers, bodies)
		var gotErr error
		for _, err := range tarGzFilesWithLimits(archive, root, 10, maxArchiveBytes) {
			if err != nil {
				gotErr = err
			}
		}
		require.ErrorContains(t, gotErr, "10 entry limit")
	})

	t.Run("zero-byte symlink headers debit byte budget", func(t *testing.T) {
		headers := make([]*tar.Header, 5)
		bodies := make([]string, 5)
		for i := range headers {
			headers[i] = &tar.Header{Name: "o-r-x/link", Typeflag: tar.TypeSymlink, Linkname: "/etc/passwd", Mode: 0o777}
		}
		archive := tarGz(t, headers, bodies)
		var gotErr error
		for _, err := range tarGzFilesWithLimits(archive, root, 100, 4*tarHeaderBytes) {
			if err != nil {
				gotErr = err
			}
		}
		require.ErrorContains(t, gotErr, "MiB limit")
	})
}

func TestResolveCommitEscapesGitRefSegments(t *testing.T) {
	var gotRequestURI, gotRawQuery string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotRequestURI = r.RequestURI
		gotRawQuery = r.URL.RawQuery
		_, _ = w.Write([]byte(`{"sha":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"}`))
	}))
	defer server.Close()

	g := &GitHubFetcher{HTTPClient: server.Client(), apiBase: server.URL}
	ref, err := parseGitHubURL("https://github.com/o/r/tree/team/main%3Fper_page=1%23frag/skill")
	require.NoError(t, err)
	sha, err := g.resolveCommit(context.Background(), ref, "team/main?per_page=1#frag")
	require.NoError(t, err)
	assert.Equal(t, strings.Repeat("b", 40), sha)
	assert.Empty(t, gotRawQuery, "escaped '?' in gitRef must not inject query parameters")
	assert.Equal(t, "/repos/o/r/commits/team/main%3Fper_page=1%23frag", gotRequestURI)
}

// Two commits can share a 12-character prefix; each must get its own files.
func TestFetchKeepsCommitsWithTheSamePrefixApart(t *testing.T) {
	server, downloads := tarballServer(t)
	cache := t.TempDir()
	first := "abcdef012345" + strings.Repeat("1", 28)
	second := "abcdef012345" + strings.Repeat("2", 28)

	g := &GitHubFetcher{HTTPClient: server.Client(), apiBase: server.URL, CacheDir: cache, cache: map[string]*FetchedURL{}}
	assert.Equal(t, first, fetchSkill(t, g, first))
	assert.Equal(t, second, fetchSkill(t, g, second))

	// A later apply reuses both without downloading again.
	g = &GitHubFetcher{HTTPClient: server.Client(), apiBase: server.URL, CacheDir: cache, cache: map[string]*FetchedURL{}}
	assert.Equal(t, first, fetchSkill(t, g, first))
	assert.Equal(t, second, fetchSkill(t, g, second))
	assert.Equal(t, 2, *downloads)
}

// The cache directory's mode doesn't stop a process that already holds one of
// its subdirectories open, so each entry has to be private as well.
func TestFetchLetsOnlyTheOwnerReadWhatItWrites(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no mode bits")
	}
	server, _ := tarballServer(t)
	cache := t.TempDir()
	g := &GitHubFetcher{HTTPClient: server.Client(), apiBase: server.URL, CacheDir: cache, cache: map[string]*FetchedURL{}}
	fetchSkill(t, g, strings.Repeat("d", 40))

	entries := 0
	require.NoError(t, filepath.WalkDir(cache, func(path string, d fs.DirEntry, err error) error {
		require.NoError(t, err)
		if path == cache {
			return nil
		}
		info, err := d.Info()
		require.NoError(t, err)
		assert.Zero(t, info.Mode().Perm()&0o077, path)
		entries++
		return nil
	}))
	assert.Equal(t, 5, entries)
}

// a-b/c and a/b-c hyphenate to the same name. Each must still get its own
// entry, so that one repository cannot fill the entry another is read from.
func TestFetchKeepsRepositoriesWithTheSameHyphenatedNameApart(t *testing.T) {
	server, downloads := tarballServer(t)
	sha := strings.Repeat("f", 40)
	g := &GitHubFetcher{HTTPClient: server.Client(), apiBase: server.URL, CacheDir: t.TempDir(), cache: map[string]*FetchedURL{}}

	firstBody, firstDir := fetchSkillFrom(t, g, "a-b/c", sha)
	secondBody, secondDir := fetchSkillFrom(t, g, "a/b-c", sha)

	assert.Equal(t, sha, firstBody)
	assert.Equal(t, sha, secondBody)
	assert.NotEqual(t, firstDir, secondDir)
	assert.Equal(t, 2, *downloads)
}

// A skill at a repository root that sets no name is displayed under the name
// of its cache entry, and a display name cannot change after the skill is
// created, so the entry must keep the name earlier versions gave it.
func TestFetchKeepsTheNameOfARepositoryRootEntry(t *testing.T) {
	server, _ := tarballServer(t)
	sha := strings.Repeat("e", 40)
	g := &GitHubFetcher{HTTPClient: server.Client(), apiBase: server.URL, CacheDir: t.TempDir(), cache: map[string]*FetchedURL{}}

	got, err := g.Fetch(context.Background(), "https://github.com/o/r", URLPin{Revision: sha})

	require.NoError(t, err)
	assert.Equal(t, "o-r-"+sha[:12], filepath.Base(got.Dir))
}
