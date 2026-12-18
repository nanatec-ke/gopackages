package peleza

// Constants for API paths, country codes, screening scopes, subject types,
// search types and status values used by the Peleza API.

// API endpoint paths (relative to the environment base URL).
const (
	PathOAuthToken        = "/api/v1/oauth/token"
	PathOAuthValidate     = "/api/v1/oauth/validate"
	PathWalletBalance     = "/api/v1/wallet/balance"
	PathGovernmentID      = "/api/v1/id/"       // + {country}
	PathBusiness          = "/api/v1/business/" // + {country}
	PathAMLScreen         = "/api/v1/check/screen"
	PathBGCPackages       = "/api/v1/bgc/packages"
	PathBGCRequests       = "/api/v1/bgc/requests"
	PathBiometricInvite   = "/api/v1/biometric/invite"
	PathBiometricEmbed    = "/api/v1/biometric/embedded/sessions"
	PathBiometric         = "/api/v1/biometric/"          // + {reference}
	PathBiometricSDKToken = "/api/v1/biometric/embedded/" // + {reference}/sdk-token

	// Identity / KYC lookups.
	PathMaishaNumber   = "/api/v1/maisha-number"
	PathAlienID        = "/api/v1/alien-id"
	PathPassport       = "/api/v1/passport/"     // + {country}
	PathPhoneNumber    = "/api/v1/phone-number/" // + {country}
	PathPhoneID        = "/api/v1/phone-id/"     // + {country}
	PathBankAccount    = "/api/v1/bank-account/" // + {country}
	PathBanks          = "/api/v1/banks/"        // + {country}
	PathDrivingLicense = "/api/v1/dl/"           // + {country}
	PathVehiclePlate   = "/api/v1/mvr/"          // + {country}
	PathKRAPinByID     = "/api/v1/kra-pin-by-id"
	PathKRAPinByPin    = "/api/v1/kra-pin-by-pin"
	PathSelfiePhotoID  = "/api/v1/kyc/photoid/verify"
	PathReverseGeocode = "/api/v1/kyc/address/reverse_geocode"
	PathKYCCountries   = "/api/v1/kyc/countries"
	PathManualKYC      = "/api/v1/kyc/manual" // + /{token} for status
	PathKYCServices    = "/api/v1/kyc/services"

	// Credit.
	PathCreditInfoIndividual = "/api/v1/credit-info/individual/" // + {country}
	PathCreditInfoBusiness   = "/api/v1/credit-info/business/"   // + {country}
	PathCreditRiskBanks      = "/api/v1/credit-risk/banks"
	PathCreditRiskAssess     = "/api/v1/credit-risk/assess"
	PathCreditRiskStatus     = "/api/v1/credit-risk/status/"  // + {unique_id}
	PathCreditRiskResults    = "/api/v1/credit-risk/results/" // + {unique_id}

	// Digital credentials (academic).
	PathCredentialCountries    = "/api/v1/credentials/countries"
	PathCredentialInstitutions = "/api/v1/credentials/institutions"
	PathCredentialSearch       = "/api/v1/credentials/search"
	PathCredentialStatus       = "/api/v1/credentials/status/"  // + {searchId}
	PathCredentialResults      = "/api/v1/credentials/results/" // + {searchId}
	PathCredentialHistory      = "/api/v1/credentials/history"
)

// Country codes supported by the government ID verification endpoint.
const (
	CountryKenya       = "ke"
	CountryAngola      = "ao"
	CountryUganda      = "ug"
	CountrySouthAfrica = "za"
	CountryZambia      = "zm"
	CountryZimbabwe    = "zw"
	CountryGhana       = "gh"
	CountryNigeria     = "ng"
)

// Government ID scopes. "basic" returns core demographics; "full" returns the
// full record including media URLs when available.
const (
	ScopeBasic = "basic"
	ScopeFull  = "full"
)

// Government ID type variants (country specific).
const (
	IDTypeNIN        = "nin"         // Uganda default / Nigeria
	IDTypeVoter      = "voter"       // Uganda / Ghana voter ID
	IDTypeNINAdvance = "nin_advance" // Nigeria advanced NIN lookup
)

// AML/PEP screening subject types.
const (
	SubjectIndividual   = "individual"
	SubjectOrganisation = "organisation"
)

// AML/PEP screening scopes.
const (
	ScreenScopePEP          = "pep"
	ScreenScopeSanctions    = "sanctions"
	ScreenScopeAdverseMedia = "adverse_media"
)

// AML dispositions returned in the screening summary.
const (
	DispositionAutoClear     = "auto_clear"
	DispositionPendingReview = "pending_review"
)

// Business (KYB) search types.
const (
	SearchTypePrivate         = "pvt" // Private company
	SearchTypeBusinessName    = "bn"  // Business name
	SearchTypeLLP             = "llp" // Limited liability partnership
	SearchTypeBeneficialOwner = "bo"  // Beneficial owner
)

// Background check package types and entry types.
const (
	BGCPackageTypeSystem = "system"
	BGCPackageTypeCustom = "custom"

	BGCEntryIndividual = "individual"
	BGCEntryBulk       = "bulk"

	// BGC candidate/provider roles.
	BGCProviderClient    = "client"
	BGCProviderCandidate = "candidate"
)

// Status values used across async flows (screening, background checks, biometric).
const (
	StatusProcessing = "processing"
	StatusPending    = "pending"
	StatusInterim    = "interim"
	StatusCompleted  = "completed"
	StatusFailed     = "failed"
	StatusStopped    = "stopped"

	// Background-check per-candidate result statuses.
	StatusClear   = "clear"
	StatusWarning = "warning"
	StatusAlert   = "alert"
)

// Peleza HTTP/response codes documented across the API.
const (
	ResponseCodeOK                  = 200
	ResponseCodeCreated             = 201
	ResponseCodeBadRequest          = 400
	ResponseCodeUnauthorized        = 401
	ResponseCodeInsufficientBalance = 402
	ResponseCodeForbidden           = 403
	ResponseCodeNotFound            = 404
	ResponseCodeValidation          = 422
	ResponseCodeRateLimited         = 429
	ResponseCodeServerError         = 500
	ResponseCodeServiceUnavailable  = 503
)

// Phone-number verification supported country codes.
const (
	PhoneCountryKenya    = "ke"
	PhoneCountryNigeria  = "ng"
	PhoneCountryUganda   = "ug"
	PhoneCountryGhana    = "gh"
	PhoneCountryZambia   = "zm"
	PhoneCountryTanzania = "tz"
	PhoneCountryEthiopia = "et"
	PhoneCountrySenegal  = "sn"
	PhoneCountryCameroon = "cm"
	PhoneCountryBenin    = "bj"
	PhoneCountryTogo     = "tg"
)

// Manual (field) KYC verification.
const (
	ManualKYCTypeNationalID = "national_id"

	ManualStatusInProgress = "in_progress"
	ManualStatusComplete   = "complete"
	ManualStatusUnable     = "unable_to_verify"
)

// Credit report providers.
const (
	CreditProviderCreditInfo = "creditinfo"
	CreditProviderMetropol   = "metropol"
)

// Credit-risk statement document types.
const (
	DocumentTypeMPESA = "MPESA"
	DocumentTypeBank  = "BANK"
)

// KRA taxpayer types.
const (
	TaxpayerTypeKE    = "KE"
	TaxpayerTypeNKE   = "NKE"
	TaxpayerTypeNKENR = "NKENR"
	TaxpayerTypeCOMP  = "COMP"
)

// Digital credential document types.
const (
	CredentialTypeTranscript  = "Transcript"
	CredentialTypeCertificate = "Certificate"
	CredentialTypeBoth        = "Both"
)

// tokenKey is the cache key under which the OAuth access token is stored.
const tokenKey = "peleza_access_token"
