package transfer

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
)

// The producer owns the multipart writer. Closing the reader unblocks it
// even when the destination rejects the request before reading the body.
func uploadArchive(ctx context.Context, url, token string, stream func(context.Context, io.Writer) error, sent func()) ([]byte, error) {
	reader, writer := io.Pipe()
	defer reader.Close()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, reader)
	if err != nil {
		return nil, err
	}
	mp := multipart.NewWriter(writer)
	req.Header.Set("Authorization", token)
	req.Header.Set("Content-Type", mp.FormDataContentType())
	done := make(chan error, 1)
	go func() {
		err := writeArchive(ctx, mp, stream)
		_ = writer.CloseWithError(err)
		if err == nil {
			sent()
		}
		done <- err
	}()
	client := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code from destination: %d", res.StatusCode)
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case err := <-done:
		if err != nil {
			return nil, err
		}
	}
	const limit = 1 << 20
	data, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err != nil {
		return nil, fmt.Errorf("failed to read transfer response: %w", err)
	}
	if len(data) > limit {
		return nil, fmt.Errorf("transfer response exceeds %d bytes", limit)
	}
	return data, nil
}

func writeArchive(ctx context.Context, mp *multipart.Writer, stream func(context.Context, io.Writer) error) error {
	dest, err := mp.CreateFormFile("archive", "archive.tar.gz")
	if err != nil {
		return fmt.Errorf("create archive part: %w", err)
	}
	h := sha256.New()
	if err := stream(ctx, io.MultiWriter(dest, h)); err != nil {
		return fmt.Errorf("stream archive: %w", err)
	}
	if err := mp.WriteField("checksum", hex.EncodeToString(h.Sum(nil))); err != nil {
		return fmt.Errorf("write checksum: %w", err)
	}
	return mp.Close()
}
