package config

import (
	"bytes"
	"encoding/json"
	"errors"

	"gopkg.in/yaml.v3"
)

const (
	ExtensionYaml = ".yaml"
	ExtensionJson = ".json"
)

type Deserializer interface {
	Extension() string
	Decode(input *bytes.Buffer, receiver any) error
}

type yamlDeserializer struct{}

func (y yamlDeserializer) Extension() string {
	return ExtensionYaml
}

func (y yamlDeserializer) Decode(input *bytes.Buffer, receiver any) (err error) {
	return yaml.NewDecoder(input).Decode(receiver)
}

type jsonDeserializer struct{}

func (j jsonDeserializer) Extension() string {
	return ExtensionJson
}

func (j jsonDeserializer) Decode(input *bytes.Buffer, receiver any) (err error) {
	return json.NewDecoder(input).Decode(receiver)
}

var (
	ErrFileNotExist         = errors.New("file does not exist")
	ErrNamespaceNotExist    = errors.New("namespace does not exist")
	ErrInvalidI18nCsv       = errors.New("invalid i18n csv")
	ErrI18nMessageLeak      = errors.New("i18n message leak")
	ErrConcurrentNotAllowed = errors.New("concurrent not allowed")
)

const (
	i18nKeyNotExist = "!i18n_key_not_exist"
	i18nKeyNotLoad  = "!i18n_key_not_load"
)

const (
	LanguageEnglish    = "en"
	LanguageChinese    = "zh"
	LanguageJapanese   = "ja"
	LanguageKorean     = "ko"
	LanguageFrench     = "fr"
	LanguageGerman     = "de"
	LanguageSpanish    = "es"
	LanguageRussian    = "ru"
	LanguagePortuguese = "pt"
	LanguageItalian    = "it"
	LanguageArabic     = "ar"
	LanguageHindi      = "hi"
	LanguageBengali    = "bn"
	LanguageTurkish    = "tr"
	LanguageVietnamese = "vi"
	LanguageThai       = "th"
	LanguageIndonesian = "id"
	LanguageMalay      = "ms"
	LanguageDutch      = "nl"
	LanguagePolish     = "pl"
	LanguageSwedish    = "sv"
	LanguageNorwegian  = "no"
	LanguageDanish     = "da"
	LanguageFinnish    = "fi"
	LanguageGreek      = "el"
	LanguageCzech      = "cs"
	LanguageRomanian   = "ro"
	LanguageHungarian  = "hu"
	LanguageUkrainian  = "uk"
	LanguageHebrew     = "he"
	LanguagePersian    = "fa"
)
