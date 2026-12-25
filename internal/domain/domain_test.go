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
