package peleza

import (
	"fmt"
	"strings"
)

// Request validators. These run client-side before a call is made, mirroring
// the DMVIC package's Validate* helpers.

var supportedCountries = map[string]bool{
	CountryKenya:       true,
	CountryAngola:      true,
	CountryUganda:      true,
	CountrySouthAfrica: true,
	CountryZambia:      true,
	CountryZimbabwe:    true,
	CountryGhana:       true,
	CountryNigeria:     true,
}

// ValidateGovernmentIDRequest validates a government ID verification request.
func ValidateGovernmentIDRequest(country string, req *GovernmentIDRequest) error {
	if req == nil {
		return fmt.Errorf("request is nil")
	}
	country = strings.ToLower(strings.TrimSpace(country))
	if country == "" {
		return fmt.Errorf("country is required")
	}
	if !supportedCountries[country] {
		return fmt.Errorf("unsupported country code: %q", country)
	}
	if !req.Consent {
		return fmt.Errorf("consent must be true")
	}
	// Uganda voter lookups search by name instead of an id number.
	if country == CountryUganda && req.IDType == IDTypeVoter {
		if req.FirstName == "" || req.LastName == "" {
			return fmt.Errorf("first_name and last_name are required for Uganda voter lookups")
		}
		return nil
	}
	if req.IDNumber == "" {
		return fmt.Errorf("id_number is required")
	}
	if req.Scope != "" && req.Scope != ScopeBasic && req.Scope != ScopeFull {
		return fmt.Errorf("invalid scope %q: must be %q or %q", req.Scope, ScopeBasic, ScopeFull)
	}
	return nil
}

// ValidateBusinessRequest validates a business (KYB) verification request.
func ValidateBusinessRequest(country string, req *BusinessRequest) error {
	if req == nil {
		return fmt.Errorf("request is nil")
	}
	if strings.TrimSpace(country) == "" {
		return fmt.Errorf("country is required")
	}
	if req.RegistrationNumber == "" {
		return fmt.Errorf("registration_number is required")
	}
	switch req.SearchType {
	case SearchTypePrivate, SearchTypeBusinessName, SearchTypeLLP, SearchTypeBeneficialOwner:
	case "GENERAL", "BENEFICIAL_OWNER":
	default:
		return fmt.Errorf("invalid search_type %q: must be one of pvt, bn, llp, bo", req.SearchType)
	}
	if !req.Consent {
		return fmt.Errorf("consent must be true")
	}
	if len(req.CustomerNumber) > 255 {
		return fmt.Errorf("customer_number must be at most 255 characters")
	}
	return nil
}

// ValidateAMLScreenRequest validates an AML/PEP screening request.
func ValidateAMLScreenRequest(req *AMLScreenRequest) error {
	if req == nil {
		return fmt.Errorf("request is nil")
	}
	switch req.SubjectType {
	case SubjectIndividual, SubjectOrganisation, "entity", "organization":
	default:
		return fmt.Errorf("invalid subject_type %q: must be %q or %q", req.SubjectType, SubjectIndividual, SubjectOrganisation)
	}
	if len(req.Scopes) == 0 {
		return fmt.Errorf("at least one scope is required (pep, sanctions, adverse_media)")
	}
	for _, s := range req.Scopes {
		if s != ScreenScopePEP && s != ScreenScopeSanctions && s != ScreenScopeAdverseMedia {
			return fmt.Errorf("invalid scope %q: must be one of pep, sanctions, adverse_media", s)
		}
	}
	if !req.Consent {
		return fmt.Errorf("consent must be true")
	}
	isOrg := req.SubjectType == SubjectOrganisation || req.SubjectType == "entity" || req.SubjectType == "organization"
	if isOrg {
		if req.EntityName == "" {
			return fmt.Errorf("entity_name is required when subject_type is organisation")
		}
		return nil
	}
	// Individual: need either an id_number or both first and last name.
	if req.IDNumber == "" && (req.FirstName == "" || req.LastName == "") {
		return fmt.Errorf("provide id_number, or both first_name and last_name")
	}
	if req.Gender != "" && req.Gender != "M" && req.Gender != "F" {
		return fmt.Errorf("invalid gender %q: must be M or F", req.Gender)
	}
	if len(req.CustomerNumber) > 255 {
		return fmt.Errorf("customer_number must be at most 255 characters")
	}
	return nil
}

// ValidateBGCRequest validates a background-check submission request.
func ValidateBGCRequest(req *BGCRequest) error {
	if req == nil {
		return fmt.Errorf("request is nil")
	}
	if req.PackageType != BGCPackageTypeSystem && req.PackageType != BGCPackageTypeCustom {
		return fmt.Errorf("invalid package_type %q: must be %q or %q", req.PackageType, BGCPackageTypeSystem, BGCPackageTypeCustom)
	}
	if req.PackageID <= 0 {
		return fmt.Errorf("package_id is required")
	}
	if len(req.ClientNotes) > 5000 {
		return fmt.Errorf("client_notes must be at most 5000 characters")
	}
	switch req.EntryType {
	case BGCEntryIndividual:
		if req.Candidate == nil || req.Candidate.FullName == "" {
			return fmt.Errorf("candidate.full_name is required for individual submissions")
		}
	case BGCEntryBulk:
		if len(req.BulkCandidates) == 0 {
			return fmt.Errorf("bulk_candidates is required for bulk submissions")
		}
		if len(req.BulkCandidates) > 2000 {
			return fmt.Errorf("bulk_candidates must contain at most 2000 entries")
		}
		for i, bc := range req.BulkCandidates {
			if bc.Name == "" || bc.Email == "" {
				return fmt.Errorf("bulk_candidates[%d]: name and email are required", i)
			}
		}
	default:
		return fmt.Errorf("invalid entry_type %q: must be %q or %q", req.EntryType, BGCEntryIndividual, BGCEntryBulk)
	}
	return nil
}

// ValidateBiometricInviteRequest validates a hosted biometric invite request.
func ValidateBiometricInviteRequest(req *BiometricInviteRequest) error {
	if req == nil {
		return fmt.Errorf("request is nil")
	}
	if req.FirstName == "" || req.LastName == "" {
		return fmt.Errorf("first_name and last_name are required")
	}
	if req.RedirectURL == "" {
		return fmt.Errorf("redirect_url is required")
	}
	if !req.Consent {
		return fmt.Errorf("consent must be true")
	}
	return nil
}

// ValidateBiometricEmbeddedRequest validates an embedded biometric session request.
func ValidateBiometricEmbeddedRequest(req *BiometricEmbeddedRequest) error {
	if req == nil {
		return fmt.Errorf("request is nil")
	}
	if req.FirstName == "" || req.LastName == "" {
		return fmt.Errorf("first_name and last_name are required")
	}
	if req.RedirectURL == "" {
		return fmt.Errorf("redirect_url is required")
	}
	if !req.Consent {
		return fmt.Errorf("consent must be true")
	}
	return nil
}
