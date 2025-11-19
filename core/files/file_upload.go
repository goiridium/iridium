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

	"github.com/iridiumgo/iridium/core/context"
)

const (
	MaxFileSize       int64 = 10 * 1024 * 1024 // 10MB default
	MaxFilenameLength       = 255
)

type FileUploadStoreHandler[T any] func(ctx *context.FormSubmitContext[T], fh []*multipart.FileHeader) error
type FileFindFilesHandler[T any] func(ctx *context.FieldContext[T]) ([]IFileUploadFile, error)
type FileDeleteFilesHandler[T any] func(ctx *context.FormSubmitContext[T], paths []string) error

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

type FileUploadConfig struct {
	MaxFileSize       int64
	AllowedMimeTypes  []string // nil = allow all
	BlockedExtensions []string // extensions to explicitly block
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
func sanitizeFilename(filename string) string {
	// Remove null bytes
	filename = strings.ReplaceAll(filename, "\x00", "")

	// Remove path traversal attempts
	filename = filepath.Base(filename)

	// Limit length
	if len(filename) > MaxFilenameLength {
		filename = filename[:MaxFilenameLength]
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
	maxSize := MaxFileSize
	if config != nil && config.MaxFileSize > 0 {
		maxSize = config.MaxFileSize
	}
	if fh.Size > maxSize {
		return fmt.Errorf("file too large: %d bytes (max: %d)", fh.Size, maxSize)
	}

	if fh.Size == 0 {
		return fmt.Errorf("file is empty")
	}

	// Check MIME type if allowlist is provided
	if config != nil && len(config.AllowedMimeTypes) > 0 {
		mimeType := fh.Header.Get("Content-Type")
		allowed := false
		for _, allowedType := range config.AllowedMimeTypes {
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
	if config != nil && len(config.BlockedExtensions) > 0 {
		ext := strings.ToLower(filepath.Ext(fh.Filename))
		for _, blocked := range config.BlockedExtensions {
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

// StoreFilesUsing creates a handler that stores files securely with default config
func StoreFilesUsing[T any](defaultDir string) FileUploadStoreHandler[T] {
	return StoreFilesUsingWithConfig[T](defaultDir, nil)
}

// StoreFilesUsingWithConfig creates a handler with custom security config
func StoreFilesUsingWithConfig[T any](defaultDir string, config *FileUploadConfig) FileUploadStoreHandler[T] {
	return func(ctx *context.FormSubmitContext[T], fhs []*multipart.FileHeader) error {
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

			// Ensure the destination is within the target directory (防止符号链接攻击)
			if !strings.HasPrefix(destPath, absDir) {
				return fmt.Errorf("invalid destination path")
			}

			dest, err := os.Create(destPath)
			if err != nil {
				return fmt.Errorf("failed to create file: %w", err)
			}
			defer dest.Close()

			// Use limited reader to enforce size limits
			maxSize := MaxFileSize
			if config != nil && config.MaxFileSize > 0 {
				maxSize = config.MaxFileSize
			}
			limitedReader := io.LimitReader(src, maxSize+1)

			written, err := io.Copy(dest, limitedReader)
			if err != nil {
				os.Remove(destPath) // Clean up on failure
				return fmt.Errorf("failed to write file: %w", err)
			}

			if written > maxSize {
				os.Remove(destPath)
				return fmt.Errorf("file exceeds size limit during write")
			}

			// Save metadata with sanitized original filename
			meta := FileMetadata{
				OriginalName: sanitizeFilename(fh.Filename),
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

func FindFilesUsing[T any](defaultDir string) FileFindFilesHandler[T] {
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

func DeleteFilesUsing[T any](defaultDir string) FileDeleteFilesHandler[T] {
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

			// Delete both the file and its metadata
			filePath := filepath.Join(absDir, filename)

			// Ensure the file is within the target directory
			if !strings.HasPrefix(filePath, absDir) {
				return fmt.Errorf("invalid file path: %s", filename)
			}

			if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
				return fmt.Errorf("failed to delete file %s: %w", filename, err)
			}

			metaPath := filepath.Join(absDir, filename+".meta")
			os.Remove(metaPath) // Ignore errors for metadata cleanup
		}
		return nil
	}
}
