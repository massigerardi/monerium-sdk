package monerium

import (
	"bytes"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"
)

// uploadName is the file name the UploadFile tests send.
const uploadName = "passport.pdf"

// uploadContent is the file content the UploadFile tests send: a PDF header
// followed by a zero byte and other non-text bytes.
var uploadContent = []byte("%PDF-1.7\n\x00\xff\xfe\x01binary")

// uploadedFileBody is a 200 POST /files response shaped like the OpenAPI
// upload-file example.
const uploadedFileBody = `{
	"id": "3f9c1e2a-4b5d-11ef-8a7b-0242ac120002",
	"name": "passport.pdf",
	"type": "application/pdf",
	"size": 104857,
	"hash": "a1b2c3d4e5f60718293a4b5c6d7e8f90",
	"meta": {
		"uploadedBy": "8e2f4a6c-4b5d-11ef-8a7b-0242ac120002",
		"createdAt": "2024-07-15T15:03:11.990387Z",
		"updatedAt": "2024-07-15T15:03:12.5Z"
	}
}`

// wantUploadedFile is uploadedFileBody decoded.
var wantUploadedFile = &File{
	ID:   "3f9c1e2a-4b5d-11ef-8a7b-0242ac120002",
	Name: "passport.pdf",
	Type: "application/pdf",
	Size: 104857,
	Hash: "a1b2c3d4e5f60718293a4b5c6d7e8f90",
	Meta: FileMeta{
		UploadedBy: "8e2f4a6c-4b5d-11ef-8a7b-0242ac120002",
		CreatedAt:  time.Date(2024, time.July, 15, 15, 3, 11, 990387000, time.UTC),
		UpdatedAt:  time.Date(2024, time.July, 15, 15, 3, 12, 500000000, time.UTC),
	},
}

// errReadFile is the error failingReader returns.
var errReadFile = errors.New("disk failure")

// failingReader is a file reader whose every read fails with errReadFile.
type failingReader struct{}

func (failingReader) Read([]byte) (int, error) {
	return 0, errReadFile
}

// endlessReader is a file reader that never ends: every read fills p.
type endlessReader struct{}

func (endlessReader) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = 'x'
	}
	return len(p), nil
}

func TestUploadFileRequestShape(t *testing.T) {
	client, captured := startCaptureClient(t, http.StatusOK, uploadedFileBody)
	if _, err := client.UploadFile(t.Context(), uploadName, bytes.NewReader(uploadContent)); err != nil {
		t.Fatalf("UploadFile error = %v", err)
	}

	got := <-captured
	if got.method != http.MethodPost || got.url.Path != "/files" {
		t.Errorf("request = %s %s, want POST /files", got.method, got.url.Path)
	}
	assertQuery(t, got.url, nil)
	assertHeader(t, got.header, "Accept", acceptHeaderV2)
	assertHeader(t, got.header, "User-Agent", userAgentPrefix)
	assertOptionalHeader(t, got.header, "Authorization", "Bearer "+captureToken)
	assertFilePart(t, got, uploadName, uploadContent)
}

// assertFilePart checks that got has a multipart/form-data body holding
// exactly one part: form field "file" with file name name and content.
func assertFilePart(t *testing.T, got capturedRequest, name string, content []byte) {
	t.Helper()
	mediaType, params, err := mime.ParseMediaType(got.header.Get("Content-Type"))
	if err != nil {
		t.Fatalf("parse Content-Type error = %v", err)
	}
	if mediaType != "multipart/form-data" || params["boundary"] == "" {
		t.Fatalf("Content-Type = %q, want multipart/form-data with a boundary", got.header.Get("Content-Type"))
	}
	form := multipart.NewReader(strings.NewReader(got.body), params["boundary"])
	part, err := form.NextPart()
	if err != nil {
		t.Fatalf("first part error = %v", err)
	}
	if part.FormName() != "file" || part.FileName() != name {
		t.Errorf("part = field %q file %q, want field %q file %q", part.FormName(), part.FileName(), "file", name)
	}
	data, err := io.ReadAll(part)
	if err != nil {
		t.Fatalf("read part error = %v", err)
	}
	if !bytes.Equal(data, content) {
		t.Errorf("part content = %q, want %q", data, content)
	}
	if _, err := form.NextPart(); !errors.Is(err, io.EOF) {
		t.Errorf("second part error = %v, want io.EOF", err)
	}
}

func TestUploadFileDecodesResponse(t *testing.T) {
	client, _ := startCaptureClient(t, http.StatusOK, uploadedFileBody)
	got, err := client.UploadFile(t.Context(), uploadName, bytes.NewReader(uploadContent))
	if err != nil {
		t.Fatalf("UploadFile error = %v", err)
	}
	if !reflect.DeepEqual(got, wantUploadedFile) {
		t.Errorf("File = %+v, want %+v", got, wantUploadedFile)
	}
}

func TestUploadFileDateOnlyMeta(t *testing.T) {
	body := `{"id":"abc","meta":{"createdAt":"2024-07-15","updatedAt":"2024-07-16"}}`
	client, _ := startCaptureClient(t, http.StatusOK, body)
	got, err := client.UploadFile(t.Context(), uploadName, bytes.NewReader(uploadContent))
	if err != nil {
		t.Fatalf("UploadFile error = %v", err)
	}
	if got.ID != "abc" {
		t.Errorf("ID = %q, want %q", got.ID, "abc")
	}
	if want := time.Date(2024, 7, 15, 0, 0, 0, 0, time.UTC); got.Meta.CreatedAt != want {
		t.Errorf("CreatedAt = %v, want %v", got.Meta.CreatedAt, want)
	}
	if want := time.Date(2024, 7, 16, 0, 0, 0, 0, time.UTC); got.Meta.UpdatedAt != want {
		t.Errorf("UpdatedAt = %v, want %v", got.Meta.UpdatedAt, want)
	}
}

func TestUploadFileUnparseableMetaDate(t *testing.T) {
	body := `{"id":"abc","meta":{"uploadedBy":"u1","createdAt":"not-a-date","updatedAt":null}}`
	client, _ := startCaptureClient(t, http.StatusOK, body)
	got, err := client.UploadFile(t.Context(), uploadName, bytes.NewReader(uploadContent))
	if err != nil {
		t.Fatalf("UploadFile error = %v", err)
	}
	want := &File{ID: "abc", Meta: FileMeta{UploadedBy: "u1"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("File = %+v, want %+v", got, want)
	}
}

func TestUploadFileMetaNotObject(t *testing.T) {
	client, _ := startCaptureClient(t, http.StatusOK, `{"id":"abc","meta":"2024-07-15"}`)
	got, err := client.UploadFile(t.Context(), uploadName, bytes.NewReader(uploadContent))
	assertNilFile(t, got)
	if prefix := "monerium: POST /files: decode response: "; err == nil || !strings.HasPrefix(err.Error(), prefix) {
		t.Errorf("error = %v, want one starting with %q", err, prefix)
	}
}

func TestUploadFileAPIError(t *testing.T) {
	t.Run("APIError", func(t *testing.T) {
		body := `{"code":403,"status":"Forbidden","message":"Not allowed"}`
		client, _ := startCaptureClient(t, http.StatusForbidden, body)

		got, err := client.UploadFile(t.Context(), uploadName, bytes.NewReader(uploadContent))
		assertNilFile(t, got)
		var apiErr *APIError
		if !errors.As(err, &apiErr) {
			t.Fatalf("error = %v, want an *APIError", err)
		}
		if apiErr.StatusCode != http.StatusForbidden {
			t.Errorf("StatusCode = %d, want %d", apiErr.StatusCode, http.StatusForbidden)
		}
		if apiErr.Method != http.MethodPost || apiErr.Path != "/files" {
			t.Errorf("APIError = %s %s, want POST /files", apiErr.Method, apiErr.Path)
		}
	})

	t.Run("sent once", func(t *testing.T) {
		srv, requests := startStatusServer(t, http.StatusServiceUnavailable)
		client := newServerClient(t, srv.URL)

		got, err := client.UploadFile(t.Context(), uploadName, bytes.NewReader(uploadContent))
		assertNilFile(t, got)
		var apiErr *APIError
		if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusServiceUnavailable {
			t.Errorf("error = %v, want an *APIError with status 503", err)
		}
		assertCount(t, "requests", requests, 1)
	})
}

func TestUploadFileRejectsArguments(t *testing.T) {
	tests := []struct {
		name     string
		fileName string
		file     io.Reader
		wantIs   error
	}{
		{"empty name", "", bytes.NewReader(uploadContent), nil},
		{"whitespace name", " \t", bytes.NewReader(uploadContent), nil},
		{"nil reader", uploadName, nil, nil},
		{"failing reader", uploadName, failingReader{}, errReadFile},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv, requests := startStatusServer(t, http.StatusOK)
			client := newServerClient(t, srv.URL)

			got, err := client.UploadFile(t.Context(), tt.fileName, tt.file)
			assertNilFile(t, got)
			if err == nil || !strings.HasPrefix(err.Error(), "monerium: ") {
				t.Errorf("error = %v, want one starting with %q", err, "monerium: ")
			}
			if tt.wantIs != nil && !errors.Is(err, tt.wantIs) {
				t.Errorf("error = %v, want one matching %v", err, tt.wantIs)
			}
			assertCount(t, "requests", requests, 0)
		})
	}
}

func TestUploadFileRejectsOversizedFile(t *testing.T) {
	srv, requests := startStatusServer(t, http.StatusOK)
	client := newServerClient(t, srv.URL)

	got, err := client.UploadFile(t.Context(), uploadName, endlessReader{})
	assertNilFile(t, got)
	if want := "monerium: UploadFile: file exceeds 16 MiB"; err == nil || err.Error() != want {
		t.Errorf("error = %v, want %q", err, want)
	}
	assertCount(t, "requests", requests, 0)
}

func TestUploadFileSizeLimit(t *testing.T) {
	if _, _, err := encodeFileForm(uploadName, io.LimitReader(endlessReader{}, maxUploadBytes)); err != nil {
		t.Errorf("encodeFileForm(%d bytes) error = %v, want nil", maxUploadBytes, err)
	}
	if _, _, err := encodeFileForm(uploadName, io.LimitReader(endlessReader{}, maxUploadBytes+1)); err == nil {
		t.Errorf("encodeFileForm(%d bytes) error = nil, want an error", maxUploadBytes+1)
	}
}

// assertNilFile checks that a failed call returned no file.
func assertNilFile(t *testing.T, got *File) {
	t.Helper()
	if got != nil {
		t.Errorf("File = %+v, want nil", got)
	}
}
