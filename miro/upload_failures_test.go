package miro

import (
	"bytes"
	"context"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// Uploads that fail between picking the file and Miro confirming it.

// writerThatFailsAfter accepts n writes and refuses the rest.
type writerThatFailsAfter struct{ n int }

func (w *writerThatFailsAfter) Write(p []byte) (int, error) {
	if w.n == 0 {
		return 0, errConnectionLost
	}
	w.n--
	return len(p), nil
}

func TestWriteMultipartBody_NamesThePartThatFailed(t *testing.T) {
	file := func() io.Reader { return bytes.NewReader([]byte("file")) }
	// Each part takes two writes, its header and its content; closing the form
	// takes the last one.
	steps := []string{
		"failed to create data field",
		"failed to write data",
		"failed to create resource field",
		"failed to write file data",
		"failed to close multipart writer",
	}
	for writes, want := range steps {
		_, err := writeMultipartBody(&writerThatFailsAfter{n: writes}, file(), "a.png", uploadFormOpts{title: "x"})
		wantErr(t, err, want)
	}

	if _, err := writeMultipartBody(&writerThatFailsAfter{n: len(steps)}, file(), "a.png", uploadFormOpts{}); err != nil {
		t.Errorf("got %v when every write works", err)
	}
}

// inWorkingDir creates a file in a fresh working directory, which is where
// uploads are allowed from.
func inWorkingDir(t *testing.T, name string) string {
	t.Helper()
	t.Chdir(t.TempDir())
	if err := os.WriteFile(name, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	return name
}

func TestUploadImage_PositionThatIsNotANumber(t *testing.T) {
	path := inWorkingDir(t, "a.png")

	_, err := clientOver(neverCalled(t)).UploadImage(context.Background(), UploadImageArgs{BoardID: "b1", FilePath: path, X: math.NaN()})

	wantErr(t, err, "failed to marshal data")
}

func TestUploadImage_FileVanishes(t *testing.T) {
	_, err := clientOver(neverCalled(t)).uploadMultipart(context.Background(), multipartUploadCall{
		resolvedPath: filepath.Join(t.TempDir(), "gone.png"),
	})

	wantErr(t, err, "failed to open file")
}

func TestUploadImage_UnreadableConfirmation(t *testing.T) {
	path := inWorkingDir(t, "a.png")
	c := clientOver(func(*http.Request) (*http.Response, error) { return respond(http.StatusOK, "<html>"), nil })

	_, err := c.UploadImage(context.Background(), UploadImageArgs{BoardID: "b1", FilePath: path})

	wantErr(t, err, "failed to parse response")
}

func TestCollectAllowedUploadDirs_LeavesOutWhatCannotBeResolved(t *testing.T) {
	cwd, extra := t.TempDir(), t.TempDir()
	t.Chdir(cwd)
	t.Setenv("MIRO_UPLOAD_ALLOWED_DIRS", " ,"+extra+", "+filepath.Join(extra, "missing"))

	got := collectAllowedUploadDirs()

	want := make([]string, 0, 2)
	for _, dir := range []string{cwd, extra} {
		resolved, err := filepath.EvalSymlinks(dir)
		if err != nil {
			t.Fatal(err)
		}
		want = append(want, resolved)
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestUploadPath_WorkingDirectoryIsGone(t *testing.T) {
	gone := filepath.Join(t.TempDir(), "gone")
	if err := os.Mkdir(gone, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Chdir(gone)
	if err := os.Remove(gone); err != nil {
		t.Skipf("this system keeps the working directory: %v", err)
	}
	t.Setenv("MIRO_UPLOAD_ALLOWED_DIRS", "")

	_, err := resolveSymlinkPath("a.png")
	wantErr(t, err, "failed to resolve path")
	if dirs := collectAllowedUploadDirs(); len(dirs) != 0 {
		t.Errorf("uploads are allowed from %q, want nowhere", dirs)
	}
}
