package updater

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestCompareVersions(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"1.0.0", "1.0.0", 0},
		{"v1.0.1", "1.0.0", 1},
		{"1.0.0", "v1.0.1", -1},
		{"v1.0.10", "v1.0.2", 1},
		{"1.2.0", "1.1.9", 1},
		{"2.0.0", "1.99.99", 1},
		{"v1.0.0-beta.1", "1.0.0", 0},
	}
	for _, tc := range cases {
		if got := CompareVersions(tc.a, tc.b); got != tc.want {
			t.Fatalf("CompareVersions(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestParseChecksumMap(t *testing.T) {
	raw := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa  RuneBuilder.exe\n" +
		"BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB *RuneBuilder-amd64-installer.exe\n"
	m := ParseChecksumMap(raw)
	if m["runebuilder.exe"] != "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa" {
		t.Fatalf("unexpected runebuilder.exe hash: %q", m["runebuilder.exe"])
	}
	if m["runebuilder-amd64-installer.exe"] != "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb" {
		t.Fatalf("unexpected installer hash: %q", m["runebuilder-amd64-installer.exe"])
	}
}

func TestCheckLatestAndDownloadVerifyAndSwap(t *testing.T) {
	fakeExe := make([]byte, minValidBinaryBytes+64)
	fakeExe[0] = 'M'
	fakeExe[1] = 'Z'
	sum := sha256.Sum256(fakeExe)
	sumHex := hex.EncodeToString(sum[:])

	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/EstebanPuntoDev/RuneBuilder/releases/latest":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"tag_name": "v1.2.0",
				"body": "Mejoras y correcciones",
				"html_url": "https://github.com/EstebanPuntoDev/RuneBuilder/releases/tag/v1.2.0",
				"assets": [
					{"name": "RuneBuilder.exe", "browser_download_url": "` + srv.URL + `/dl/RuneBuilder.exe"},
					{"name": "RuneBuilder-amd64-installer.exe", "browser_download_url": "` + srv.URL + `/dl/RuneBuilder-amd64-installer.exe"},
					{"name": "SHA256SUMS.txt", "browser_download_url": "` + srv.URL + `/dl/SHA256SUMS.txt"}
				]
			}`))
		case "/dl/RuneBuilder.exe":
			_, _ = w.Write(fakeExe)
		case "/dl/SHA256SUMS.txt":
			_, _ = w.Write([]byte(sumHex + "  RuneBuilder.exe\n"))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	svc := NewService()
	svc.apiBase = srv.URL

	st, err := svc.CheckLatest(context.Background(), "1.0.0")
	if err != nil {
		t.Fatalf("CheckLatest failed: %v", err)
	}
	if st.State != StateAvailable || st.LatestVersion != "1.2.0" {
		t.Fatalf("expected available v1.2.0, got %+v", st)
	}

	// Same version reports up to date
	stSame, err := svc.CheckLatest(context.Background(), "1.2.0")
	if err != nil {
		t.Fatalf("CheckLatest same failed: %v", err)
	}
	if stSame.State != StateUpToDate {
		t.Fatalf("expected up_to_date, got %+v", stSame)
	}

	// Download + SHA256 verify + atomic swap
	dir := t.TempDir()
	currentExe := filepath.Join(dir, "RuneBuilder.exe")
	if err := os.WriteFile(currentExe, []byte("OLD_EXE"), 0o755); err != nil {
		t.Fatal(err)
	}
	staged := currentExe + ".new"
	if err := svc.downloadAndVerify(context.Background(), st.DownloadURL, staged, sumHex, nil); err != nil {
		t.Fatalf("downloadAndVerify failed: %v", err)
	}

	if err := SwapExecutable(currentExe, staged); err != nil {
		t.Fatalf("SwapExecutable failed: %v", err)
	}
	gotNew, err := os.ReadFile(currentExe)
	if err != nil || !bytes.Equal(gotNew, fakeExe) {
		t.Fatalf("expected replaced executable to match downloaded payload")
	}
	gotOld, err := os.ReadFile(currentExe + ".old")
	if err != nil || string(gotOld) != "OLD_EXE" {
		t.Fatalf("expected backup .old file to preserve previous executable")
	}

	// Corrupted checksum must fail cleanly
	if err := svc.downloadAndVerify(context.Background(), st.DownloadURL, staged, "0000000000000000000000000000000000000000000000000000000000000000", nil); err == nil {
		t.Fatal("expected checksum mismatch error")
	}
}
