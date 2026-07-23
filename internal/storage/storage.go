package storage

import (
	"io"
	"os"
)

type StorageProvider interface {
	Read(storagePath string) (io.ReadCloser, error)
}

type LocalStorage struct{}

func NewLocalStorage() *LocalStorage { return &LocalStorage{} }

func (l *LocalStorage) Read(storagePath string) (io.ReadCloser, error) {
	return os.Open(storagePath)
}
