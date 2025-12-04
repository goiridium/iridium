package files

import (
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/logger"
)

type LocalFileUploader[T core.Model] struct {
	TempStoragePath string
	StoragePath     string
	LoadCorsEnabled bool
}

func NewLocalFileUploader[T core.Model](tempStoragePath string, storagePath string, loadCorsEnabled bool) *LocalFileUploader[T] {
	return &LocalFileUploader[T]{
		TempStoragePath: tempStoragePath,
		StoragePath:     storagePath,
		LoadCorsEnabled: loadCorsEnabled,
	}
}

func (l *LocalFileUploader[T]) process(formUploaderName string, files map[string][]*multipart.FileHeader) (string, error) {
	parsedFiles, found := files[formUploaderName]
	if !found {
		return "", fmt.Errorf("file not found")
	}
	if len(files) != 1 {
		return "", fmt.Errorf("expected 1 file, got %d", len(files))
	}
	targetFile := parsedFiles[0]

	uid, err := uuid.NewUUID()
	if err != nil {
		return "", fmt.Errorf("failed to generate UUID: %w", err)
	}
	folderPath := filepath.Join(l.TempStoragePath, uid.String())

	if err := os.MkdirAll(folderPath, 0755); err != nil {
		return "", fmt.Errorf("failed to create directory: %w", err)
	}

	filePath := filepath.Join(folderPath, targetFile.Filename)

	dst, err := os.Create(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to create file: %w", err)
	}
	defer func(dst *os.File) {
		err := dst.Close()
		if err != nil {
			logger.Assert("failed to close file: %v", targetFile.Filename)
		}
	}(dst)

	// Open the targeted file
	of, err := targetFile.Open()
	defer func(of multipart.File) {
		err := of.Close()
		if err != nil {
			logger.Assert("failed to close file: %v", targetFile.Filename)
		}
	}(of)

	if _, err := io.Copy(dst, of); err != nil {
		return "", fmt.Errorf("failed to save file content: %w", err)
	}

	// Return the UUID as the reference ID
	return uid.String(), nil
}
func (l *LocalFileUploader[T]) HandleServerRequest(formUploaderName string, ctx *context.FieldContext[T], files map[string][]*multipart.FileHeader) error {
	r, w := ctx.Request, ctx.Writer
	switch r.Method {
	case http.MethodPost:
		process, err := l.process(formUploaderName, files)
		if err != nil {
			return err
		}
		w.WriteHeader(http.StatusOK)
		w.Header().Set("Content-Type", "text/plain")
		_, err = w.Write([]byte(process))
		if err != nil {
			return err
		}
		return nil

	case http.MethodGet:
		bodyBytes, err := io.ReadAll(r.Body)
		if err != nil {
			return fmt.Errorf("failed to read request body: %w", err)
		}

		fileUid := strings.TrimSpace(string(bodyBytes))

		if fileUid == "" {
			http.Error(w, "File ID missing", http.StatusBadRequest)
			return nil
		}

		// 2. Call the load method
		return l.load(ctx, fileUid)

	case http.MethodDelete:
		bodyBytes, err := io.ReadAll(r.Body)
		if err != nil {
			return fmt.Errorf("failed to read request body: %w", err)
		}

		fileUid := strings.TrimSpace(string(bodyBytes))
		fmt.Println(fileUid)
		if fileUid == "" {
			http.Error(w, "File ID missing", http.StatusBadRequest)
			return nil
		}
		return l.revert(fileUid)
	}
	return nil
}
func (l *LocalFileUploader[T]) moveProcessed(fileUid string) error {
	sourcePath := filepath.Join(l.TempStoragePath, fileUid)
	targetPath := filepath.Join(l.StoragePath, fileUid)
	return os.Rename(sourcePath, targetPath)
}

func (l *LocalFileUploader[T]) remove(fileUid string) error {
	return os.RemoveAll(filepath.Join(l.StoragePath, fileUid))
}

func (l *LocalFileUploader[T]) revert(fileUid string) error {
	return os.RemoveAll(filepath.Join(l.TempStoragePath, fileUid))
}

func (l *LocalFileUploader[T]) load(ctx *context.FieldContext[T], fileUid string) error {
	r, w := ctx.Request, ctx.Writer
	dirPath := filepath.Join(l.StoragePath, fileUid)

	// Can assume a single file is inside dir here
	entries, err := os.ReadDir(dirPath)
	if err != nil || len(entries) == 0 {
		http.Error(w, "File not found", http.StatusNotFound)
		return fmt.Errorf("file not found for uid %s: %w", fileUid, err)
	}

	// Get the file info
	fileInfo := entries[0]
	filename := fileInfo.Name()
	fullPath := filepath.Join(dirPath, filename)

	// Open the file
	file, err := os.Open(fullPath)
	if err != nil {
		http.Error(w, "Could not open file", http.StatusInternalServerError)
		return err
	}
	defer func(file *os.File) {
		err := file.Close()
		if err != nil {
			logger.Assert("failed to close file: %v", filename)
		}
	}(file)

	// Set header expected by filepond.
	// This tells FilePond the name of the file.
	w.Header().Set("Content-Disposition", fmt.Sprintf("inline; filename=\"%s\"", filename))

	// Optional: CORS header if your frontend is on a different domain/port
	if l.LoadCorsEnabled {
		w.Header().Set("Access-Control-Expose-Headers", "Content-Disposition")
	}

	// serve the content of the file back.
	fileStat, _ := file.Stat()
	http.ServeContent(w, r, filename, fileStat.ModTime(), file)

	return nil
}
