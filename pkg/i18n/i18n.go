package i18n

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"
)

type Language map[string]string

var (
	defaultLanguage = getDefaultLanguage() // default language
	mux             = sync.Mutex{}
	languages       = map[string]Language{}
)

func getDefaultLanguage() string {
	languageCode := os.Getenv("DEFAULT_LANGUAGE")
	if strings.TrimSpace(languageCode) == "" {
		languageCode = "en"
	}
	return languageCode
}

func init() {
	languagePath := os.Getenv("LANGUAGE_PATH")
	if languagePath != "" {
		values, err := readFromFile(languagePath)
		if err != nil {
			panic(err)
		}

		for key, language := range values {
			key = strings.ToLower(key)
			oldLan, ok := languages[key]
			if !ok {
				languages[key] = language
				continue
			}

			if oldLan == nil {
				oldLan = make(Language, len(language))
			}

			for lan, value := range language {
				oldLan[strings.ToLower(lan)] = value
			}
		}
	}
}

func Print() {
	str, _ := json.Marshal(languages)
	fmt.Println(string(str))
}

// SetDefaultLanguage set default language code
func SetDefaultLanguage(languageCode string) {
	mux.Lock()
	defer mux.Unlock()
	defaultLanguage = strings.ToLower(languageCode)
}

// SetLanguage set language
func SetLanguage(in map[string]Language) {
	mux.Lock()
	defer mux.Unlock()

	languages = make(map[string]Language, len(in))
	for key, lan := range in {
		newLan := make(Language, len(lan))
		// convert to lower
		for language, value := range lan {
			newLan[strings.ToLower(language)] = value
		}
		languages[strings.ToLower(key)] = newLan
	}
}

// GetWithLanguage get value by language code
// return languageCode value if key found
// return defaultLanguageCode value if languageCode not found
func GetWithLanguage(key string, opts ...Option) string {
	o := defaultOptions()
	for _, opt := range opts {
		opt(o)
	}

	// get value by languageCode
	out := getWithLanguage(key, o.languageCode)
	if out != "" {
		return out
	}

	// get value by defaultLanguageCode if languageCode not found
	if o.defaultLanguage == "" {
		return ""
	}
	return getWithLanguage(key, o.defaultLanguage)
}

// GetWithTemplateData get value by language code
// return "" if key or languageCode not found
// template data will replace {0} {1} ...
// example key: "hello {0} {1}"
// data: []string{"world", "kratos"}
func GetWithTemplateData(key string, data []string, opts ...Option) string {
	lang := GetWithLanguage(key, opts...)
	return genWithTemplate(lang, data)
}

func readFromFile(filePath string) (map[string]Language, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var out map[string]Language
	err = json.NewDecoder(file).Decode(&out)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func getWithLanguage(key, languageCode string) string {
	lan, ok := languages[strings.ToLower(key)]
	if !ok {
		return ""
	}
	return lan[strings.ToLower(languageCode)]
}

func genWithTemplate(content string, data []string) string {
	oldNews := make([]string, 0, len(data))
	for i, v := range data {
		oldNews = append(oldNews, fmt.Sprintf("{%v}", i), v)
	}
	return strings.NewReplacer(oldNews...).Replace(content)
}
