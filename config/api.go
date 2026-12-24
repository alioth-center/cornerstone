package config

import "bytes"

type FileLoader interface {
	LoadDir(path string) error
	GetByNamespace(namespace string, receiver any) error
}

type I18nCsvLoader interface {
	LoadCsv(content *bytes.Buffer) error
	SetMustLoadKeys(keys []string)
	SetMustLoadLanguages(languages []string)
	SetDefaultLanguage(language string)
	GetTranslation(key string, language string) string
}
