package config

import (
	"bytes"
	"encoding/csv"
	"slices"
	"sync/atomic"
)

type I18nMessage map[string]string

func (i I18nMessage) GetByLanguage(language string, fallbackLanguage string) string {
	translation, exist := i[language]
	if !exist {
		return i[fallbackLanguage]
	}

	return translation
}

type i18nCsvLoader struct {
	messages          map[string]I18nMessage
	mustLoadKeys      []string
	mustLoadLanguages []string
	defaultLanguage   string
	initLock          atomic.Bool
}

func (l *i18nCsvLoader) LoadCsv(content *bytes.Buffer) error {
	reader := csv.NewReader(content)
	records, readErr := reader.ReadAll()
	if readErr != nil {
		return readErr
	}
	if len(records) < 2 {
		return nil
	}
	headers := records[0]
	if len(headers) < 2 {
		return nil
	}

	if l.defaultLanguage != "" && !slices.Contains(l.mustLoadLanguages, l.defaultLanguage) {
		l.mustLoadLanguages = append(l.mustLoadLanguages, l.defaultLanguage)
	}
	languages := headers[1:]
	messages := make(map[string]I18nMessage)
	for _, record := range records[1:] {
		if len(record) < len(headers) {
			return ErrInvalidI18nCsv
		}

		key := record[0]
		i18nMsg := make(I18nMessage)
		for j, lang := range languages {
			i18nMsg[lang] = record[j+1]
		}
		messages[key] = i18nMsg
	}
	for _, key := range l.mustLoadKeys {
		msg, exists := messages[key]
		if !exists {
			return ErrI18nMessageLeak
		}

		for _, lang := range l.mustLoadLanguages {
			translation, hasLang := msg[lang]
			if !hasLang || len(translation) == 0 {
				return ErrI18nMessageLeak
			}
		}
	}
	l.messages = messages
	l.initLock.Store(true)

	return nil
}

func (l *i18nCsvLoader) SetMustLoadKeys(keys []string) {
	l.mustLoadKeys = keys
}

func (l *i18nCsvLoader) SetMustLoadLanguages(languages []string) {
	l.mustLoadLanguages = languages
}

func (l *i18nCsvLoader) SetDefaultLanguage(language string) {
	l.defaultLanguage = language
}

func (l *i18nCsvLoader) GetTranslation(key string, language string) string {
	if !l.initLock.Load() {
		return i18nKeyNotLoad
	}

	message, exist := l.messages[key]
	if !exist {
		return i18nKeyNotExist
	}

	return message.GetByLanguage(language, l.defaultLanguage)
}

func NewI18nCsvLoader() I18nCsvLoader {
	return &i18nCsvLoader{
		messages:          make(map[string]I18nMessage),
		mustLoadKeys:      []string{},
		mustLoadLanguages: []string{},
	}
}
