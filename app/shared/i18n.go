package shared

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/language"
)

type I18nManager struct {
	bundle *i18n.Bundle
}

type contextKey string

const (
	LocalizerKey contextKey = "localizer"
	LanguageKey  contextKey = "language"
)

// Global i18n manager instance
var GlobalI18n *I18nManager

func InitI18n() {
	bundle := i18n.NewBundle(language.English)
	bundle.RegisterUnmarshalFunc("json", json.Unmarshal)

	err := filepath.Walk("app/locales", func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() && strings.HasSuffix(path, ".json") {
			if _, err := bundle.LoadMessageFile(path); err != nil {
				log.Printf("Failed to load translation file %s: %v\n", path, err)
			}
		}
		return nil
	})

	if err != nil {
		log.Fatalf("Error walking through locales: %v", err)
	}

	GlobalI18n = &I18nManager{
		bundle: bundle,
	}
}

func (i *I18nManager) GetLocalizer(lang string) *i18n.Localizer {
	return i18n.NewLocalizer(i.bundle, lang, "en")
}

func (i *I18nManager) Translate(localizer *i18n.Localizer, messageID string, templateData map[string]interface{}) string {
	message, err := localizer.Localize(&i18n.LocalizeConfig{
		MessageID:    messageID,
		TemplateData: templateData,
	})
	if err != nil {
		return messageID // Return messageID if translation fails
	}
	return message
}

// Context helpers
func WithLocalizer(ctx context.Context, localizer *i18n.Localizer) context.Context {
	return context.WithValue(ctx, LocalizerKey, localizer)
}

func WithLanguage(ctx context.Context, lang string) context.Context {
	return context.WithValue(ctx, LanguageKey, lang)
}

func GetLocalizerFromContext(ctx context.Context) *i18n.Localizer {
	if localizer, ok := ctx.Value(LocalizerKey).(*i18n.Localizer); ok {
		return localizer
	}
	// Return default English localizer if not found
	return GlobalI18n.GetLocalizer("en")
}

func GetLanguageFromContext(ctx context.Context) string {
	if lang, ok := ctx.Value(LanguageKey).(string); ok {
		return lang
	}
	return "en" // Default to English
}

// Helper function to translate with context
func T(ctx context.Context, messageID string, templateData ...map[string]interface{}) string {
	localizer := GetLocalizerFromContext(ctx)

	var data map[string]interface{}
	if len(templateData) > 0 {
		data = templateData[0]
	}

	return GlobalI18n.Translate(localizer, messageID, data)
}

// Helper function for errors
func TranslateError(ctx context.Context, errorKey string, err error) string {
	localizer := GetLocalizerFromContext(ctx)

	message, locErr := localizer.Localize(&i18n.LocalizeConfig{
		MessageID: errorKey,
		TemplateData: map[string]interface{}{
			"Error": err.Error(),
		},
	})
	if locErr != nil {
		return fmt.Sprintf("%s: %s", errorKey, err.Error())
	}
	return message
}
