package syschecks_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestUploadAttachment(t *testing.T) {
	var gotPath, gotField, gotFilename, gotContent, gotCT string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotCT = r.Header.Get("Content-Type")
		file, hdr, err := r.FormFile("file")
		if err == nil {
			gotField = "file"
			gotFilename = hdr.Filename
			b, _ := io.ReadAll(file)
			gotContent = string(b)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":7,"filename":"report.txt"}`))
	}))
	defer srv.Close()

	sc := mustClient(t, srv.URL)
	raw, err := sc.WarRooms.UploadAttachment(context.Background(), 1, 2, "report.txt", strings.NewReader("hello world"))
	if err != nil {
		t.Fatalf("UploadAttachment: %v", err)
	}
	if !strings.Contains(string(raw), `"id":7`) {
		t.Errorf("response = %s, want it to contain id:7", raw)
	}
	if gotPath != "/api/organizations/1/war-rooms/2/attachments" {
		t.Errorf("path = %q", gotPath)
	}
	if !strings.HasPrefix(gotCT, "multipart/form-data") {
		t.Errorf("Content-Type = %q, want multipart/form-data", gotCT)
	}
	if gotField != "file" || gotFilename != "report.txt" || gotContent != "hello world" {
		t.Errorf("form file = field:%q name:%q content:%q", gotField, gotFilename, gotContent)
	}
}
