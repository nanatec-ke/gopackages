package peleza

// Digital credentials (academic) request and response types.

// CredentialCountry is a credential-search country.
type CredentialCountry struct {
	Name string `json:"name"`
}

// CredentialCountriesData lists supported countries.
type CredentialCountriesData struct {
	Countries []CredentialCountry `json:"countries"`
}

// CredentialCountriesResponse is returned by ListCredentialCountries.
type CredentialCountriesResponse struct {
	BaseResponse
	Data *CredentialCountriesData `json:"data,omitempty"`
}

// CredentialInstitution is a credential-issuing institution.
type CredentialInstitution struct {
	Name    string `json:"name"`
	Country string `json:"country"`
}

// CredentialInstitutionsData lists institutions.
type CredentialInstitutionsData struct {
	Institutions []CredentialInstitution `json:"institutions"`
}

// CredentialInstitutionsResponse is returned by ListCredentialInstitutions.
type CredentialInstitutionsResponse struct {
	BaseResponse
	Data *CredentialInstitutionsData `json:"data,omitempty"`
}

// CredentialSearchRequest describes an academic credential search submission
// (multipart/form-data). Document/ConsentDocument/Certificate carry raw file
// bytes.
type CredentialSearchRequest struct {
	FullName           string          // required, first and last name at least
	Country            string          // required, a name from ListCredentialCountries
	Type               string          // required: Transcript | Certificate | Both
	Document           *CredentialFile // required; PDF/JPG/PNG, max 10 MB
	ConsentDocument    *CredentialFile // required; signed consent, PDF/JPG/PNG, max 10 MB
	Certificate        *CredentialFile // required when Type is Both
	StudentEmail       string          // required unless Consent is true
	Institution        string          // optional
	RegistrationNumber string          // optional
	Course             string          // optional
	GraduationYear     int             // optional, 1900..current
	Consent            bool            // optional; false/omitted => Pending Consent
	StudentPaysConsent bool            // optional; live only
	CustomerNumber     string          // optional, max 255
}

// CredentialFile is an uploaded credential file.
type CredentialFile struct {
	FileName string
	Content  []byte
}

// CredentialSearchData is the acknowledgement of a credential search.
type CredentialSearchData struct {
	SearchID    int    `json:"search_id"`
	Status      string `json:"status"` // Complete | Processing | Pending Consent
	Message     string `json:"message,omitempty"`
	WaitingTime int    `json:"waiting_time,omitempty"` // days
}

// CredentialSearchResponse is returned by SearchCredentials.
type CredentialSearchResponse struct {
	BaseResponse
	Data *CredentialSearchData `json:"data,omitempty"`
}

// CredentialSearchStatusResponse is returned by GetCredentialSearchStatus.
type CredentialSearchStatusResponse struct {
	BaseResponse
	Data *CredentialSearchData `json:"data,omitempty"`
}

// CredentialResult is a single matched credential record.
type CredentialResult struct {
	Student struct {
		FirstName     string `json:"first_name"`
		MiddleName    string `json:"middle_name"`
		LastName      string `json:"last_name"`
		FullName      string `json:"full_name"`
		StudentNumber string `json:"student_number"`
	} `json:"student"`
	Issuer struct {
		Name    string `json:"name"`
		Country string `json:"country"`
		Type    string `json:"type"`
	} `json:"issuer"`
	Programs []struct {
		Name  string `json:"name"`
		Code  string `json:"code"`
		Level string `json:"level"`
	} `json:"programs"`
	AcademicInfo struct {
		CertificateType string `json:"certificate_type"`
		GraduationDate  string `json:"graduation_date"`
		GPA             string `json:"gpa"`
		ClassOfDegree   string `json:"class_of_degree"`
		Status          string `json:"status"`
	} `json:"academic_info"`
	VerificationStatus struct {
		Verified           FlexBool `json:"verified"`
		VerificationMethod string   `json:"verification_method"`
	} `json:"verification_status"`
}

// CredentialResultsData is the result set of a credential search.
type CredentialResultsData struct {
	SearchID     int                `json:"search_id"`
	Status       string             `json:"status"`
	ResultsCount int                `json:"results_count"`
	Results      []CredentialResult `json:"results,omitempty"`
}

// CredentialResultsResponse is returned by GetCredentialSearchResults.
type CredentialResultsResponse struct {
	BaseResponse
	Data *CredentialResultsData `json:"data,omitempty"`
}

// CredentialHistoryQuery holds optional filters for GetCredentialHistory.
type CredentialHistoryQuery struct {
	Page      int    // default 1
	PerPage   int    // 1-100, default 15
	Status    string // e.g. Complete, Pending Consent
	CountryID int    // optional
	Q         string // optional free-text
}

// CredentialHistoryItem is a single history entry.
type CredentialHistoryItem struct {
	SearchID    int    `json:"search_id"`
	Reference   string `json:"reference"`
	Status      string `json:"status"`
	SearchType  string `json:"search_type"`
	Country     string `json:"country"`
	StudentName string `json:"student_name"`
	Institution string `json:"institution"`
	RequestedAt string `json:"requested_at"`
}

// CredentialPagination is the pagination envelope for history listings.
type CredentialPagination struct {
	CurrentPage int  `json:"current_page"`
	LastPage    int  `json:"last_page"`
	PerPage     int  `json:"per_page"`
	Total       int  `json:"total"`
	From        int  `json:"from"`
	To          int  `json:"to"`
	HasMore     bool `json:"has_more"`
}

// CredentialHistoryData is the paged history result.
type CredentialHistoryData struct {
	Searches   []CredentialHistoryItem `json:"searches"`
	Pagination *CredentialPagination   `json:"pagination,omitempty"`
}

// CredentialHistoryResponse is returned by GetCredentialHistory.
type CredentialHistoryResponse struct {
	BaseResponse
	Data *CredentialHistoryData `json:"data,omitempty"`
}
