package publicweb

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/Capoeira-do-code/file-transfer-easy/go-app/internal/access"
	"github.com/Capoeira-do-code/file-transfer-easy/go-app/internal/activity"
)

func TestHeadDoesNotCountAsDownload(t *testing.T) {
	handler, store, tracker, _ := newFixture(t)
	for _, target := range []string{"/zip", "/download/" + store.Entries()[0].ID} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(http.MethodHead, "/s/"+testToken+target, nil))
		if w.Code != http.StatusOK || w.Body.Len() != 0 || w.Header().Get("Content-Disposition") == "" {
			t.Fatalf("unexpected HEAD for %s: %d, %d bytes", target, w.Code, w.Body.Len())
		}
	}
	_, transfers, stats, _ := tracker.Snapshot()
	if len(transfers) != 0 || stats.Downloads != 0 {
		t.Fatal("metadata requests recorded as downloads")
	}
}

func TestInterruptedFilesAreNotRecordedAsComplete(t *testing.T) {
	for _, tc := range []struct{ action, want string }{
		{"remove", "cancelled"},
		{"truncate", "error"},
	} {
		t.Run(tc.action, func(t *testing.T) {
			handler, store, tracker, _ := newFixture(t)
			entry := store.Entries()[0]
			if err := os.WriteFile(entry.Path, bytes.Repeat([]byte("x"), copyBuffer*3), 0600); err != nil {
				t.Fatal(err)
			}
			w := &revokeWriter{ResponseRecorder: httptest.NewRecorder(), change: func() {
				if tc.action == "remove" {
					store.Remove([]string{entry.ID})
				} else if err := os.Truncate(entry.Path, copyBuffer); err != nil {
					t.Fatal(err)
				}
			}}
			handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/s/"+testToken+"/download/"+entry.ID, nil))
			_, transfers, stats, _ := tracker.Snapshot()
			if w.Body.Len() != copyBuffer || stats.Downloads != 0 || len(transfers) != 1 || transfers[0].Status != tc.want {
				t.Fatalf("interrupted transfer: %d bytes, %+v, %+v", w.Body.Len(), stats, transfers)
			}
		})
	}
}

func TestMissingSourceAbortsZip(t *testing.T) {
	handler, store, tracker, _ := newFixture(t)
	if err := os.Remove(store.Entries()[1].Path); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(handler)
	defer server.Close()
	response, err := server.Client().Get(server.URL + "/s/" + testToken + "/zip")
	if err == nil {
		defer response.Body.Close()
		if _, readErr := io.ReadAll(response.Body); readErr == nil && response.StatusCode == http.StatusOK {
			t.Fatal("incomplete ZIP arrived as a successful response")
		}
	}
	_, transfers, stats, _ := tracker.Snapshot()
	if stats.Downloads != 0 || len(transfers) != 1 || transfers[0].Status != "error" {
		t.Fatalf("unexpected counters: %+v, %+v", stats, transfers)
	}
}

func TestCancellingEarlierUploadRollsBackEntireBatch(t *testing.T) {
	f := secureServer(t)
	f.open(t)
	if err := f.policy.UpdateSettings(access.SettingsPatch{UploadsEnabled: pointer(true)}); err != nil {
		t.Fatal(err)
	}
	// The first file is staged but still shown as active as the second begins.
	f.tracker = activity.New(func() {
		_, transfers, _, _ := f.tracker.Snapshot()
		if len(transfers) == 2 {
			for _, tr := range transfers {
				if tr.Name == "first.txt" {
					f.tracker.Cancel(tr.ID)
				}
			}
		}
	})
	f.handler = New(testAssets(), f.store, f.tracker, testToken, Options{Access: f.policy})
	var data bytes.Buffer
	form := multipart.NewWriter(&data)
	for _, name := range []string{"first.txt", "second.txt"} {
		part, err := form.CreateFormFile("files", name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(part, "data"); err != nil {
			t.Fatal(err)
		}
	}
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodPost, "/s/"+testToken+"/upload", &data)
	r.Header.Set("Content-Type", form.FormDataContentType())
	r.RemoteAddr = f.ip + ":40000"
	for _, c := range f.cookies {
		r.AddCookie(c)
	}
	w := httptest.NewRecorder()
	f.handler.ServeHTTP(w, r)
	if w.Code != http.StatusForbidden {
		t.Fatalf("cancelled batch: %d %s", w.Code, w.Body)
	}
	files, err := os.ReadDir(f.policy.Settings().UploadDir)
	if err != nil || len(files) != 0 {
		t.Fatalf("files left after cancellation: %v, %v", files, err)
	}
	_, transfers, stats, _ := f.tracker.Snapshot()
	if stats.Uploads != 0 || len(transfers) != 2 || transfers[0].Status != "cancelled" || transfers[1].Status != "cancelled" {
		t.Fatalf("unexpected counters: %+v, %+v", stats, transfers)
	}
}
