package files

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
	"github.com/iridiumgo/iridium/core/logger"
)

const UUID_DELIMITER = "uuid_"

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

func (l *LocalFileUploader[T]) UUIDPrefix() (uid string, prefix string) {
	uid = uuid.New().String()
	prefix = uuid.New().String() + UUID_DELIMITER
	return
}

func (l *LocalFileUploader[T]) Process(fileHeaders []*FileMetadata, tmpDirectory string) (string, error) {
	if len(fileHeaders) != 1 {
		return "", fmt.Errorf("expected at least one file header, got 0")
	}
	targetFile := fileHeaders[0]

	folderPath := filepath.Join(l.TempStoragePath, tmpDirectory)

	if err := os.MkdirAll(folderPath, 0755); err != nil {
		return "", fmt.Errorf("failed to create directory: %w", err)
	}

	uid, prefix := l.UUIDPrefix()

	filePath := filepath.Join(folderPath, prefix+targetFile.FileNameUnSafe)

	dst, err := os.Create(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to create file: %w", err)
	}
	defer dst.Close()

	// Open the targeted file
	of, err := targetFile.FileHeader.Open()
	defer of.Close()

	if _, err := io.Copy(dst, of); err != nil {
		return "", fmt.Errorf("failed to save file content: %w", err)
	}

	// Return the UUID as the reference ID
	return uid, nil
}

func (l *LocalFileUploader[T]) MoveProcessed(fileUid string, dir string) error {
	if err := l.AssertUUID(fileUid); err != nil {
		return err
	}

	tmpDirectory := filepath.Join(l.TempStoragePath, dir)
	targetDirectory := filepath.Join(l.StoragePath, dir)
	sourcePath, fileName, err := l.FindFilePathByUUID(fileUid, tmpDirectory)
	if err != nil {
		return err
	}

	targetPath := filepath.Join(targetDirectory, fileName)

	if _, err := os.Stat(sourcePath); os.IsNotExist(err) {
		return fmt.Errorf("source file does not exist: %s", sourcePath)
	}

	targetDir := filepath.Dir(targetPath)
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return fmt.Errorf("failed to create target directory: %w", err)
	}

	return os.Rename(sourcePath, targetPath)
}

func (l *LocalFileUploader[T]) FindFilePathByUUID(fileUid string, targetDir string) (fullPath string, fileName string, err error) {
	if err = l.AssertUUID(fileUid); err != nil {
		return "", "", err
	}

	uuidDir := filepath.Join(l.StoragePath, targetDir)

	entries, err := os.ReadDir(uuidDir)
	if err != nil {
		return "", "", fmt.Errorf("failed to read uuid directory %s: %w", uuidDir, err)
	}

	if len(entries) == 0 {
		return "", "", fmt.Errorf("no files found for uuid %s", fileUid)
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()

		if strings.HasPrefix(name, fileUid+UUID_DELIMITER) {
			return filepath.Join(uuidDir, name), name, nil
		}
	}

	return "", "", fmt.Errorf("no matching file found for uuid %s", fileUid)

}

func (l *LocalFileUploader[T]) Remove(fileUid string, storageDirectory string) error {
	if err := l.AssertUUID(fileUid); err != nil {
		return err
	}
	filePath, _, err := l.FindFilePathByUUID(fileUid, storageDirectory)
	if err != nil {
		return err
	}

	return os.Remove(filePath)
}

func (l *LocalFileUploader[T]) Revert(fileUid string, tmpDirectory string) error {
	if err := l.AssertUUID(fileUid); err != nil {
		return err
	}
	filePath, _, err := l.FindFilePathByUUID(fileUid, tmpDirectory)
	if err != nil {
		return err
	}

	return os.Remove(filePath)
}

func (l *LocalFileUploader[T]) AssertUUID(uid string) error {
	if _, err := uuid.Parse(uid); err != nil {
		return fmt.Errorf("invalid file uid: %s", uid)
	}
	return nil
}

func (l *LocalFileUploader[T]) StripUUIDPrefix(name string) string {
	return strings.Split(name, UUID_DELIMITER)[1]
}

func (l *LocalFileUploader[T]) Load(ctx *ctxPage.Field[T], fileUid string, targetedPath string) error {
	if err := l.AssertUUID(fileUid); err != nil {
		return err
	}
	r, w := ctx.Request, ctx.Writer

	dirPath := filepath.Join(l.StoragePath, targetedPath)
	filePath, _, err := l.FindFilePathByUUID(fileUid, dirPath)
	if err != nil {
		http.Error(w, "File not found", http.StatusNotFound)
		return fmt.Errorf("file not found for uid %s: %w", fileUid, err)
	}

	file, err := os.Open(filePath)
	if err != nil {
		http.Error(w, "Could not open file", http.StatusInternalServerError)
		return err
	}
	defer file.Close()

	filename := l.StripUUIDPrefix(file.Name()) + filepath.Ext(filePath)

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

func (l *LocalFileUploader[T]) ListStorageFiles(targetedPath string) (map[string]FileReadData, error) {
	return l.listFiles(filepath.Join(l.StoragePath, targetedPath))
}

func (l *LocalFileUploader[T]) ListTempFiles(tmpDirectory string) (map[string]FileReadData, error) {
	return l.listFiles(filepath.Join(l.TempStoragePath, tmpDirectory))
}

func (l *LocalFileUploader[T]) listFiles(targetedPath string) (map[string]FileReadData, error) {
	targetDir := filepath.Join(l.StoragePath, targetedPath)

	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create directory: %w", err)
	}
	entries, err := os.ReadDir(targetDir)

	// Early return if directory doesn't exist. It will be created if a user actually saves a file
	if err != nil {
		return map[string]FileReadData{}, nil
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

		// get the first file
		targetFile := filesInUUIDDir[0]

		// get file info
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

func (l *LocalFileUploader[T]) CountStorageFiles(storagePath string) (int, error) {
	return l.countFiles(filepath.Join(l.StoragePath, storagePath))
}

func (l *LocalFileUploader[T]) CountTmpFiles(tmpDirectory string) (int, error) {
	return l.countFiles(filepath.Join(l.TempStoragePath, tmpDirectory))
}

func (l *LocalFileUploader[T]) countFiles(targetedPath string) (int, error) {
	if err := os.MkdirAll(targetedPath, 0755); err != nil {
		return 0, fmt.Errorf("failed to create directory: %w", err)
	}
	entries, err := os.ReadDir(targetedPath)
	if err != nil {
		return 0, err
	}
	count := 0
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		count++
	}
	return count, nil
}
