// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package fileStorage

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	simplesTypes "git.gay/gofedi/fediserv/packages/types/simples"
)

type LocalFileStorage struct {
	// BasePath defines the base path of where to look for files, this should come from the config
	BasePath                  string
	ProxyEndpointServerPrefix string
}

func (lfs *LocalFileStorage) IsLocal() bool {
	return true
}

func (lfs *LocalFileStorage) pathOfFile(fileId simplesTypes.FileId) string {
	return filepath.Join(lfs.BasePath, "mediastore", string(fileId))
}

func (lfs *LocalFileStorage) FileExists(fileId simplesTypes.FileId) (exists bool, checkErr error) {
	_, err := os.Stat(lfs.pathOfFile(fileId))
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, fs.ErrNotExist):
		return false, nil
	default:
		return false, err
	}
}

func (lfs *LocalFileStorage) DeleteFile(fileId simplesTypes.FileId) (delErr error) {
	return os.Remove(lfs.pathOfFile(fileId))
}

func (lfs *LocalFileStorage) UploadFile(fileId simplesTypes.FileId, fileBytes []byte) (upErr error) {
	fe, ferr := lfs.FileExists(fileId)
	if !fe || ferr != nil {
		return fmt.Errorf("The file %s allready exists, can't upload here", fileId)
	}
	p := lfs.pathOfFile(fileId)
	upErr = os.WriteFile(p, fileBytes, 0600)
	return upErr
}

func (lfs *LocalFileStorage) GetStaticUrlFor(fileId simplesTypes.FileId, proxied bool) string {
	return fmt.Sprintf("%s/%s", lfs.ProxyEndpointServerPrefix, fileId)
}

func (lfs *LocalFileStorage) GetFile(fileId simplesTypes.FileId) (fileBytes []byte, err error) {
	fileBytes, err = os.ReadFile(lfs.pathOfFile(fileId))
	if err != nil {
		return nil, err
	}
	return fileBytes, nil
}

func NewLocalFileStorage(bp string, proxyEndpointServerPrefix string) *LocalFileStorage {
	if proxyEndpointServerPrefix == "" {
		proxyEndpointServerPrefix = "api/v1/media/proxy"
	}
	return &LocalFileStorage{
		BasePath: bp,
	}
}
