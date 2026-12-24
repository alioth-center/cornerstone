package storage_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	srvlog "github.com/alioth-center/cornerstone/logger/service"
	"github.com/alioth-center/cornerstone/storage"
	"github.com/alioth-center/cornerstone/trace"
)

func TestMain(m *testing.M) {
	// Initialize the default tracer before running tests
	trace.InitDefaultTracer("test-instance", "test-service")
	os.Exit(m.Run())
}

// ============== Mock Logger ==============

type mockField struct {
	message string
	data    any
	labels  map[string][]string
	err     error
	cause   string
}

func (m *mockField) Messagef(format string, args ...any) srvlog.Field {
	m.message = format
	return m
}

func (m *mockField) Data(data any) srvlog.Field {
	m.data = data
	return m
}

func (m *mockField) Labels(key string, values ...string) srvlog.Field {
	if m.labels == nil {
		m.labels = make(map[string][]string)
	}
	m.labels[key] = values
	return m
}

func (m *mockField) Format() *srvlog.Content {
	return &srvlog.Content{}
}

func (m *mockField) ErrorWithCause(err error, causeKey string, format string, args ...any) srvlog.Field {
	m.err = err
	m.cause = causeKey
	m.message = format
	return m
}

type mockLogger struct{}

func (m *mockLogger) Debug(field srvlog.Field) {}
func (m *mockLogger) Info(field srvlog.Field)  {}
func (m *mockLogger) Warn(field srvlog.Field)  {}
func (m *mockLogger) Error(field srvlog.Field) {}
func (m *mockLogger) Fatal(field srvlog.Field) {}

func newMockLogger() *mockLogger {
	return &mockLogger{}
}

func newMockField() *mockField {
	return &mockField{}
}

// ============== Helper Functions ==============

func createTempDir(t *testing.T) string {
	t.Helper()
	tempDir, err := os.MkdirTemp("", "file_storage_test_*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	return tempDir
}

func createTempFile(t *testing.T, dir, name, content string) {
	t.Helper()
	filePath := filepath.Join(dir, name)
	if err := os.WriteFile(filePath, []byte(content), 0o644); err != nil {
		t.Fatalf("failed to write file %s: %v", name, err)
	}
}

func createTempSubDir(t *testing.T, parent, name string) string {
	t.Helper()
	subDir := filepath.Join(parent, name)
	if err := os.MkdirAll(subDir, 0o755); err != nil {
		t.Fatalf("failed to create subdir %s: %v", name, err)
	}
	return subDir
}

// ============== NewFileStorage Tests ==============

func TestNewFileStorage_ExistingDir(t *testing.T) {
	tempDir := createTempDir(t)
	defer os.RemoveAll(tempDir)

	fs, err := storage.NewFileStorage(tempDir, newMockLogger())
	if err != nil {
		t.Fatalf("NewFileStorage failed: %v", err)
	}
	if fs == nil {
		t.Fatal("expected non-nil storage")
	}
}

func TestNewFileStorage_NonExistentDir(t *testing.T) {
	tempDir := createTempDir(t)
	defer os.RemoveAll(tempDir)

	nonExistentPath := filepath.Join(tempDir, "nonexistent")

	fs, err := storage.NewFileStorage(nonExistentPath, newMockLogger())
	if err != nil {
		t.Fatalf("NewFileStorage failed: %v", err)
	}
	if fs == nil {
		t.Fatal("expected non-nil storage")
	}

	// Verify directory was created
	if _, statErr := os.Stat(nonExistentPath); os.IsNotExist(statErr) {
		t.Fatal("expected directory to be created")
	}
}

func TestNewFileStorage_PathIsFile(t *testing.T) {
	tempDir := createTempDir(t)
	defer os.RemoveAll(tempDir)

	// Create a file at the path
	filePath := filepath.Join(tempDir, "testfile")
	createTempFile(t, tempDir, "testfile", "content")

	_, err := storage.NewFileStorage(filePath, newMockLogger())
	if err != storage.ErrStorageUnavailable {
		t.Fatalf("expected ErrStorageUnavailable, got: %v", err)
	}
}

// ============== WriteFile Tests ==============

func TestFileStorage_WriteFile_Success(t *testing.T) {
	tempDir := createTempDir(t)
	defer os.RemoveAll(tempDir)

	fs, err := storage.NewFileStorage(tempDir, newMockLogger())
	if err != nil {
		t.Fatalf("NewFileStorage failed: %v", err)
	}

	content := bytes.NewBufferString("hello world")
	err = fs.WriteFile(context.Background(), "test.txt", content)
	if err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	// Verify file was created
	data, err := os.ReadFile(filepath.Join(tempDir, "test.txt"))
	if err != nil {
		t.Fatalf("failed to read written file: %v", err)
	}
	if string(data) != "hello world" {
		t.Fatalf("file content = %s, want 'hello world'", string(data))
	}
}

func TestFileStorage_WriteFile_SubDirectory(t *testing.T) {
	tempDir := createTempDir(t)
	defer os.RemoveAll(tempDir)

	fs, err := storage.NewFileStorage(tempDir, newMockLogger())
	if err != nil {
		t.Fatalf("NewFileStorage failed: %v", err)
	}

	// Create subdirectory
	subDir := createTempSubDir(t, tempDir, "subdir")

	content := bytes.NewBufferString("nested content")
	err = fs.WriteFile(context.Background(), "subdir/nested.txt", content)
	if err != nil {
		t.Fatalf("WriteFile to subdirectory failed: %v", err)
	}

	// Verify file was created
	data, err := os.ReadFile(filepath.Join(subDir, "nested.txt"))
	if err != nil {
		t.Fatalf("failed to read written file: %v", err)
	}
	if string(data) != "nested content" {
		t.Fatalf("file content = %s, want 'nested content'", string(data))
	}
}

// ============== ReadFile Tests ==============

func TestFileStorage_ReadFile_Success(t *testing.T) {
	tempDir := createTempDir(t)
	defer os.RemoveAll(tempDir)

	fs, err := storage.NewFileStorage(tempDir, newMockLogger())
	if err != nil {
		t.Fatalf("NewFileStorage failed: %v", err)
	}

	// Create test file
	createTempFile(t, tempDir, "test.txt", "hello world")

	content, err := fs.ReadFile(context.Background(), "test.txt")
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}

	if content.String() != "hello world" {
		t.Fatalf("content = %s, want 'hello world'", content.String())
	}
}

func TestFileStorage_ReadFile_NonExistent(t *testing.T) {
	tempDir := createTempDir(t)
	defer os.RemoveAll(tempDir)

	fs, err := storage.NewFileStorage(tempDir, newMockLogger())
	if err != nil {
		t.Fatalf("NewFileStorage failed: %v", err)
	}

	_, err = fs.ReadFile(context.Background(), "nonexistent.txt")
	if err != storage.ErrStorageResourceNotExist {
		t.Fatalf("expected ErrStorageResourceNotExist, got: %v", err)
	}
}

func TestFileStorage_ReadFile_EmptyFile(t *testing.T) {
	tempDir := createTempDir(t)
	defer os.RemoveAll(tempDir)

	fs, err := storage.NewFileStorage(tempDir, newMockLogger())
	if err != nil {
		t.Fatalf("NewFileStorage failed: %v", err)
	}

	// Create empty file
	createTempFile(t, tempDir, "empty.txt", "")

	content, err := fs.ReadFile(context.Background(), "empty.txt")
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}

	if content.String() != "" {
		t.Fatalf("content = %s, want empty string", content.String())
	}
}

// ============== Exists Tests ==============

func TestFileStorage_Exists_True(t *testing.T) {
	tempDir := createTempDir(t)
	defer os.RemoveAll(tempDir)

	fs, err := storage.NewFileStorage(tempDir, newMockLogger())
	if err != nil {
		t.Fatalf("NewFileStorage failed: %v", err)
	}

	// Create test file
	createTempFile(t, tempDir, "test.txt", "content")

	exist, err := fs.Exists(context.Background(), "test.txt")
	if err != nil {
		t.Fatalf("Exists failed: %v", err)
	}

	if !exist {
		t.Fatal("expected exist to be true")
	}
}

func TestFileStorage_Exists_False(t *testing.T) {
	tempDir := createTempDir(t)
	defer os.RemoveAll(tempDir)

	fs, err := storage.NewFileStorage(tempDir, newMockLogger())
	if err != nil {
		t.Fatalf("NewFileStorage failed: %v", err)
	}

	exist, err := fs.Exists(context.Background(), "nonexistent.txt")
	if err != nil {
		t.Fatalf("Exists failed: %v", err)
	}

	if exist {
		t.Fatal("expected exist to be false")
	}
}

func TestFileStorage_Exists_Directory(t *testing.T) {
	tempDir := createTempDir(t)
	defer os.RemoveAll(tempDir)

	fs, err := storage.NewFileStorage(tempDir, newMockLogger())
	if err != nil {
		t.Fatalf("NewFileStorage failed: %v", err)
	}

	// Create subdirectory
	createTempSubDir(t, tempDir, "subdir")

	exist, err := fs.Exists(context.Background(), "subdir")
	if err != nil {
		t.Fatalf("Exists failed: %v", err)
	}

	if !exist {
		t.Fatal("expected directory to exist")
	}
}

// ============== ListFiles Tests ==============

func TestFileStorage_ListFiles_Success(t *testing.T) {
	tempDir := createTempDir(t)
	defer os.RemoveAll(tempDir)

	fs, err := storage.NewFileStorage(tempDir, newMockLogger())
	if err != nil {
		t.Fatalf("NewFileStorage failed: %v", err)
	}

	// Create test files
	createTempFile(t, tempDir, "file1.txt", "content1")
	createTempFile(t, tempDir, "file2.txt", "content2")
	createTempFile(t, tempDir, "file3.txt", "content3")

	files, err := fs.ListFiles(context.Background(), "")
	if err != nil {
		t.Fatalf("ListFiles failed: %v", err)
	}

	if len(files) != 3 {
		t.Fatalf("expected 3 files, got %d", len(files))
	}

	// Check all files are present
	fileMap := make(map[string]bool)
	for _, f := range files {
		fileMap[f] = true
	}
	if !fileMap["file1.txt"] || !fileMap["file2.txt"] || !fileMap["file3.txt"] {
		t.Fatal("missing expected files in list")
	}
}

func TestFileStorage_ListFiles_NonExistentDir(t *testing.T) {
	tempDir := createTempDir(t)
	defer os.RemoveAll(tempDir)

	fs, err := storage.NewFileStorage(tempDir, newMockLogger())
	if err != nil {
		t.Fatalf("NewFileStorage failed: %v", err)
	}

	_, err = fs.ListFiles(context.Background(), "nonexistent")
	if err != storage.ErrStorageResourceNotExist {
		t.Fatalf("expected ErrStorageResourceNotExist, got: %v", err)
	}
}

func TestFileStorage_ListFiles_EmptyDir(t *testing.T) {
	tempDir := createTempDir(t)
	defer os.RemoveAll(tempDir)

	fs, err := storage.NewFileStorage(tempDir, newMockLogger())
	if err != nil {
		t.Fatalf("NewFileStorage failed: %v", err)
	}

	files, err := fs.ListFiles(context.Background(), "")
	if err != nil {
		t.Fatalf("ListFiles failed: %v", err)
	}

	if len(files) != 0 {
		t.Fatalf("expected 0 files in empty dir, got %d", len(files))
	}
}

func TestFileStorage_ListFiles_IgnoreDirectories(t *testing.T) {
	tempDir := createTempDir(t)
	defer os.RemoveAll(tempDir)

	fs, err := storage.NewFileStorage(tempDir, newMockLogger())
	if err != nil {
		t.Fatalf("NewFileStorage failed: %v", err)
	}

	// Create test files and directory
	createTempFile(t, tempDir, "file1.txt", "content1")
	createTempSubDir(t, tempDir, "subdir")
	createTempFile(t, tempDir, "file2.txt", "content2")

	files, err := fs.ListFiles(context.Background(), "")
	if err != nil {
		t.Fatalf("ListFiles failed: %v", err)
	}

	if len(files) != 2 {
		t.Fatalf("expected 2 files (directory should be ignored), got %d", len(files))
	}
}

func TestFileStorage_ListFiles_WithPrefix(t *testing.T) {
	tempDir := createTempDir(t)
	defer os.RemoveAll(tempDir)

	fs, err := storage.NewFileStorage(tempDir, newMockLogger())
	if err != nil {
		t.Fatalf("NewFileStorage failed: %v", err)
	}

	// Create subdirectory with files
	subDir := createTempSubDir(t, tempDir, "subdir")
	createTempFile(t, subDir, "nested1.txt", "content1")
	createTempFile(t, subDir, "nested2.txt", "content2")

	// Create file in root
	createTempFile(t, tempDir, "root.txt", "root content")

	// List files in subdirectory
	files, err := fs.ListFiles(context.Background(), "subdir")
	if err != nil {
		t.Fatalf("ListFiles failed: %v", err)
	}

	if len(files) != 2 {
		t.Fatalf("expected 2 files in subdir, got %d", len(files))
	}

	// Verify root file is not included
	fileMap := make(map[string]bool)
	for _, f := range files {
		fileMap[f] = true
	}
	if !fileMap["nested1.txt"] || !fileMap["nested2.txt"] {
		t.Fatal("missing expected nested files")
	}
	if fileMap["root.txt"] {
		t.Fatal("root.txt should not be in subdir listing")
	}
}

// ============== Integration Tests ==============

func TestFileStorage_WriteAndRead(t *testing.T) {
	tempDir := createTempDir(t)
	defer os.RemoveAll(tempDir)

	fs, err := storage.NewFileStorage(tempDir, newMockLogger())
	if err != nil {
		t.Fatalf("NewFileStorage failed: %v", err)
	}

	// Write file
	writeContent := bytes.NewBufferString("test content for integration")
	if err := fs.WriteFile(context.Background(), "integration.txt", writeContent); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	// Verify exists
	exist, err := fs.Exists(context.Background(), "integration.txt")
	if err != nil {
		t.Fatalf("Exists failed: %v", err)
	}
	if !exist {
		t.Fatal("file should exist after write")
	}

	// Read file
	readContent, err := fs.ReadFile(context.Background(), "integration.txt")
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}

	if readContent.String() != "test content for integration" {
		t.Fatalf("content = %s, want 'test content for integration'", readContent.String())
	}
}

func TestFileStorage_Overwrite(t *testing.T) {
	tempDir := createTempDir(t)
	defer os.RemoveAll(tempDir)

	fs, err := storage.NewFileStorage(tempDir, newMockLogger())
	if err != nil {
		t.Fatalf("NewFileStorage failed: %v", err)
	}

	// Write initial content
	initialContent := bytes.NewBufferString("initial content")
	if err := fs.WriteFile(context.Background(), "overwrite.txt", initialContent); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	// Overwrite with new content
	newContent := bytes.NewBufferString("new content")
	if err := fs.WriteFile(context.Background(), "overwrite.txt", newContent); err != nil {
		t.Fatalf("WriteFile overwrite failed: %v", err)
	}

	// Verify new content
	readContent, err := fs.ReadFile(context.Background(), "overwrite.txt")
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}

	if readContent.String() != "new content" {
		t.Fatalf("content = %s, want 'new content'", readContent.String())
	}
}
