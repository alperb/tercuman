package domain

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/text/language"
)

var ErrorValidation = errors.New("validation failed")

type Organization struct {
	ID        uuid.UUID `json:"id"`
	Slug      string    `json:"slug"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

type Project struct {
	ID             uuid.UUID `json:"id"`
	OrganizationID uuid.UUID `json:"organization_id"`
	Slug           string    `json:"slug"`
	Name           string    `json:"name"`
	SourceLocale   string    `json:"source_locale"`
	TargetLocales  []string  `json:"target_locales"`
	CreatedAt      time.Time `json:"created_at"`
}

type Key struct {
	ID             uuid.UUID `json:"id"`
	OrganizationID uuid.UUID `json:"organization_id"`
	ProjectID      uuid.UUID `json:"project_id"`
	Namespace      string    `json:"namespace"`
	Name           string    `json:"name"`
	Description    string    `json:"description"`
	MaximumLength  *int      `json:"maximum_length,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type TranslationStatus string

const (
	TranslationStatusMissing     TranslationStatus = "missing"
	TranslationStatusAIDraft     TranslationStatus = "ai_draft"
	TranslationStatusNeedsReview TranslationStatus = "needs_review"
	TranslationStatusApproved    TranslationStatus = "approved"
	TranslationStatusRejected    TranslationStatus = "rejected"
	TranslationStatusStale       TranslationStatus = "stale"
)

type TranslationProvenance string

const (
	TranslationProvenanceAI                 TranslationProvenance = "ai"
	TranslationProvenanceHuman              TranslationProvenance = "human"
	TranslationProvenanceTranslationMemory  TranslationProvenance = "translation_memory"
	TranslationProvenanceImport             TranslationProvenance = "import"
	TranslationProvenanceMachineTranslation TranslationProvenance = "machine_translation"
)

type Translation struct {
	ID             uuid.UUID              `json:"id"`
	OrganizationID uuid.UUID              `json:"organization_id"`
	KeyID          uuid.UUID              `json:"key_id"`
	Locale         string                 `json:"locale"`
	Status         TranslationStatus      `json:"status"`
	Value          *string                `json:"value"`
	Provenance     *TranslationProvenance `json:"provenance"`
	UpdatedAt      time.Time              `json:"updated_at"`
}

// NewID returns a UUIDv7, whose time ordering keeps primary key indexes compact.
func NewID() uuid.UUID {
	return uuid.Must(uuid.NewV7())
}

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

func ValidateSlug(slug string) error {
	if len(slug) > 100 || !slugPattern.MatchString(slug) {
		return fmt.Errorf("%w: slug %q must be lowercase letters, digits and single hyphens", ErrorValidation, slug)
	}
	return nil
}

func ValidateName(name string) error {
	if strings.TrimSpace(name) == "" || len(name) > 200 {
		return fmt.Errorf("%w: name must be 1 to 200 characters", ErrorValidation)
	}
	return nil
}

// NormalizeLocale returns the canonical BCP 47 form, so "en_us" and "en-US" are stored the same way.
func NormalizeLocale(locale string) (string, error) {
	tag, err := language.Parse(strings.ReplaceAll(locale, "_", "-"))
	if err != nil {
		return "", fmt.Errorf("%w: locale %q is not a valid BCP 47 tag", ErrorValidation, locale)
	}
	return tag.String(), nil
}
