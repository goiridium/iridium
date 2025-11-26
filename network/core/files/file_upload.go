package files

//
//func HandleServerRequest(ctx *context.FieldContext[T], w http.ResponseWriter, r *http.Request) {
//
//	// Ensure defaults are loaded if not overridden
//	i.ensureDefaultHandlers()
//
//	switch r.Method {
//	case http.MethodPost:
//		// Process: Upload a file
//		id, err := i.StoreHandler(ctx, w, r)
//		if err != nil {
//			http.Error(w, err.Error(), http.StatusInternalServerError)
//			return
//		}
//		// FilePond expects the server id as text/plain body
//		w.Header().Set("Content-Type", "text/plain")
//		w.Write([]byte(id))
//
//	case http.MethodDelete:
//		// Revert: Delete a temporary file
//		// FilePond sends the ID in the body
//		bodyBytes, err := io.ReadAll(r.Body)
//		if err != nil {
//			http.Error(w, "Failed to read body", http.StatusBadRequest)
//			return
//		}
//		fileID := string(bodyBytes)
//
//		if err := i.FileDeleteHandler(ctx, fileID); err != nil {
//			// We usually don't fail hard on delete errors, but logging is good
//			fmt.Printf("Error deleting file %s: %v\n", fileID, err)
//		}
//		w.WriteHeader(http.StatusOK)
//
//	case http.MethodGet:
//		// Load/Fetch/Restore: Get the file content
//		// FilePond sends the ID in the query string or URL param depending on config.
//		// Assuming query param 'load' or simply the URL path.
//		// For this example, we assume the ID is passed as a query param ?id=...
//		// or extracted from the URL by the router.
//
//		// Let's try to get it from query string "id" or "file"
//		fileID := r.URL.Query().Get("id")
//		if fileID == "" {
//			// Fallback: check if it's in the path (depends on your router)
//			// Assuming the ID is the last part of the path for 'restore'
//			parts := strings.Split(r.URL.Path, "/")
//			if len(parts) > 0 {
//				fileID = parts[len(parts)-1]
//			}
//		}
//
//		if err := i.FileFindHandler(ctx, w, r, fileID); err != nil {
//			http.Error(w, "File not found", http.StatusNotFound)
//			return
//		}
//
//	// HEAD and PATCH are used for chunking.
//	// If you support chunking, implement them here.
//	default:
//		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
//	}
//}
//
//// ---------------------------------------------------------
//// DEFAULT IMPLEMENTATIONS
//// ---------------------------------------------------------
//
//// DefaultLocalStore saves the file to local disk in a tmp folder structure
//func DefaultLocalStore(ctx *context.FieldContext[T], w http.ResponseWriter, r *http.Request) (string, error) {
//	// 1. Parse Multipart Form (32MB max memory)
//	if err := r.ParseMultipartForm(32 << 20); err != nil {
//		return "", fmt.Errorf("failed to parse multipart form: %w", err)
//	}
//
//	// NOTE: Because of the JS logic we added, r.Form now contains the parent form fields.
//	// You can access them via r.FormValue("fieldName") if needed for context rules.
//
//	// 2. Retrieve the file
//	// FilePond usually sends the file with the name matching the input name
//	file, header, err := r.FormFile(i.Name) // i.Name is the field name
//	if err != nil {
//		// Fallback: FilePond sometimes sends it as "filepond"
//		file, header, err = r.FormFile("filepond")
//		if err != nil {
//			return "", fmt.Errorf("failed to retrieve file from request: %w", err)
//		}
//	}
//	defer file.Close()
//
//	// 3. Generate Unique ID (Folder approach)
//	// Structure: ./storage/tmp/{uuid}/{filename}
//	// We use a UUID folder to prevent filename collisions
//	uid := uuid.New().String()
//	folderPath := filepath.Join(i.StoragePath, uid)
//
//	if err := os.MkdirAll(folderPath, 0755); err != nil {
//		return "", fmt.Errorf("failed to create directory: %w", err)
//	}
//
//	filePath := filepath.Join(folderPath, header.Filename)
//
//	// 4. Save File
//	dst, err := os.Create(filePath)
//	if err != nil {
//		return "", fmt.Errorf("failed to create file: %w", err)
//	}
//	defer dst.Close()
//
//	if _, err := io.Copy(dst, file); err != nil {
//		return "", fmt.Errorf("failed to save file content: %w", err)
//	}
//
//	// Return the UUID as the reference ID
//	return uid, nil
//}
//
//// DefaultLocalDelete removes the folder containing the file
//func DefaultLocalDelete(ctx *context.FieldContext[T], fileID string) error {
//	// Sanitize fileID to prevent directory traversal
//	cleanID := filepath.Base(fileID)
//	targetPath := filepath.Join(i.StoragePath, cleanID)
//
//	// Security check: ensure target is inside storage path
//	if !strings.HasPrefix(targetPath, i.StoragePath) {
//		return fmt.Errorf("invalid file path")
//	}
//
//	return os.RemoveAll(targetPath)
//}
//
//// DefaultLocalFind streams the file back to the browser
//func DefaultLocalFind(ctx *context.FieldContext[T], w http.ResponseWriter, r *http.Request, fileID string) error {
//	cleanID := filepath.Base(fileID)
//	folderPath := filepath.Join(i.StoragePath, cleanID)
//
//	// Find the file in the folder (we don't know the filename extension immediately)
//	entries, err := os.ReadDir(folderPath)
//	if err != nil || len(entries) == 0 {
//		return fmt.Errorf("file not found")
//	}
//
//	fileName := entries[0].Name()
//	fullPath := filepath.Join(folderPath, fileName)
//
//	file, err := os.Open(fullPath)
//	if err != nil {
//		return err
//	}
//	defer file.Close()
//
//	// Determine content type
//	// If you want to be precise, read the first 512 bytes to sniff type,
//	// or assume based on extension.
//	buffer := make([]byte, 512)
//	file.Read(buffer)
//	contentType := http.DetectContentType(buffer)
//
//	// Reset cursor
//	file.Seek(0, 0)
//
//	// Set Headers
//	w.Header().Set("Content-Type", contentType)
//	w.Header().Set("Content-Disposition", fmt.Sprintf("inline; filename=\"%s\"", fileName))
//
//	_, err = io.Copy(w, file)
//	return err
//}
