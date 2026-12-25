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

// validateCanonicalLocale accepts only the form NormalizeLocale produces, so
// equal locales are always stored as equal strings.
func validateCanonicalLocale(locale string) error {
	normalized, err := NormalizeLocale(locale)
	if err != nil {
		return err
	}
	if normalized != locale {
		return fmt.Errorf("%w: locale %q must be in canonical form %q", ErrorValidation, locale, normalized)
	}
	return nil
}

// Value rules live here rather than in the database (ADR 0033); repositories
// call Validate before every write.

func (organization Organization) Validate() error {
	return errors.Join(ValidateSlug(organization.Slug), ValidateName(organization.Name))
}

func (project Project) Validate() error {
	problems := []error{ValidateSlug(project.Slug), ValidateName(project.Name), validateCanonicalLocale(project.SourceLocale)}
	seenLocales := map[string]bool{}
	for _, locale := range project.TargetLocales {
		problems = append(problems, validateCanonicalLocale(locale))
		if locale == project.SourceLocale {
			problems = append(problems, fmt.Errorf("%w: target locale %s is the source locale", ErrorValidation, locale))
		}
		if seenLocales[locale] {
			problems = append(problems, fmt.Errorf("%w: target locale %s is listed twice", ErrorValidation, locale))
		}
		seenLocales[locale] = true
	}
	return errors.Join(problems...)
}

func (key Key) Validate() error {
	var problems []error
	if strings.TrimSpace(key.Name) == "" || len(key.Name) > 500 {
		problems = append(problems, fmt.Errorf("%w: key name must be 1 to 500 characters", ErrorValidation))
	}
	if key.MaximumLength != nil && *key.MaximumLength <= 0 {
		problems = append(problems, fmt.Errorf("%w: maximum length must be positive", ErrorValidation))
	}
	return errors.Join(problems...)
}

func (status TranslationStatus) Validate() error {
	switch status {
	case TranslationStatusMissing, TranslationStatusAIDraft, TranslationStatusNeedsReview,
		TranslationStatusApproved, TranslationStatusRejected, TranslationStatusStale:
		return nil
	}
	return fmt.Errorf("%w: unknown translation status %q", ErrorValidation, status)
}

func (provenance TranslationProvenance) Validate() error {
	switch provenance {
	case TranslationProvenanceAI, TranslationProvenanceHuman, TranslationProvenanceTranslationMemory,
		TranslationProvenanceImport, TranslationProvenanceMachineTranslation:
		return nil
	}
	return fmt.Errorf("%w: unknown translation provenance %q", ErrorValidation, provenance)
}
