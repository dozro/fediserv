package fileStorageTools

import (
	"context"
	"crypto/sha3"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

var (
	ErrContentLengthMismatch = errors.New("server Content-Length exceeds max allowed size")
	ErrSizeExceeded          = errors.New("download exceeded declared/maximum size")
)

// To-Do cleanup, is definitly possible to do cleaner, thats just what quick research and copy + paste + a bit improvisation yielded
func DownloadBounded(ctx context.Context, client *http.Client, url, destPath string, maxBytes int64, saveFileLocally bool) (realSize int64, sha3sum []byte, fileBytes []byte, err error) {
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}

	headReq, err := http.NewRequestWithContext(ctx, http.MethodHead, url, nil)
	if err == nil {
		if headResp, err := client.Do(headReq); err == nil {
			headResp.Body.Close()
			if headResp.StatusCode == http.StatusOK && headResp.ContentLength > maxBytes {
				return 0, nil, nil, fmt.Errorf("%w: got %d, max %d", ErrContentLengthMismatch, headResp.ContentLength, maxBytes)
			}
		}
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, nil, nil, err
	}

	resp, err := client.Do(req)
	if err != nil {
		return 0, nil, nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, nil, nil, fmt.Errorf("unexpected HTTP status: %s", resp.Status)
	}

	if resp.ContentLength > maxBytes {
		return 0, nil, nil, fmt.Errorf("%w: got %d, max %d", ErrContentLengthMismatch, resp.ContentLength, maxBytes)
	}

	limit := maxBytes
	if resp.ContentLength >= 0 && resp.ContentLength < limit {
		limit = resp.ContentLength
	}

	tmpFile, err := os.CreateTemp("", "download-*")
	if err != nil {
		return 0, nil, nil, err
	}
	tmpName := tmpFile.Name()
	cleanup := func() {
		tmpFile.Close()
		_ = os.Remove(tmpName)
	}

	// Read at most limit+1 bytes
	limited := io.LimitReader(resp.Body, limit+1)
	written, err := io.Copy(tmpFile, limited)
	if err != nil {
		cleanup()
		return written, nil, nil, err
	}

	if written > limit {
		cleanup()
		return written, nil, nil, fmt.Errorf("%w: read more than %d bytes", ErrSizeExceeded, limit)
	}

	if resp.ContentLength >= 0 && written != resp.ContentLength {
		cleanup()
		return written, nil, nil, fmt.Errorf("short read: expected %d bytes, got %d", resp.ContentLength, written)
	}

	fileBytes, err = os.ReadFile(tmpName)
	if err != nil {
		return written, nil, nil, err
	}

	sha3 := sha3.New384()
	sha3sum = sha3.Sum(fileBytes)

	if err := tmpFile.Close(); err != nil {
		_ = os.Remove(tmpName)
		return written, sha3sum, fileBytes, err
	}

	if saveFileLocally {
		if err := os.Rename(tmpName, destPath); err != nil {
			_ = os.Remove(tmpName)
			return written, sha3sum, fileBytes, err
		}
	} else {
		_ = os.Remove(tmpName)
	}

	return written, sha3sum, fileBytes, nil
}
