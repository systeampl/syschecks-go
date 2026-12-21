package syschecks

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
)

// UploadAttachment uploads a file to a war room. It is hand-written rather than
// generated because the endpoint takes multipart/form-data, which the generated
// facade does not model. The response is returned as raw JSON.
func (r *WarRooms) UploadAttachment(ctx context.Context, orgID, roomID int, filename string, content io.Reader) (json.RawMessage, error) {
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	part, err := mw.CreateFormFile("file", filename)
	if err != nil {
		return nil, err
	}
	if _, err := io.Copy(part, content); err != nil {
		return nil, err
	}
	if err := mw.Close(); err != nil {
		return nil, err
	}

	resp, err := r.c.UploadAttachmentWithBodyWithResponse(ctx, orgID, roomID, mw.FormDataContentType(), &buf)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode() >= 200 && resp.StatusCode() < 300 {
		return json.RawMessage(resp.Body), nil
	}
	return nil, newError(resp.StatusCode(), resp.Body, resp.HTTPResponse)
}
