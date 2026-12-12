package monerium

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"time"
)

// File is a file uploaded with [Client.UploadFile]. Its ID is the value to
// pass as a verification document's file ID or as an order's supporting
// document ID.
type File struct {
	// ID is the file ID Monerium assigned.
	ID string `json:"id"`
	// Name is the file name.
	Name string `json:"name"`
	// Type is the MIME type Monerium reports for the file, such as
	// "application/pdf".
	Type string `json:"type"`
	// Size is the size of the file in bytes.
	Size int64 `json:"size"`
	// Hash is the hash Monerium computed over the file's content.
	Hash string `json:"hash"`
	// Meta says who uploaded the file and when.
	Meta FileMeta `json:"meta"`
}

// FileMeta says who uploaded a [File] and when.
type FileMeta struct {
	// UploadedBy is the ID of the user who uploaded the file.
	UploadedBy string `json:"uploadedBy"`
	// CreatedAt is when the file was uploaded.
	CreatedAt time.Time `json:"createdAt"`
	// UpdatedAt is when the file was last updated.
	UpdatedAt time.Time `json:"updatedAt"`
}

// UploadFile calls POST /files to upload the content read from file under
// the file name name, and returns the stored [File]. Monerium accepts PDF and
// JPEG files of at most 5 MB with a name of at most 100 characters; the SDK
// does not check these limits. The whole file is read into memory before the
// request is sent. UploadFile returns an error without any network I/O when
// name is empty, file is nil or reading file fails. The SDK sends the
// request once and never retries it. A non-2xx response returns an
// [*APIError].
func (c *Client) UploadFile(ctx context.Context, name string, file io.Reader) (*File, error) {
	if strings.TrimSpace(name) == "" {
		return nil, errors.New("monerium: UploadFile needs a file name")
	}
	if file == nil {
		return nil, errors.New("monerium: UploadFile needs a file reader")
	}
	body, contentType, err := encodeFileForm(name, file)
	if err != nil {
		return nil, err
	}
	var out File
	if err := c.doEncoded(ctx, http.MethodPost, "/files", contentType, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// encodeFileForm returns a multipart/form-data body holding the content of
// file as form field "file" with file name name, and the body's Content-Type.
func encodeFileForm(name string, file io.Reader) ([]byte, string, error) {
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, err := form.CreateFormFile("file", name)
	if err != nil {
		return nil, "", fmt.Errorf("monerium: UploadFile: create form part: %w", err)
	}
	if _, err := io.Copy(part, file); err != nil {
		return nil, "", fmt.Errorf("monerium: UploadFile: read file: %w", err)
	}
	if err := form.Close(); err != nil {
		return nil, "", fmt.Errorf("monerium: UploadFile: close form: %w", err)
	}
	return body.Bytes(), form.FormDataContentType(), nil
}
