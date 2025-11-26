package files

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
)

type FileUploadStoreHandler[T core.Model] func(ctx *context.FormSubmitContext[T], fh []*multipart.FileHeader, config *FileUploadConfig) error
type FileFindFilesHandler[T core.Model] func(ctx *context.FieldContext[T]) ([]IFileUploadFile, error)
type FileDeleteFilesHandler[T core.Model] func(ctx *context.FormSubmitContext[T], paths []string) error

type IFileUploadFile interface {
	GetId() string
	GetName() string
	GetSize() int64
	GetType() string
	GetURL() string
}

type FileUploadFile struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Size int64  `json:"size"`
	Type string `json:"type"`
	URL  string `json:"url"`
}

func (f *FileUploadFile) GetId() string   { return f.ID }
func (f *FileUploadFile) GetName() string { return f.Name }
func (f *FileUploadFile) GetSize() int64  { return f.Size }
func (f *FileUploadFile) GetType() string { return f.Type }
func (f *FileUploadFile) GetURL() string  { return f.URL }

// FileMetadata stores original file information
type FileMetadata struct {
	OriginalName string `json:"original_name"`
	MimeType     string `json:"mime_type"`
	Size         int64  `json:"size"`
}

// Defaults
const (
	MaxFilenameLength int   = 250
	MaxFileSizeBytes  int64 = 1024 * 1024 * 10
	MaxFileCount      int   = 1
	MinFileCount      int   = 0
)

type FileUploadConfig struct {
	MultipleBool         bool
	MaxFilenameLengthInt int
	MaxFileSizeBytesInt  int64
	MaxFileCountInt      int
	MinFileCountInt      int
	AllowedMimeTypesArr  []string // nil = allow all
	BlockedExtensionsArr []string // extensions to explicitly block
	AllowedExtensionsArr []string
}

func NewFileUploadConfig() *FileUploadConfig {
	return &FileUploadConfig{
		MaxFilenameLengthInt: MaxFilenameLength,
		MaxFileSizeBytesInt:  MaxFileSizeBytes,
		MaxFileCountInt:      MaxFileCount,
		MinFileCountInt:      MinFileCount,
		AllowedMimeTypesArr:  nil,
		BlockedExtensionsArr: nil,
	}
}

// generateSecureFilename creates a random filename with random extension
func generateSecureFilename() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	// Generate random extension (3-4 chars)
	extBytes := make([]byte, 2)
	if _, err := rand.Read(extBytes); err != nil {
		return "", err
	}

	return hex.EncodeToString(bytes) + "." + hex.EncodeToString(extBytes)[:4], nil
}

// sanitizeFilename removes potentially dangerous characters from display names
func sanitizeFilename(filename string, config *FileUploadConfig) string {
	// Remove null bytes
	filename = strings.ReplaceAll(filename, "\x00", "")

	// Remove path traversal attempts
	filename = filepath.Base(filename)

	// Limit length
	if len(filename) > config.MaxFilenameLengthInt {
		filename = filename[:config.MaxFilenameLengthInt]
	}

	return filename
}

// isPathTraversal checks if a filename contains path traversal attempts
func isPathTraversal(filename string) bool {
	return strings.Contains(filename, "..") ||
		strings.Contains(filename, "/") ||
		strings.Contains(filename, "\\") ||
		strings.Contains(filename, "\x00")
}

// validateFile performs security validation on uploaded files
func validateFile(fh *multipart.FileHeader, config *FileUploadConfig) error {
	// Check filename for path traversal
	if isPathTraversal(fh.Filename) {
		return fmt.Errorf("invalid filename: path traversal detected")
	}

	// Check file size
	if fh.Size > config.MaxFileSizeBytesInt {
		return fmt.Errorf("file too large: %d bytes (max: %d)", fh.Size, config.MaxFileSizeBytesInt)
	}

	if fh.Size == 0 {
		return fmt.Errorf("file is empty")
	}

	// Check MIME type if allowlist is provided
	if len(config.AllowedMimeTypesArr) > 0 {
		mimeType := fh.Header.Get("Content-Type")
		allowed := false
		for _, allowedType := range config.AllowedMimeTypesArr {
			if mimeType == allowedType || strings.HasPrefix(mimeType, allowedType) {
				allowed = true
				break
			}
		}
		if !allowed {
			return fmt.Errorf("file type not allowed: %s", mimeType)
		}
	}

	// Check blocked extensions
	if len(config.BlockedExtensionsArr) > 0 {
		ext := strings.ToLower(filepath.Ext(fh.Filename))
		for _, blocked := range config.BlockedExtensionsArr {
			if ext == strings.ToLower(blocked) {
				return fmt.Errorf("file extension not allowed: %s", ext)
			}
		}
	}

	return nil
}

// saveMetadata writes original file info to a .meta file
func saveMetadata(dir, filename string, meta FileMetadata) error {
	metaPath := filepath.Join(dir, filename+".meta")
	data, err := json.Marshal(meta)
	if err != nil {
		return err
	}
	return os.WriteFile(metaPath, data, 0644)
}

// loadMetadata reads original file info from .meta file
func loadMetadata(dir, filename string) (*FileMetadata, error) {
	metaPath := filepath.Join(dir, filename+".meta")
	data, err := os.ReadFile(metaPath)
	if err != nil {
		return nil, err
	}

	var meta FileMetadata
	if err := json.Unmarshal(data, &meta); err != nil {
		return nil, err
	}
	return &meta, nil
}

// StoreFilesUsingWithConfig creates a handler with custom security config
func StoreFilesUsing[T core.Model](defaultDir string) FileUploadStoreHandler[T] {
	return func(ctx *context.FormSubmitContext[T], fhs []*multipart.FileHeader, config *FileUploadConfig) error {
		// Validate directory path
		absDir, err := filepath.Abs(defaultDir)
		if err != nil {
			return fmt.Errorf("invalid directory path: %w", err)
		}

		if err := os.MkdirAll(absDir, 0755); err != nil {
			return fmt.Errorf("failed to create directory: %w", err)
		}

		for _, fh := range fhs {
			// Validate file before processing
			if err := validateFile(fh, config); err != nil {
				return err
			}

			src, err := fh.Open()
			if err != nil {
				return fmt.Errorf("failed to open upload: %w", err)
			}
			defer src.Close()

			// Generate secure random filename
			secureFilename, err := generateSecureFilename()
			if err != nil {
				return fmt.Errorf("failed to generate secure filename: %w", err)
			}

			destPath := filepath.Join(absDir, secureFilename)

			if !strings.HasPrefix(destPath, absDir) {
				return fmt.Errorf("invalid destination path")
			}

			dest, err := os.Create(destPath)
			if err != nil {
				return fmt.Errorf("failed to create file: %w", err)
			}
			defer dest.Close()

			// Use limited reader to enforce size limits
			limitedReader := io.LimitReader(src, config.MaxFileSizeBytesInt+1)

			written, err := io.Copy(dest, limitedReader)
			if err != nil {
				os.Remove(destPath) // Clean up on failure
				return fmt.Errorf("failed to write file: %w", err)
			}

			if written > config.MaxFileSizeBytesInt {
				os.Remove(destPath)
				return fmt.Errorf("file exceeds size limit during write")
			}

			// Save metadata with sanitized original filename
			meta := FileMetadata{
				OriginalName: sanitizeFilename(fh.Filename, config),
				MimeType:     fh.Header.Get("Content-Type"),
				Size:         fh.Size,
			}
			if err := saveMetadata(absDir, secureFilename, meta); err != nil {
				os.Remove(destPath) // Clean up on failure
				return fmt.Errorf("failed to save metadata: %w", err)
			}
		}
		return nil
	}
}

func FindFilesUsing[T core.Model](defaultDir string) FileFindFilesHandler[T] {
	return func(ctx *context.FieldContext[T]) ([]IFileUploadFile, error) {
		absDir, err := filepath.Abs(defaultDir)
		if err != nil {
			return nil, fmt.Errorf("invalid directory path: %w", err)
		}

		entries, err := os.ReadDir(absDir)
		if err != nil {
			if os.IsNotExist(err) {
				return []IFileUploadFile{}, nil
			}
			return nil, fmt.Errorf("failed to read directory: %w", err)
		}

		files := make([]IFileUploadFile, 0)
		for _, entry := range entries {
			if entry.IsDir() || filepath.Ext(entry.Name()) == ".meta" {
				continue
			}

			// Validate filename doesn't contain path traversal
			if isPathTraversal(entry.Name()) {
				continue
			}

			info, err := entry.Info()
			if err != nil {
				continue
			}

			// Load original metadata
			meta, err := loadMetadata(absDir, entry.Name())
			displayName := entry.Name()
			mimeType := ""
			if err == nil {
				displayName = meta.OriginalName
				mimeType = meta.MimeType
			}

			files = append(files, &FileUploadFile{
				ID:   entry.Name(),
				Name: displayName,
				Size: info.Size(),
				Type: mimeType,
				URL:  "/files/" + entry.Name(),
			})
		}

		return files, nil
	}
}

func DeleteFilesUsing[T core.Model](defaultDir string) FileDeleteFilesHandler[T] {
	return func(ctx *context.FormSubmitContext[T], paths []string) error {
		absDir, err := filepath.Abs(defaultDir)
		if err != nil {
			return fmt.Errorf("invalid directory path: %w", err)
		}

		for _, filename := range paths {
			// Validate filename to prevent path traversal
			if isPathTraversal(filename) {
				return fmt.Errorf("invalid filename: %s", filename)
			}

			filePath := filepath.Join(absDir, filename)

			// Ensure the file is within the target directory
			if !strings.HasPrefix(filePath, absDir) {
				return fmt.Errorf("invalid file path: %s", filename)
			}

			// Delete both the file and its metadata
			if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
				return fmt.Errorf("failed to delete file %s: %w", filename, err)
			}

			metaPath := filepath.Join(absDir, filename+".meta")
			os.Remove(metaPath) // Ignore errors for metadata cleanup
		}
		return nil
	}
}
