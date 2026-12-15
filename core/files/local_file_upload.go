package files

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/google/uuid"
)

const UUID_DELIMITER = "_"

type LocalFileUploader struct {
	TempStoragePathStr  string
	StoragePathStr      string
	LoadCORSEnabledBool bool

	// janitorMu guards janitorStop, which stops the uploader's janitor.
	janitorMu   sync.Mutex
	janitorStop chan struct{}
}

func ownerTempDirectory(tmpDirectory, owner string) (string, error) {
	owner = strings.TrimSpace(owner)
	if owner == "" || owner == "." || owner == ".." || strings.ContainsAny(owner, `/\\`) {
		return "", errors.New("invalid file draft owner")
	}
	return filepath.Join(tmpDirectory, ".drafts", owner), nil
}

// maxFileNameBytes is the usual file system limit for one file name.
const maxFileNameBytes = 255

// storedFileName shortens name to at most maxBytes bytes, keeping its
// extension and whole characters, so any name the field allows can be
// written after its UUID prefix.
func storedFileName(name string, maxBytes int) string {
	if len(name) <= maxBytes {
		return name
	}
	ext := filepath.Ext(name)
	if len(ext) > maxBytes/2 {
		ext = ""
	}
	base := name[:len(name)-len(ext)]
	cut := maxBytes - len(ext)
	if cut > len(base) {
		cut = len(base)
	}
	for cut > 0 && !utf8.RuneStart(base[cut]) {
		cut--
	}
	return base[:cut] + ext
}

func NewLocalFileUploader(tempStoragePath string, storagePath string, loadCORSEnabled bool) *LocalFileUploader {
	return &LocalFileUploader{
		TempStoragePathStr:  tempStoragePath,
		StoragePathStr:      storagePath,
		LoadCORSEnabledBool: loadCORSEnabled,
	}
}

func (l *LocalFileUploader) uuidPrefix() (uid string, prefix string) {
	uid = uuid.New().String()
	prefix = uid + UUID_DELIMITER
	return
}

// Process stores one upload in owner's namespace under tmpDirectory.
func (l *LocalFileUploader) Process(_ context.Context, fileHeaders []*FileMetadata, tmpDirectory, owner string) (string, error) {
	scoped, err := ownerTempDirectory(tmpDirectory, owner)
	if err != nil {
		return "", err
	}
	return l.process(fileHeaders, scoped)
}

func (l *LocalFileUploader) process(fileHeaders []*FileMetadata, tmpDirectory string) (string, error) {
	if len(fileHeaders) != 1 {
		return "", fmt.Errorf("expected exactly one file header, got %d", len(fileHeaders))
	}
	targetFile := fileHeaders[0]

	folderPath := filepath.Join(l.TempStoragePathStr, tmpDirectory)

	if err := os.MkdirAll(folderPath, 0755); err != nil {
		return "", fmt.Errorf("failed to create directory: %w", err)
	}

	uid, prefix := l.uuidPrefix()

	filePath := filepath.Join(folderPath, prefix+storedFileName(cleanFileName(targetFile.FilenameUnsafe), maxFileNameBytes-len(prefix)))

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

// MoveProcessed moves owner's upload fileUID into storage under dir.
func (l *LocalFileUploader) MoveProcessed(_ context.Context, fileUID, dir, owner string) error {
	scoped, err := ownerTempDirectory(dir, owner)
	if err != nil {
		return err
	}
	return l.moveProcessed(fileUID, dir, scoped)
}

func (l *LocalFileUploader) moveProcessed(fileUID, dir, tempDir string) error {
	tmpDirectory := filepath.Join(l.TempStoragePathStr, tempDir)
	targetDirectory := filepath.Join(l.StoragePathStr, dir)

	// A file already in storage was stored by an earlier or parallel
	// submission; this one did not move it.
	_, _, err := l.FindFileByUUID(fileUID, targetDirectory)
	if err == nil {
		return ErrAlreadyStored
	}

	sourcePath, fileName, err := l.FindFileByUUID(fileUID, tmpDirectory)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(targetDirectory, 0755); err != nil {
		return fmt.Errorf("failed to create target directory: %w", err)
	}

	targetPath := filepath.Join(targetDirectory, fileName)
	return os.Rename(sourcePath, targetPath)
}

func (l *LocalFileUploader) FindFileByUUID(fileUID string, searchDir ...string) (string, string, error) {
	var err error
	if err = l.AssertUUID(fileUID); err != nil {
		return "", "", err
	}

	find := func(fileUID string, searchDir string) (path string, name string, err error) {
		entries, err := os.ReadDir(searchDir)
		if err != nil {
			return "", "", fmt.Errorf("failed to read directory %s: %w", searchDir, err)
		}

		prefix := fileUID + UUID_DELIMITER
		for _, entry := range entries {
			if !entry.IsDir() && strings.HasPrefix(entry.Name(), prefix) {
				return filepath.Join(searchDir, entry.Name()), entry.Name(), nil
			}
		}
		return "", "", fmt.Errorf("no matching file found for uuid %s in %s", fileUID, searchDir)
	}

	var path, name string
	if len(searchDir) != 0 {
		for _, dir := range searchDir {
			path, name, err = find(fileUID, dir)
			if err == nil {
				return path, name, nil
			}
		}
		return path, name, err
	}

	path, name, err = find(fileUID, l.TempStoragePathStr)
	if err == nil {
		return path, name, nil
	}
	// try the storage directory as well
	return find(fileUID, l.StoragePathStr)
}

// Delete removes the stored file fileUID from storageDirectory.
func (l *LocalFileUploader) Delete(_ context.Context, fileUID string, storageDirectory string) error {
	dir := filepath.Join(l.StoragePathStr, storageDirectory)
	filePath, _, err := l.FindFileByUUID(fileUID, dir)
	if err != nil {
		return err
	}
	return os.Remove(filePath)
}

// Revert deletes owner's upload fileUID from under tmpDirectory.
func (l *LocalFileUploader) Revert(_ context.Context, fileUID, tmpDirectory, owner string) error {
	scoped, err := ownerTempDirectory(tmpDirectory, owner)
	if err != nil {
		return err
	}
	return l.revert(fileUID, scoped)
}

func (l *LocalFileUploader) revert(fileUID, tmpDirectory string) error {
	if err := l.AssertUUID(fileUID); err != nil {
		return err
	}
	dir := filepath.Join(l.TempStoragePathStr, tmpDirectory)
	filePath, _, err := l.FindFileByUUID(fileUID, dir)
	if err != nil {
		return err
	}

	return os.Remove(filePath)
}

func (l *LocalFileUploader) AssertUUID(uid string) error {
	if _, err := uuid.Parse(uid); err != nil {
		return fmt.Errorf("invalid file uid: %s", uid)
	}
	return nil
}

func (l *LocalFileUploader) StripUUIDPrefix(name string) string {
	parts := strings.SplitN(name, UUID_DELIMITER, 2)
	if len(parts) < 2 {
		return name
	}
	return parts[1]
}

func (l *LocalFileUploader) Load(w http.ResponseWriter, r *http.Request, fileUID string, targetedPath string) error {
	dirPath := filepath.Join(l.StoragePathStr, targetedPath)
	filePath, fileName, err := l.FindFileByUUID(fileUID, dirPath)
	if err != nil {
		return err
	}

	file, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	cleanName := strings.TrimPrefix(fileName, fileUID+UUID_DELIMITER)

	// An uploaded HTML or SVG file shown inline would run in this site's
	// origin, so only types a browser shows without running anything are
	// inline; everything else downloads. nosniff stops the browser second
	// guessing the type from the content.
	dispositionType := "attachment"
	if servedInline(cleanName) {
		dispositionType = "inline"
	}
	// mime.FormatMediaType handles quoting/escaping per RFC 2231 so filenames
	// containing quotes or CRLF can't break out of the header.
	disposition := mime.FormatMediaType(dispositionType, map[string]string{"filename": cleanName})
	if disposition == "" {
		disposition = dispositionType
	}
	w.Header().Set("Content-Disposition", disposition)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	// A stored file is served after the request's own access checks, and
	// ServeContent's Last-Modified alone lets a shared cache keep it for
	// anyone who asks for the same URL. An app that set its own directive
	// keeps it.
	if w.Header().Get("Cache-Control") == "" {
		w.Header().Set("Cache-Control", "private, no-store")
	}
	if l.LoadCORSEnabledBool {
		w.Header().Set("Access-Control-Expose-Headers", "Content-Disposition")
	}

	fileStat, err := file.Stat()
	if err != nil {
		return err
	}
	http.ServeContent(w, r, cleanName, fileStat.ModTime(), file)
	return nil
}

// StatStorageFile looks up the stored file fileUID in storageDirectory,
// reading only that file. A file that isn't there is (nil, nil).
func (l *LocalFileUploader) StatStorageFile(_ context.Context, fileUID, storageDirectory string) (*FileReadData, error) {
	if l.AssertUUID(fileUID) != nil {
		return nil, nil
	}
	dir := filepath.Join(l.StoragePathStr, storageDirectory)
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to read directory %s: %w", dir, err)
	}
	prefix := fileUID + UUID_DELIMITER
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasPrefix(entry.Name(), prefix) {
			return readFileData(filepath.Join(dir, entry.Name()), strings.TrimPrefix(entry.Name(), prefix))
		}
	}
	return nil, nil
}

// ListStorageFiles lists the stored files in targetedPath, keyed by ID.
func (l *LocalFileUploader) ListStorageFiles(_ context.Context, targetedPath string) (map[string]*FileReadData, error) {
	return l.listFiles(filepath.Join(l.StoragePathStr, targetedPath))
}

// ListTempFiles lists owner's uploads under tmpDirectory, keyed by ID.
func (l *LocalFileUploader) ListTempFiles(_ context.Context, tmpDirectory, owner string) (map[string]*FileReadData, error) {
	scoped, err := ownerTempDirectory(tmpDirectory, owner)
	if err != nil {
		return nil, err
	}
	return l.listFiles(filepath.Join(l.TempStoragePathStr, scoped))
}

func (l *LocalFileUploader) listFiles(targetDir string) (map[string]*FileReadData, error) {
	entries, err := os.ReadDir(targetDir)
	if err != nil {
		// A missing directory is expected on first use, so treat it as empty.
		// Real errors (permissions, IO) should surface so callers can react.
		if errors.Is(err, fs.ErrNotExist) {
			return map[string]*FileReadData{}, nil
		}
		return nil, fmt.Errorf("failed to read directory %s: %w", targetDir, err)
	}

	results := make(map[string]*FileReadData)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()
		if strings.Contains(name, UUID_DELIMITER) {
			parts := strings.SplitN(name, UUID_DELIMITER, 2)
			uid := parts[0]
			if _, err := uuid.Parse(uid); err != nil {
				continue
			}
			data, err := readFileData(filepath.Join(targetDir, name), parts[1])
			if err != nil {
				return nil, err
			}
			results[uid] = data
		}
	}
	return results, nil
}

// readFileData describes the file at path, whose name without its ID
// prefix is name.
func readFileData(path, name string) (*FileReadData, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("failed to inspect file %s: %w", name, err)
	}
	mimeType, err := detectFileMIME(path)
	if err != nil {
		return nil, err
	}
	return &FileReadData{
		Name:      name,
		Size:      info.Size(),
		MIME:      mimeType,
		Extension: filepath.Ext(name),
	}, nil
}

func detectFileMIME(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("failed to open file for MIME detection: %w", err)
	}
	defer file.Close()

	buffer := make([]byte, 512)
	n, err := file.Read(buffer)
	if err != nil && !errors.Is(err, io.EOF) {
		return "", fmt.Errorf("failed to read file for MIME detection: %w", err)
	}
	return http.DetectContentType(buffer[:n]), nil
}
func (l *LocalFileUploader) TempStoragePath(path string) *LocalFileUploader {
	l.TempStoragePathStr = path
	return l
}

func (l *LocalFileUploader) StoragePath(path string) *LocalFileUploader {
	l.StoragePathStr = path
	return l
}

func (l *LocalFileUploader) LoadCORSEnabled(enabled bool) *LocalFileUploader {
	l.LoadCORSEnabledBool = enabled
	return l
}

// servedInline reports whether a stored file may be shown in the browser
// rather than downloaded: raster images, PDFs and plain text, by extension.
func servedInline(name string) bool {
	contentType, _, _ := mime.ParseMediaType(mime.TypeByExtension(filepath.Ext(name)))
	switch {
	case contentType == "image/svg+xml":
		return false
	case strings.HasPrefix(contentType, "image/"), contentType == "application/pdf", contentType == "text/plain":
		return true
	default:
		return false
	}
}
