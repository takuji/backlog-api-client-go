package backlog

import (
	"bytes"
	"context"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"strings"
)

// FileData is a streamed download. The caller must close Body.
type FileData struct {
	Body        io.ReadCloser
	URL         string
	Filename    string
	ContentType string
}

// Upload contains an encoded multipart body and its content type, including
// the boundary. Use NewFileUpload for a single file or multipart.Writer to
// assemble a form with additional fields.
type Upload struct {
	Body        io.Reader
	ContentType string
}

// NewFileUpload streams a single multipart file in the file field. The caller
// owns the supplied reader and is responsible for closing it if needed.
func NewFileUpload(filename string, file io.Reader) (Upload, error) {
	if file == nil {
		return Upload{}, errors.New("backlog: file reader is required")
	}
	if strings.ContainsFunc(filename, func(r rune) bool { return r < 32 || r == 127 }) {
		return Upload{}, errors.New("backlog: filename cannot contain control characters")
	}
	var header, trailer bytes.Buffer
	writer := multipart.NewWriter(&header)
	if _, err := writer.CreateFormFile("file", filename); err != nil {
		return Upload{}, err
	}
	offset := header.Len()
	if err := writer.Close(); err != nil {
		return Upload{}, err
	}
	trailer.Write(header.Bytes()[offset:])
	header.Truncate(offset)
	return Upload{
		Body:        io.MultiReader(&header, file, &trailer),
		ContentType: writer.FormDataContentType(),
	}, nil
}

func uploadJSON[T any](ctx context.Context, c *Client, path requestPath, upload Upload) (T, error) {
	mediaType, params, err := mime.ParseMediaType(upload.ContentType)
	if err != nil || mediaType != "multipart/form-data" || params["boundary"] == "" || upload.Body == nil {
		var result T
		return result, errors.New("backlog: expected a multipart form body and boundary")
	}
	resp, err := c.request(ctx, http.MethodPost, path, nil, &upload)
	return decodeJSON[T](resp, err)
}

func (c *Client) download(ctx context.Context, path requestPath) (FileData, error) {
	resp, err := c.request(ctx, http.MethodGet, path, nil, nil)
	if err != nil {
		return FileData{}, err
	}
	_, params, _ := mime.ParseMediaType(resp.Header.Get("Content-Disposition"))
	return FileData{
		Body: resp.Body, URL: responseURL(resp), Filename: params["filename"],
		ContentType: resp.Header.Get("Content-Type"),
	}, nil
}
