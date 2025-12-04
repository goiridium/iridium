package files_test

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/network/core/files"
)

// ---------------------------------------------------------
// Mocks for Iridium dependencies to make the test runnable
// ---------------------------------------------------------

// MockModel satisfies core.Model constraint (assuming it requires basics)
type MockModel struct {
	ID uint
}

func (m MockModel) GetId() uint { return 1 }

// ---------------------------------------------------------
// Test Suite
// ---------------------------------------------------------

func TestLocalFileUploader(t *testing.T) {
	// 1. Setup temporary directories for the test
	tempDir, err := os.MkdirTemp("", "iridium_temp")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tempDir) // Clean up

	storageDir, err := os.MkdirTemp("", "iridium_storage")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(storageDir) // Clean up

	// Initialize the Uploader
	uploader := &files.LocalFileUploader[MockModel]{
		TempStoragePath: tempDir,
		StoragePath:     storageDir,
		LoadCorsEnabled: true,
	}

	// Used to track the UUID generated in the POST test to use in the GET test
	var uploadedUUID string
	const formName = "myFile"
	const fileContent = "Hello, FilePond!"
	const fileName = "test_document.txt"

	t.Run("POST: Upload File", func(t *testing.T) {
		// Create a buffer to write our multipart form data
		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)

		// Add the file part
		part, err := writer.CreateFormFile(formName, fileName)
		if err != nil {
			t.Fatal(err)
		}
		_, err = io.Copy(part, strings.NewReader(fileContent))
		if err != nil {
			t.Fatal(err)
		}
		writer.Close()

		// Create Request and Recorder
		req := httptest.NewRequest(http.MethodPost, "/", body)
		req.Header.Set("Content-Type", writer.FormDataContentType())
		rec := httptest.NewRecorder()

		// Parse the multipart form manually to generate the 'files' map
		// (In a real app, the framework middleware likely does this)
		err = req.ParseMultipartForm(10 << 20)
		if err != nil {
			t.Fatal(err)
		}
		filesMap := req.MultipartForm.File

		// Construct Context
		ctx := &context.FieldContext[MockModel]{
			FormSubmitContext: context.FormSubmitContext[MockModel]{
				Context: context.NewContext(req, rec),
			},
		}

		// Execute
		err = uploader.HandleServerRequest(formName, ctx, filesMap)
		if err != nil {
			t.Fatalf("Handler returned error: %v", err)
		}

		// Assertions
		if rec.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", rec.Code)
		}

		uploadedUUID = rec.Body.String()
		if len(uploadedUUID) == 0 {
			t.Fatal("Expected a UUID response, got empty string")
		}

		// Verify file exists in TempStoragePath
		expectedPath := filepath.Join(tempDir, uploadedUUID, fileName)
		if _, err := os.Stat(expectedPath); os.IsNotExist(err) {
			t.Errorf("File was not saved to temp path: %s", expectedPath)
		}
	})

	t.Run("GET: Load File", func(t *testing.T) {
		// NOTE: The 'load' method reads from StoragePath, but 'process' writes to TempStoragePath.
		// For this test to work, we must manually move the file to StoragePath,
		// simulating a completed workflow or directly seeding the file.

		// Seed a file in StoragePath specifically for this test
		seedUUID := "550e8400-e29b-41d4-a716-446655440000"
		seedDir := filepath.Join(storageDir, seedUUID)
		os.MkdirAll(seedDir, 0755)
		os.WriteFile(filepath.Join(seedDir, fileName), []byte(fileContent), 0644)

		// Create Request
		targetURL := fmt.Sprintf("/?load=%s", seedUUID)
		req := httptest.NewRequest(http.MethodGet, targetURL, nil)
		rec := httptest.NewRecorder()

		// Construct Context
		ctx := &context.FieldContext[MockModel]{
			FormSubmitContext: context.FormSubmitContext[MockModel]{
				Context: context.NewContext(req, rec),
			},
		}

		// Execute (Pass nil for files map as it's not used in GET)
		err := uploader.HandleServerRequest(formName, ctx, nil)
		if err != nil {
			t.Fatalf("Handler returned error: %v", err)
		}

		// Assertions
		if rec.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", rec.Code)
		}

		// Check Body Content
		if rec.Body.String() != fileContent {
			t.Errorf("Expected body %q, got %q", fileContent, rec.Body.String())
		}

		// Check Content-Disposition Header
		expectedCD := fmt.Sprintf("inline; filename=\"%s\"", fileName)
		if got := rec.Header().Get("Content-Disposition"); got != expectedCD {
			t.Errorf("Expected Content-Disposition: %s, got %s", expectedCD, got)
		}

		// Check CORS Header
		if got := rec.Header().Get("Access-Control-Expose-Headers"); got != "Content-Disposition" {
			t.Errorf("Expected CORS header to expose Content-Disposition, got %s", got)
		}
	})

	t.Run("GET: Load Missing File", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/?load=missing-uuid", nil)
		rec := httptest.NewRecorder()

		ctx := &context.FieldContext[MockModel]{
			FormSubmitContext: context.FormSubmitContext[MockModel]{
				Context: context.NewContext(req, rec),
			},
		}

		// We expect an error return or a 404 handled inside
		err := uploader.HandleServerRequest(formName, ctx, nil)

		// Depending on your implementation, it might return an error object
		// OR write 404 to the writer. Your code does both.
		if err == nil && rec.Code != http.StatusNotFound {
			t.Error("Expected error or 404 for missing file")
		}
	})
}
