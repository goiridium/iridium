package files

import (
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"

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

func (l *LocalFileUploader[T]) Process(fileHeaders []*FileMetadata) (string, error) {
	if len(fileHeaders) != 1 {
		return "", fmt.Errorf("expected at least one file header, got 0")
	}
	targetFile := fileHeaders[0]

	uid, err := uuid.NewUUID()
	if err != nil {
		return "", fmt.Errorf("failed to generate UUID: %w", err)
	}
	folderPath := filepath.Join(l.TempStoragePath, uid.String())

	if err := os.MkdirAll(folderPath, 0755); err != nil {
		return "", fmt.Errorf("failed to create directory: %w", err)
	}

	filePath := filepath.Join(folderPath, targetFile.FileNameUnSafe)

	dst, err := os.Create(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to create file: %w", err)
	}
	defer func(dst *os.File) {
		err := dst.Close()
		if err != nil {
			logger.Assert("failed to close file: %v", targetFile.FileNameUnSafe)
		}
	}(dst)

	// Open the targeted file
	of, err := targetFile.FileHeader.Open()
	defer func(of multipart.File) {
		err := of.Close()
		if err != nil {
			logger.Assert("failed to close file: %v", targetFile.FileNameUnSafe)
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
		////process, err := l.Process(files)
		//if err != nil {
		//	return err
		//}
		//w.WriteHeader(http.StatusOK)
		//w.Header().Set("Content-Type", "text/plain")
		//_, err = w.Write([]byte(process))
		//if err != nil {
		//	return err
		//}
		//return nil

	case http.MethodGet:
		fileUid := r.URL.Query().Get("id")
		if fileUid == "" {
			http.Error(w, "File ID missing", http.StatusBadRequest)
			return nil
		}

		// 2. Call the load method
		return l.Load(ctx, fileUid)

	case http.MethodDelete:
		fileUid := r.URL.Query().Get("id")
		if fileUid == "" {
			http.Error(w, "File ID missing", http.StatusBadRequest)
			return nil
		}
		return l.Revert(fileUid)
	}
	return nil
}
func (l *LocalFileUploader[T]) MoveProcessed(fileUid string) error {
	sourcePath := filepath.Join(l.TempStoragePath, fileUid)
	targetPath := filepath.Join(l.StoragePath, fileUid)

	if _, err := os.Stat(l.TempStoragePath); os.IsNotExist(err) {
		return fmt.Errorf("temp directory does not exist: %s", l.TempStoragePath)
	}

	if _, err := os.Stat(sourcePath); os.IsNotExist(err) {
		return fmt.Errorf("source file does not exist: %s", sourcePath)
	}

	if _, err := os.Stat(l.StoragePath); os.IsNotExist(err) {
		if err := os.MkdirAll(l.StoragePath, 0755); err != nil {
			return fmt.Errorf("failed to create target directory: %w", err)
		}
	}

	return os.Rename(sourcePath, targetPath)
}

func (l *LocalFileUploader[T]) Remove(fileUid string) error {
	return os.RemoveAll(filepath.Join(l.StoragePath, fileUid))
}

func (l *LocalFileUploader[T]) Revert(fileUid string) error {
	return os.RemoveAll(filepath.Join(l.TempStoragePath, fileUid))
}

func (l *LocalFileUploader[T]) Load(ctx *context.FieldContext[T], fileUid string) error {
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

func (l *LocalFileUploader[T]) ListFiles(path string) (map[string]FileReadData, error) {
	targetDir := filepath.Join(l.StoragePath, path)

	entries, err := os.ReadDir(targetDir)
	if err != nil {
		return nil, fmt.Errorf("could not read directory %s: %w", targetDir, err)
	}

	results := make(map[string]FileReadData)

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		uuidKey := entry.Name()
		uuidPath := filepath.Join(targetDir, uuidKey)

		// Read the content of the UUID folder
		filesInUUIDDir, err := os.ReadDir(uuidPath)
		if err != nil {
			logger.Assert("Failed to read uuid directory: %s", uuidPath)
			continue
		}

		// Ensure there is at least one file as specified by filepond
		if len(filesInUUIDDir) == 0 {
			continue
		}

		// Get the first file
		targetFile := filesInUUIDDir[0]

		// Get file info
		info, err := targetFile.Info()
		if err != nil {
			logger.Assert("Failed to stat file: %s", targetFile.Name())
			continue
		}

		results[uuidKey] = FileReadData{
			Name: targetFile.Name(),
			Size: info.Size(),
		}
	}

	return results, nil
}
