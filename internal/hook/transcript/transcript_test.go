package transcript

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func transcript(t *testing.T, dir string, lines ...string) string {
	t.Helper()

	path := filepath.Join(dir, "project", "session.jsonl")
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	require.NoError(t, os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o600))

	return path
}

func spoken(uuid, words string) string {
	return `{"type":"assistant","uuid":"` + uuid + `","isSidechain":false,"message":{"content":[{"type":"text","text":"` + words + `"}]}}`
}

func TestMatches_FindsThePhraseIgnoringCase(t *testing.T) {
	// given
	dir := t.TempDir()
	path := transcript(t, dir, spoken("u1", "You're ABSOLUTELY RIGHT!"), spoken("u2", "Done."))

	// when
	said, err := Matches(dir, path)

	// then
	require.NoError(t, err)
	assert.Equal(t, []Said{{UUID: "u1", Text: "You're ABSOLUTELY RIGHT!"}}, said)
}

func TestMatches_IgnoresUserSidechainAndNonTextEntries(t *testing.T) {
	// given
	dir := t.TempDir()
	path := transcript(t, dir,
		`{"type":"user","uuid":"u1","message":{"content":"you're absolutely right"}}`,
		`{"type":"assistant","uuid":"u2","isSidechain":true,"message":{"content":[{"type":"text","text":"You're absolutely right"}]}}`,
		`{"type":"assistant","uuid":"u3","isSidechain":false,"message":{"content":[{"type":"thinking","thinking":"absolutely right"}]}}`,
	)

	// when
	said, err := Matches(dir, path)

	// then
	require.NoError(t, err)
	assert.Empty(t, said)
}

func TestMatches_RefusesAPathOutsideTheProjects(t *testing.T) {
	// given
	dir := t.TempDir()
	projects := filepath.Join(dir, "projects")
	require.NoError(t, os.MkdirAll(projects, 0o700))
	outside := filepath.Join(dir, "outside.jsonl")
	require.NoError(t, os.WriteFile(outside, []byte(spoken("u1", "absolutely right")+"\n"), 0o600))

	// when
	_, err := Matches(projects, filepath.Join(projects, "..", "outside.jsonl"))

	// then
	assert.Error(t, err)
}

func TestMatches_ReadsPastBrokenTextAndRepeatedKeys(t *testing.T) {
	// given
	dir := t.TempDir()
	path := transcript(t, dir,
		`{"type":"user","uuid":"u1","message":{"content":"cut emoji \ud83d"}}`,
		`{"type":"user","type":"user","uuid":"u2","message":{"content":"twice"}}`,
		spoken("u3", "You're absolutely right."),
	)

	// when
	said, err := Matches(dir, path)

	// then
	require.NoError(t, err)
	assert.Equal(t, []Said{{UUID: "u3", Text: "You're absolutely right."}}, said)
}

func TestMatches_KeepsGoingPastAnUnreadableLine(t *testing.T) {
	// given
	dir := t.TempDir()
	path := transcript(t, dir, `{not json`, spoken("u2", "You're absolutely right."))

	// when
	said, err := Matches(dir, path)

	// then
	assert.Error(t, err)
	assert.Equal(t, []Said{{UUID: "u2", Text: "You're absolutely right."}}, said)
}

func TestMatches_IgnoresAHalfWrittenLastLine(t *testing.T) {
	// given
	dir := t.TempDir()
	path := filepath.Join(dir, "project", "session.jsonl")
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	require.NoError(t, os.WriteFile(path, []byte(spoken("u1", "You're absolutely right.")+"\n"+`{"type":"assis`), 0o600))

	// when
	said, err := Matches(dir, path)

	// then
	require.NoError(t, err)
	assert.Equal(t, []Said{{UUID: "u1", Text: "You're absolutely right."}}, said)
}

func TestMatches_ReadsAnEntryOfAnySize(t *testing.T) {
	// given
	dir := t.TempDir()
	huge := `{"type":"user","uuid":"u1","message":{"content":"` + strings.Repeat("a", 5<<20) + `"}}`
	path := transcript(t, dir, huge, spoken("u2", "You're absolutely right."))

	// when
	said, err := Matches(dir, path)

	// then
	require.NoError(t, err)
	assert.Equal(t, []Said{{UUID: "u2", Text: "You're absolutely right."}}, said)
}
