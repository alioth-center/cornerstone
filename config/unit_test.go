package config_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/alioth-center/cornerstone/config"
)

// ============== I18nCsvLoader Tests ==============

func TestI18nCsvLoader_LoadCsv_Success(t *testing.T) {
	loader := config.NewI18nCsvLoader()

	csvContent := `key,zh,en
key_1,你好,hello
key_2,名字,name
`
	buffer := bytes.NewBufferString(csvContent)

	err := loader.LoadCsv(buffer)
	if err != nil {
		t.Fatalf("LoadCsv failed: %v", err)
	}
}

func TestI18nCsvLoader_LoadCsv_Empty(t *testing.T) {
	loader := config.NewI18nCsvLoader()

	buffer := bytes.NewBufferString("")

	err := loader.LoadCsv(buffer)
	if err != nil {
		t.Fatalf("LoadCsv with empty content should not return error, got: %v", err)
	}
}

func TestI18nCsvLoader_LoadCsv_OnlyHeader(t *testing.T) {
	loader := config.NewI18nCsvLoader()

	buffer := bytes.NewBufferString("key,zh,en")

	err := loader.LoadCsv(buffer)
	if err != nil {
		t.Fatalf("LoadCsv with only header should not return error, got: %v", err)
	}
}

func TestI18nCsvLoader_LoadCsv_InvalidColumnCount(t *testing.T) {
	loader := config.NewI18nCsvLoader()

	csvContent := `key,zh,en
key_1,你好
`
	buffer := bytes.NewBufferString(csvContent)

	err := loader.LoadCsv(buffer)
	if err == nil {
		t.Fatal("LoadCsv with invalid column count should return error")
	}
}

func TestI18nCsvLoader_LoadCsv_MustLoadKeys_Success(t *testing.T) {
	loader := config.NewI18nCsvLoader()
	loader.SetMustLoadKeys([]string{"key_1", "key_2"})
	loader.SetMustLoadLanguages([]string{"zh", "en"})

	csvContent := `key,zh,en
key_1,你好,hello
key_2,名字,name
`
	buffer := bytes.NewBufferString(csvContent)

	err := loader.LoadCsv(buffer)
	if err != nil {
		t.Fatalf("LoadCsv failed: %v", err)
	}
}

func TestI18nCsvLoader_LoadCsv_MustLoadKeys_MissingKey(t *testing.T) {
	loader := config.NewI18nCsvLoader()
	loader.SetMustLoadKeys([]string{"key_3"})
	loader.SetMustLoadLanguages([]string{"zh", "en"})

	csvContent := `key,zh,en
key_1,你好,hello
key_2,名字,name
`
	buffer := bytes.NewBufferString(csvContent)

	err := loader.LoadCsv(buffer)
	if err == nil {
		t.Fatal("LoadCsv with missing must-load key should return error")
	}
	if err != config.ErrI18nMessageLeak {
		t.Fatalf("expected ErrI18nMessageLeak, got: %v", err)
	}
}

func TestI18nCsvLoader_LoadCsv_MustLoadKeys_MissingLanguage(t *testing.T) {
	loader := config.NewI18nCsvLoader()
	loader.SetMustLoadKeys([]string{"key_1"})
	loader.SetMustLoadLanguages([]string{"zh", "en", "ja"})

	csvContent := `key,zh,en
key_1,你好,hello
`
	buffer := bytes.NewBufferString(csvContent)

	err := loader.LoadCsv(buffer)
	if err == nil {
		t.Fatal("LoadCsv with missing language should return error")
	}
	if err != config.ErrI18nMessageLeak {
		t.Fatalf("expected ErrI18nMessageLeak, got: %v", err)
	}
}

func TestI18nCsvLoader_LoadCsv_MustLoadKeys_EmptyTranslation(t *testing.T) {
	loader := config.NewI18nCsvLoader()
	loader.SetMustLoadKeys([]string{"key_1"})
	loader.SetMustLoadLanguages([]string{"zh", "en"})

	csvContent := `key,zh,en
key_1,你好,
`
	buffer := bytes.NewBufferString(csvContent)

	err := loader.LoadCsv(buffer)
	if err == nil {
		t.Fatal("LoadCsv with empty translation should return error")
	}
	if err != config.ErrI18nMessageLeak {
		t.Fatalf("expected ErrI18nMessageLeak, got: %v", err)
	}
}

func TestI18nCsvLoader_LoadCsv_MultipleLanguages(t *testing.T) {
	loader := config.NewI18nCsvLoader()

	csvContent := `key,zh,en,ja,ko
key_1,你好,hello,こんにちは,안녕하세요
key_2,名字,name,名前,이름
`
	buffer := bytes.NewBufferString(csvContent)

	err := loader.LoadCsv(buffer)
	if err != nil {
		t.Fatalf("LoadCsv failed: %v", err)
	}
}

// ============== I18nMessage Tests ==============

func TestI18nMessage_GetByLanguage_Success(t *testing.T) {
	msg := config.I18nMessage{
		"zh": "你好",
		"en": "hello",
	}

	if got := msg.GetByLanguage("zh", "en"); got != "你好" {
		t.Fatalf("GetByLanguage(zh) = %s, want 你好", got)
	}

	if got := msg.GetByLanguage("en", "zh"); got != "hello" {
		t.Fatalf("GetByLanguage(en) = %s, want hello", got)
	}
}

func TestI18nMessage_GetByLanguage_Fallback(t *testing.T) {
	msg := config.I18nMessage{
		"zh": "你好",
		"en": "hello",
	}

	if got := msg.GetByLanguage("ja", "en"); got != "hello" {
		t.Fatalf("GetByLanguage(ja, fallback=en) = %s, want hello", got)
	}

	if got := msg.GetByLanguage("ko", "zh"); got != "你好" {
		t.Fatalf("GetByLanguage(ko, fallback=zh) = %s, want 你好", got)
	}
}

// ============== FileLoader Tests ==============

func createTempYamlDir(t *testing.T, files map[string]string) string {
	t.Helper()
	tempDir, err := os.MkdirTemp("", "config_test_*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}

	for name, content := range files {
		filePath := filepath.Join(tempDir, name)
		if err := os.WriteFile(filePath, []byte(content), 0o644); err != nil {
			os.RemoveAll(tempDir)
			t.Fatalf("failed to write file %s: %v", name, err)
		}
	}

	return tempDir
}

func TestFileLoader_LoadDir_Success(t *testing.T) {
	files := map[string]string{
		"app.yaml": "name: test\nversion: 1.0\n",
		"db.yaml":  "host: localhost\nport: 3306\n",
	}
	tempDir := createTempYamlDir(t, files)
	defer os.RemoveAll(tempDir)

	loader := config.NewYamlFileLoader()

	err := loader.LoadDir(tempDir)
	if err != nil {
		t.Fatalf("LoadDir failed: %v", err)
	}
}

func TestFileLoader_LoadDir_NonExistent(t *testing.T) {
	loader := config.NewYamlFileLoader()

	err := loader.LoadDir("/non/existent/path")
	if err == nil {
		t.Fatal("LoadDir with non-existent path should return error")
	}
}

func TestFileLoader_LoadDir_FileInsteadOfDir(t *testing.T) {
	tempFile, err := os.CreateTemp("", "test_*.yaml")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	tempFile.Close()
	defer os.Remove(tempFile.Name())

	loader := config.NewYamlFileLoader()

	err = loader.LoadDir(tempFile.Name())
	if err == nil {
		t.Fatal("LoadDir with file path should return error")
	}
	if err != config.ErrFileNotExist {
		t.Fatalf("expected ErrFileNotExist, got: %v", err)
	}
}

func TestFileLoader_GetByNamespace_Success(t *testing.T) {
	files := map[string]string{
		"app.yaml": "name: test\nversion: \"1.0\"\n",
	}
	tempDir := createTempYamlDir(t, files)
	defer os.RemoveAll(tempDir)

	loader := config.NewYamlFileLoader()

	if err := loader.LoadDir(tempDir); err != nil {
		t.Fatalf("LoadDir failed: %v", err)
	}

	type AppConfig struct {
		Name    string `yaml:"name"`
		Version string `yaml:"version"`
	}

	var appConfig AppConfig
	err := loader.GetByNamespace("app", &appConfig)
	if err != nil {
		t.Fatalf("GetByNamespace failed: %v", err)
	}

	if appConfig.Name != "test" {
		t.Fatalf("appConfig.Name = %s, want test", appConfig.Name)
	}
	if appConfig.Version != "1.0" {
		t.Fatalf("appConfig.Version = %s, want 1.0", appConfig.Version)
	}
}

func TestFileLoader_GetByNamespace_NonExistent(t *testing.T) {
	files := map[string]string{
		"app.yaml": "name: test\n",
	}
	tempDir := createTempYamlDir(t, files)
	defer os.RemoveAll(tempDir)

	loader := config.NewYamlFileLoader()

	if err := loader.LoadDir(tempDir); err != nil {
		t.Fatalf("LoadDir failed: %v", err)
	}

	var receiver map[string]any
	err := loader.GetByNamespace("nonexistent", &receiver)
	if err == nil {
		t.Fatal("GetByNamespace with non-existent namespace should return error")
	}
	if err != config.ErrNamespaceNotExist {
		t.Fatalf("expected ErrNamespaceNotExist, got: %v", err)
	}
}

func TestFileLoader_GetByNamespace_IgnoreNonYamlFiles(t *testing.T) {
	files := map[string]string{
		"app.yaml":  "name: test\n",
		"readme.md": "# README\n",
		"data.json": `{"key": "value"}`,
	}
	tempDir := createTempYamlDir(t, files)
	defer os.RemoveAll(tempDir)

	loader := config.NewYamlFileLoader()

	if err := loader.LoadDir(tempDir); err != nil {
		t.Fatalf("LoadDir failed: %v", err)
	}

	var appConfig map[string]any
	err := loader.GetByNamespace("app", &appConfig)
	if err != nil {
		t.Fatalf("GetByNamespace for app.yaml failed: %v", err)
	}

	var readmeConfig map[string]any
	err = loader.GetByNamespace("readme", &readmeConfig)
	if err == nil {
		t.Fatal("GetByNamespace for readme.md should fail (not .yaml)")
	}

	var dataConfig map[string]any
	err = loader.GetByNamespace("data", &dataConfig)
	if err == nil {
		t.Fatal("GetByNamespace for data.json should fail (not .yaml)")
	}
}

func TestFileLoader_GetByNamespace_MultipleCallsSameNamespace(t *testing.T) {
	files := map[string]string{
		"app.yaml": "name: test\nversion: \"1.0\"\n",
	}
	tempDir := createTempYamlDir(t, files)
	defer os.RemoveAll(tempDir)

	loader := config.NewYamlFileLoader()

	if err := loader.LoadDir(tempDir); err != nil {
		t.Fatalf("LoadDir failed: %v", err)
	}

	type AppConfig struct {
		Name    string `yaml:"name"`
		Version string `yaml:"version"`
	}

	// First read
	var config1 AppConfig
	if err := loader.GetByNamespace("app", &config1); err != nil {
		t.Fatalf("first GetByNamespace failed: %v", err)
	}

	// Second read (from cache)
	var config2 AppConfig
	if err := loader.GetByNamespace("app", &config2); err != nil {
		t.Fatalf("second GetByNamespace failed: %v", err)
	}

	if config1.Name != config2.Name || config1.Version != config2.Version {
		t.Fatal("multiple reads should return same data")
	}
}

func TestFileLoader_LoadDir_WithSubdirectories(t *testing.T) {
	files := map[string]string{
		"app.yaml": "name: test\n",
	}
	tempDir := createTempYamlDir(t, files)
	defer os.RemoveAll(tempDir)

	// Create a subdirectory
	subDir := filepath.Join(tempDir, "subdir")
	if err := os.Mkdir(subDir, 0o755); err != nil {
		t.Fatalf("failed to create subdir: %v", err)
	}

	loader := config.NewYamlFileLoader()

	err := loader.LoadDir(tempDir)
	if err != nil {
		t.Fatalf("LoadDir with subdirectories failed: %v", err)
	}

	var appConfig map[string]any
	if err := loader.GetByNamespace("app", &appConfig); err != nil {
		t.Fatalf("GetByNamespace for app.yaml failed: %v", err)
	}
}
