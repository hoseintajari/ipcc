package translate

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"

	"github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/language"
)

var tr *translation

type Arg struct {
	Name  string
	Value interface{}
}

// Config translation config
type Config struct {
	FilePath            string
	IsDisable           bool
	DefaultLang         string
	AcceptLangHeaderKey string
}

type translation struct {
	Config
	Bundle *i18n.Bundle
}

// Init : init translation
func Init(cnf *Config) error {
	tr = new(translation)
	tr.IsDisable = cnf.IsDisable
	tr.FilePath = cnf.FilePath
	tr.DefaultLang = cnf.DefaultLang
	tr.AcceptLangHeaderKey = cnf.AcceptLangHeaderKey
	if tr.IsDisable {
		return nil
	}

	return tr.loadTranslations()

}

func (tr *translation) loadTranslations() error {
	bundle := i18n.NewBundle(language.English)
	bundle.RegisterUnmarshalFunc("json", json.Unmarshal)

	translationFiles, err := os.ReadDir(tr.FilePath)
	if err != nil {
		return errors.New("error read translation file" + err.Error())
	}

	for _, f := range translationFiles {
		if !strings.Contains(f.Name(), "json") {
			continue
		}

		bundle.MustLoadMessageFile(tr.FilePath + f.Name())
	}

	tr.Bundle = bundle
	return nil
}

// Translate :
func Translate(c context.Context, idstr string, args ...Arg) string {
	lang, _ := c.Value(tr.AcceptLangHeaderKey).(string)
	if lang == "" {
		lang = tr.DefaultLang
	}
	return tr.Translate(lang, idstr, args...)
}

func (tr *translation) Translate(lang, idstr string, args ...Arg) string {
	if tr.IsDisable {
		return idstr
	}

	lz := i18n.NewLocalizer(tr.Bundle, lang)
	data := map[string]interface{}{}

	for _, a := range args {
		data[a.Name] = a.Value
	}

	msg, err := lz.Localize(&i18n.LocalizeConfig{
		DefaultMessage: &i18n.Message{
			ID: idstr,
		},
		TemplateData: data,
		MessageID:    idstr,
	})

	if err != nil || msg == "" {
		return idstr
	}

	return msg
}
