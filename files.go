package monerium

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"time"
)

// maxUploadBytes is the most file content [Client.UploadFile] reads into
// memory: 16 MiB.
const maxUploadBytes = 16 << 20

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
	// CreatedAt is when the file was uploaded. It decodes from an RFC 3339
	// timestamp or a date-only value such as "2024-07-15" (midnight UTC); a
	// missing, null, empty or unparseable value gives the zero time.
	CreatedAt time.Time `json:"createdAt"`
	// UpdatedAt is when the file was last updated. It decodes like
	// CreatedAt.
	UpdatedAt time.Time `json:"updatedAt"`
}

// UnmarshalJSON decodes file metadata, accepting each date as an RFC 3339
// timestamp or a date-only value. A date that does not parse gives the zero
// time rather than an error, so a stored file always decodes with its ID.
// Metadata that is not a JSON object returns an error.
func (m *FileMeta) UnmarshalJSON(data []byte) error {
	var raw struct {
		UploadedBy string          `json:"uploadedBy"`
		CreatedAt  json.RawMessage `json:"createdAt"`
		UpdatedAt  json.RawMessage `json:"updatedAt"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	*m = FileMeta{
		UploadedBy: raw.UploadedBy,
		CreatedAt:  parseFileDate(raw.CreatedAt),
		UpdatedAt:  parseFileDate(raw.UpdatedAt),
	}
	return nil
}

// parseFileDate returns the time in raw, a JSON string holding an RFC 3339
// timestamp or a date-only value, which gives midnight UTC. Anything else,
// including an empty raw or null, gives the zero time.
func parseFileDate(raw json.RawMessage) time.Time {
	var text string
	if err := json.Unmarshal(raw, &text); err != nil {
		return time.Time{}
	}
	for _, layout := range []string{time.RFC3339Nano, time.DateOnly} {
		if parsed, err := time.Parse(layout, text); err == nil {
			return parsed
		}
	}
	return time.Time{}
}

// UploadFile calls POST /files to upload the content read from file under
// the file name name, and returns the stored [File]. Monerium accepts PDF and
// JPEG files of at most 5 MB with a name of at most 100 characters; the SDK
// does not check these limits. The whole file, at most 16 MiB, is read into
// memory before the request is sent. UploadFile returns an error without any
// network I/O when name is empty, file is nil, reading file fails or file
// holds more than 16 MiB. The SDK sends the request once and never retries
// it. A non-2xx response returns an [*APIError].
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
// It reads at most one byte more than maxUploadBytes, and returns an error
// when file holds more than maxUploadBytes.
func encodeFileForm(name string, file io.Reader) ([]byte, string, error) {
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, err := form.CreateFormFile("file", name)
	if err != nil {
		return nil, "", fmt.Errorf("monerium: UploadFile: create form part: %w", err)
	}
	copied, err := io.Copy(part, io.LimitReader(file, maxUploadBytes+1))
	if err != nil {
		return nil, "", fmt.Errorf("monerium: UploadFile: read file: %w", err)
	}
	if copied > maxUploadBytes {
		return nil, "", fmt.Errorf("monerium: UploadFile: file exceeds %d MiB", maxUploadBytes>>20)
	}
	if err := form.Close(); err != nil {
		return nil, "", fmt.Errorf("monerium: UploadFile: close form: %w", err)
	}
	return body.Bytes(), form.FormDataContentType(), nil
}
