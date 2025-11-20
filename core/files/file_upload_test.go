package files

import (
	"bytes"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func createTestMultipartFile(t *testing.T, filename string, content []byte) *multipart.FileHeader {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := part.Write(content); err != nil {
		t.Fatal(err)
	}

	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	reader := multipart.NewReader(body, writer.Boundary())
	form, err := reader.ReadForm(10 << 20) // 10MB max
	if err != nil {
		t.Fatal(err)
	}

	files := form.File["file"]
	if len(files) == 0 {
		t.Fatal("no file in form")
	}

	// Set Content-Type if not set by default
	fh := files[0]
	if fh.Header.Get("Content-Type") == "" {
		fh.Header.Set("Content-Type", "application/octet-stream")
	}

	return fh
}

func TestGenerateSecureFilename(t *testing.T) {
	seen := make(map[string]bool)

	for i := 0; i < 100; i++ {
		filename, err := generateSecureFilename()
		if err != nil {
			t.Fatalf("failed to generate filename: %v", err)
		}

		// Check format (64 hex chars + . + 4 hex chars)
		if len(filename) != 69 {
			t.Errorf("expected length 69, got %d: %s", len(filename), filename)
		}

		// Check for duplicates
		if seen[filename] {
			t.Errorf("duplicate filename generated: %s", filename)
		}
		seen[filename] = true

		// Verify it contains only hex characters and one dot
		parts := strings.Split(filename, ".")
		if len(parts) != 2 {
			t.Errorf("expected exactly one dot in filename: %s", filename)
		}
	}
}

func TestSanitizeFilename(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"normal.txt", "normal.txt"},
		{"../../etc/passwd", "passwd"},
		{"file\x00name.txt", "filename.txt"},
		{"/absolute/path/file.txt", "file.txt"},
		{"path/to/file.txt", "file.txt"},
		{strings.Repeat("a", 300) + ".txt", strings.Repeat("a", 251) + ".txt"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := sanitizeFilename(tt.input)
			if result != tt.expected {
				t.Errorf("sanitizeFilename(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestIsPathTraversal(t *testing.T) {
	tests := []struct {
		filename string
		expected bool
	}{
		{"normal.txt", false},
		{"../../../etc/passwd", true},
		{"file/../other.txt", true},
		{"/absolute/path.txt", true},
		{"path/to/file.txt", true},
		{"file\x00name.txt", true},
		{"file\\name.txt", true},
	}

	for _, tt := range tests {
		t.Run(tt.filename, func(t *testing.T) {
			result := isPathTraversal(tt.filename)
			if result != tt.expected {
				t.Errorf("isPathTraversal(%q) = %v, want %v", tt.filename, result, tt.expected)
			}
		})
	}
}

func TestValidateFile(t *testing.T) {
	tests := []struct {
		name        string
		filename    string
		size        int64
		contentType string
		config      *FileUploadConfig
		expectError bool
		errorMsg    string
	}{
		{
			name:        "valid file",
			filename:    "test.txt",
			size:        1024,
			contentType: "text/plain",
			config:      nil,
			expectError: false,
		},
		{
			name:        "path traversal",
			filename:    "../../../etc/passwd",
			size:        1024,
			contentType: "text/plain",
			config:      nil,
			expectError: true,
			errorMsg:    "path traversal",
		},
		{
			name:        "file too large",
			filename:    "large.txt",
			size:        MaxFileSize + 1,
			contentType: "text/plain",
			config:      nil,
			expectError: true,
			errorMsg:    "file too large",
		},
		{
			name:        "empty file",
			filename:    "empty.txt",
			size:        0,
			contentType: "text/plain",
			config:      nil,
			expectError: true,
			errorMsg:    "file is empty",
		},
		{
			name:        "blocked mime type",
			filename:    "test.pdf",
			size:        1024,
			contentType: "application/pdf",
			config: &FileUploadConfig{
				AllowedMimeTypesArr: []string{"image/jpeg", "image/png"},
			},
			expectError: true,
			errorMsg:    "file type not allowed",
		},
		{
			name:        "allowed mime type",
			filename:    "test.jpg",
			size:        1024,
			contentType: "image/jpeg",
			config: &FileUploadConfig{
				AllowedMimeTypesArr: []string{"image/jpeg", "image/png"},
			},
			expectError: false,
		},
		{
			name:        "blocked extension",
			filename:    "script.php",
			size:        1024,
			contentType: "text/plain",
			config: &FileUploadConfig{
				BlockedExtensionsArr: []string{".php", ".exe", ".sh"},
			},
			expectError: true,
			errorMsg:    "file extension not allowed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fh := &multipart.FileHeader{
				Filename: tt.filename,
				Size:     tt.size,
				Header:   make(map[string][]string),
			}
			fh.Header.Set("Content-Type", tt.contentType)

			err := validateFile(fh, tt.config)

			if tt.expectError {
				if err == nil {
					t.Errorf("expected error containing %q, got nil", tt.errorMsg)
				} else if !strings.Contains(err.Error(), tt.errorMsg) {
					t.Errorf("expected error containing %q, got %q", tt.errorMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("expected no error, got %v", err)
				}
			}
		})
	}
}

func TestMetadataSaveAndLoad(t *testing.T) {
	tmpDir := t.TempDir()

	meta := FileMetadata{
		OriginalName: "test.txt",
		MimeType:     "text/plain",
		Size:         1024,
	}

	filename := "random_file.abc"

	// Save metadata
	if err := saveMetadata(tmpDir, filename, meta); err != nil {
		t.Fatalf("failed to save metadata: %v", err)
	}

	// Load metadata
	loaded, err := loadMetadata(tmpDir, filename)
	if err != nil {
		t.Fatalf("failed to load metadata: %v", err)
	}

	if loaded.OriginalName != meta.OriginalName {
		t.Errorf("OriginalName = %q, want %q", loaded.OriginalName, meta.OriginalName)
	}
	if loaded.MimeType != meta.MimeType {
		t.Errorf("MimeType = %q, want %q", loaded.MimeType, meta.MimeType)
	}
	if loaded.Size != meta.Size {
		t.Errorf("Size = %d, want %d", loaded.Size, meta.Size)
	}
}

func TestStoreFilesUsing(t *testing.T) {
	tmpDir := t.TempDir()

	content := []byte("test file content")
	fh := createTestMultipartFile(t, "test.txt", content)

	handler := StoreFilesUsing[any](tmpDir)

	err := handler(nil, []*multipart.FileHeader{fh})
	if err != nil {
		t.Fatalf("StoreFilesUsing failed: %v", err)
	}

	// Verify file was saved
	entries, err := os.ReadDir(tmpDir)
	if err != nil {
		t.Fatalf("failed to read dir: %v", err)
	}

	fileCount := 0
	metaCount := 0
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".meta") {
			metaCount++
		} else {
			fileCount++
		}
	}

	if fileCount != 1 {
		t.Errorf("expected 1 file, got %d", fileCount)
	}
	if metaCount != 1 {
		t.Errorf("expected 1 metadata file, got %d", metaCount)
	}
}

func TestStoreFilesPathTraversal(t *testing.T) {
	tmpDir := t.TempDir()

	content := []byte("malicious content")
	fh := createTestMultipartFile(t, "../../../etc/passwd", content)

	handler := StoreFilesUsing[any](tmpDir)

	err := handler(nil, []*multipart.FileHeader{fh})
	if err == nil {
		t.Fatal("expected error for path traversal, got nil")
	}
	if !strings.Contains(err.Error(), "invalid filename") && !strings.Contains(err.Error(), "path traversal") {
		t.Errorf("expected path traversal error, got: %v", err)
	}
}

func TestStoreFilesWithConfig(t *testing.T) {
	tmpDir := t.TempDir()

	tests := []struct {
		name        string
		filename    string
		content     []byte
		contentType string
		config      *FileUploadConfig
		expectError bool
	}{
		{
			name:        "allowed image",
			filename:    "test.jpg",
			content:     []byte("fake jpeg data"),
			contentType: "image/jpeg",
			config: &FileUploadConfig{
				AllowedMimeTypesArr: []string{"image/jpeg", "image/png"},
			},
			expectError: false,
		},
		{
			name:        "blocked php file",
			filename:    "script.php",
			content:     []byte("<?php echo 'hacked'; ?>"),
			contentType: "text/plain",
			config: &FileUploadConfig{
				BlockedExtensionsArr: []string{".php", ".exe"},
			},
			expectError: true,
		},
		{
			name:        "file too large",
			filename:    "large.txt",
			content:     bytes.Repeat([]byte("a"), 1024*1024+1),
			contentType: "text/plain",
			config: &FileUploadConfig{
				MaxFileSize: 1024 * 1024, // 1MB
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fh := createTestMultipartFile(t, tt.filename, tt.content)
			fh.Header.Set("Content-Type", tt.contentType)
			handler := StoreFilesUsingWithConfig[any](tmpDir, tt.config)

			err := handler(nil, []*multipart.FileHeader{fh})

			if tt.expectError && err == nil {
				t.Error("expected error, got nil")
			}
			if !tt.expectError && err != nil {
				t.Errorf("expected no error, got: %v", err)
			}
		})
	}
}

func TestFindFilesUsing(t *testing.T) {
	tmpDir := t.TempDir()

	// Create test files
	files := []struct {
		randomName   string
		originalName string
		size         int64
	}{
		{"abc123.xyz", "document.pdf", 1024},
		{"def456.xyz", "image.jpg", 2048},
	}

	for _, f := range files {
		// Create file
		path := filepath.Join(tmpDir, f.randomName)
		if err := os.WriteFile(path, bytes.Repeat([]byte("x"), int(f.size)), 0644); err != nil {
			t.Fatal(err)
		}

		// Create metadata
		meta := FileMetadata{
			OriginalName: f.originalName,
			MimeType:     "application/octet-stream",
			Size:         f.size,
		}
		if err := saveMetadata(tmpDir, f.randomName, meta); err != nil {
			t.Fatal(err)
		}
	}

	handler := FindFilesUsing[any](tmpDir)
	result, err := handler(nil)
	if err != nil {
		t.Fatalf("FindFilesUsing failed: %v", err)
	}

	if len(result) != len(files) {
		t.Errorf("expected %d files, got %d", len(files), len(result))
	}

	// Verify display names are original names
	foundNames := make(map[string]bool)
	for _, f := range result {
		foundNames[f.GetName()] = true
	}

	for _, f := range files {
		if !foundNames[f.originalName] {
			t.Errorf("expected to find file with name %q", f.originalName)
		}
	}
}

func TestDeleteFilesUsing(t *testing.T) {
	tmpDir := t.TempDir()

	// Create test file and metadata
	filename := "test_file.xyz"
	filepath := filepath.Join(tmpDir, filename)
	if err := os.WriteFile(filepath, []byte("content"), 0644); err != nil {
		t.Fatal(err)
	}

	meta := FileMetadata{
		OriginalName: "original.txt",
		MimeType:     "text/plain",
		Size:         7,
	}
	if err := saveMetadata(tmpDir, filename, meta); err != nil {
		t.Fatal(err)
	}

	handler := DeleteFilesUsing[any](tmpDir)
	err := handler(nil, []string{filename})
	if err != nil {
		t.Fatalf("DeleteFilesUsing failed: %v", err)
	}

	// Verify file is deleted
	if _, err := os.Stat(filepath); !os.IsNotExist(err) {
		t.Error("file should be deleted")
	}

	// Verify metadata is deleted
	metaPath := filepath + ".meta"
	if _, err := os.Stat(metaPath); !os.IsNotExist(err) {
		t.Error("metadata should be deleted")
	}
}

func TestDeleteFilesPathTraversal(t *testing.T) {
	tmpDir := t.TempDir()

	handler := DeleteFilesUsing[any](tmpDir)

	tests := []string{
		"../../../etc/passwd",
		"/etc/passwd",
		"../../important.txt",
	}

	for _, filename := range tests {
		t.Run(filename, func(t *testing.T) {
			err := handler(nil, []string{filename})
			if err == nil {
				t.Error("expected error for path traversal, got nil")
			}
			if !strings.Contains(err.Error(), "invalid") {
				t.Errorf("expected invalid filename error, got: %v", err)
			}
		})
	}
}

func TestFileUploadFile(t *testing.T) {
	file := &FileUploadFile{
		ID:   "abc123",
		Name: "test.txt",
		Size: 1024,
		Type: "text/plain",
		URL:  "/files/abc123",
	}

	if file.GetId() != "abc123" {
		t.Errorf("GetId() = %q, want %q", file.GetId(), "abc123")
	}
	if file.GetName() != "test.txt" {
		t.Errorf("GetName() = %q, want %q", file.GetName(), "test.txt")
	}
	if file.GetSize() != 1024 {
		t.Errorf("GetSize() = %d, want %d", file.GetSize(), 1024)
	}
	if file.GetType() != "text/plain" {
		t.Errorf("GetType() = %q, want %q", file.GetType(), "text/plain")
	}
	if file.GetURL() != "/files/abc123" {
		t.Errorf("GetURL() = %q, want %q", file.GetURL(), "/files/abc123")
	}
}

func BenchmarkGenerateSecureFilename(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_, err := generateSecureFilename()
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkSanitizeFilename(b *testing.B) {
	filename := "../../potentially/malicious/file.txt"
	for i := 0; i < b.N; i++ {
		sanitizeFilename(filename)
	}
}
