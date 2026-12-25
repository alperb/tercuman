package domain

import (
	"errors"
	"testing"
)

func TestOrganizationValidate(t *testing.T) {
	testCases := []struct {
		name         string
		organization Organization
		isValid      bool
	}{
		{"valid", Organization{Slug: "acme", Name: "Acme"}, true},
		{"slug with uppercase", Organization{Slug: "Acme", Name: "Acme"}, false},
		{"slug with double hyphen", Organization{Slug: "ac--me", Name: "Acme"}, false},
		{"blank name", Organization{Slug: "acme", Name: "   "}, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			err := testCase.organization.Validate()
			if testCase.isValid && err != nil {
				t.Fatalf("Validate = %v, want nil", err)
			}
			if !testCase.isValid && !errors.Is(err, ErrorValidation) {
				t.Fatalf("Validate = %v, want ErrorValidation", err)
			}
		})
	}
}

func TestProjectValidate(t *testing.T) {
	valid := Project{Slug: "web", Name: "Web", SourceLocale: "en-US", TargetLocales: []string{"de", "tr"}}
	testCases := []struct {
		name    string
		change  func(*Project)
		isValid bool
	}{
		{"valid", func(*Project) {}, true},
		{"non-canonical source locale", func(project *Project) { project.SourceLocale = "en_US" }, false},
		{"invalid target locale", func(project *Project) { project.TargetLocales = []string{"not a locale!"} }, false},
		{"target equals source", func(project *Project) { project.TargetLocales = []string{"en-US"} }, false},
		{"duplicate target", func(project *Project) { project.TargetLocales = []string{"de", "de"} }, false},
		{"invalid slug", func(project *Project) { project.Slug = "Web App" }, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			project := valid
			project.TargetLocales = append([]string(nil), valid.TargetLocales...)
			testCase.change(&project)
			err := project.Validate()
			if testCase.isValid && err != nil {
				t.Fatalf("Validate = %v, want nil", err)
			}
			if !testCase.isValid && !errors.Is(err, ErrorValidation) {
				t.Fatalf("Validate = %v, want ErrorValidation", err)
			}
		})
	}
}

func TestKeyValidate(t *testing.T) {
	zero, positive := 0, 80
	testCases := []struct {
		name    string
		key     Key
		isValid bool
	}{
		{"valid", Key{Name: "title"}, true},
		{"valid with maximum length", Key{Name: "title", MaximumLength: &positive}, true},
		{"blank name", Key{Name: " "}, false},
		{"zero maximum length", Key{Name: "title", MaximumLength: &zero}, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			err := testCase.key.Validate()
			if testCase.isValid && err != nil {
				t.Fatalf("Validate = %v, want nil", err)
			}
			if !testCase.isValid && !errors.Is(err, ErrorValidation) {
				t.Fatalf("Validate = %v, want ErrorValidation", err)
			}
		})
	}
}

func TestTranslationEnumsValidate(t *testing.T) {
	if err := TranslationStatusApproved.Validate(); err != nil {
		t.Fatalf("approved status = %v, want nil", err)
	}
	if err := TranslationStatus("done").Validate(); !errors.Is(err, ErrorValidation) {
		t.Fatalf("unknown status = %v, want ErrorValidation", err)
	}
	if err := TranslationProvenanceHuman.Validate(); err != nil {
		t.Fatalf("human provenance = %v, want nil", err)
	}
	if err := TranslationProvenance("guess").Validate(); !errors.Is(err, ErrorValidation) {
		t.Fatalf("unknown provenance = %v, want ErrorValidation", err)
	}
}
