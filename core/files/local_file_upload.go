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
)

const UUID_DELIMITER = "_"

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
	prefix = uid + UUID_DELIMITER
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
	if err != nil {
		return "", fmt.Errorf("failed to open source: %w", err)
	}
	defer of.Close()

	if _, err := io.Copy(dst, of); err != nil {
		return "", fmt.Errorf("failed to save file content: %w", err)
	}

	// Return the UUID as the reference ID
	return uid, nil
}

func (l *LocalFileUploader[T]) MoveProcessed(fileUid string, dir string) error {
	tmpDirectory := filepath.Join(l.TempStoragePath, dir)
	targetDirectory := filepath.Join(l.StoragePath, dir)

	sourcePath, fileName, err := l.FindFilePathByUUID(fileUid, tmpDirectory)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(targetDirectory, 0755); err != nil {
		return fmt.Errorf("failed to create target directory: %w", err)
	}

	targetPath := filepath.Join(targetDirectory, fileName)
	return os.Rename(sourcePath, targetPath)
}

func (l *LocalFileUploader[T]) FindFilePathByUUID(fileUid string, searchDir string) (fullPath string, fileName string, err error) {
	if err = l.AssertUUID(fileUid); err != nil {
		return "", "", err
	}

	entries, err := os.ReadDir(searchDir)
	if err != nil {
		return "", "", fmt.Errorf("failed to read directory %s: %w", searchDir, err)
	}

	prefix := fileUid + UUID_DELIMITER
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasPrefix(entry.Name(), prefix) {
			return filepath.Join(searchDir, entry.Name()), entry.Name(), nil
		}
	}

	return "", "", fmt.Errorf("no matching file found for uuid %s in %s", fileUid, searchDir)
}
func (l *LocalFileUploader[T]) Remove(fileUid string, storageDirectory string) error {
	dir := filepath.Join(l.StoragePath, storageDirectory)
	filePath, _, err := l.FindFilePathByUUID(fileUid, dir)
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
	dirPath := filepath.Join(l.StoragePath, targetedPath)
	filePath, fileName, err := l.FindFilePathByUUID(fileUid, dirPath)
	if err != nil {
		http.Error(ctx.Writer, "File not found", http.StatusNotFound)
		return err
	}

	file, err := os.Open(filePath)
	if err != nil {
		http.Error(ctx.Writer, "Could not open file", http.StatusInternalServerError)
		return err
	}
	defer file.Close()

	// Fixed: Strip prefix from the base fileName, not the full path
	cleanName := strings.TrimPrefix(fileName, fileUid+UUID_DELIMITER)

	ctx.Writer.Header().Set("Content-Disposition", fmt.Sprintf("inline; filename=\"%s\"", cleanName))
	if l.LoadCorsEnabled {
		ctx.Writer.Header().Set("Access-Control-Expose-Headers", "Content-Disposition")
	}

	fileStat, _ := file.Stat()
	http.ServeContent(ctx.Writer, ctx.Request, cleanName, fileStat.ModTime(), file)
	return nil
}
func (l *LocalFileUploader[T]) ListStorageFiles(targetedPath string) (map[string]FileReadData, error) {
	return l.listFiles(filepath.Join(l.StoragePath, targetedPath))
}

func (l *LocalFileUploader[T]) ListTempFiles(tmpDirectory string) (map[string]FileReadData, error) {
	return l.listFiles(filepath.Join(l.TempStoragePath, tmpDirectory))
}

func (l *LocalFileUploader[T]) listFiles(targetDir string) (map[string]FileReadData, error) {
	entries, err := os.ReadDir(targetDir)
	if err != nil {
		return map[string]FileReadData{}, nil
	}

	results := make(map[string]FileReadData)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()
		if strings.Contains(name, UUID_DELIMITER) {
			parts := strings.SplitN(name, UUID_DELIMITER, 2)
			uid := parts[0]
			info, _ := entry.Info()
			results[uid] = FileReadData{
				Name: parts[1],
				Size: info.Size(),
			}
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
