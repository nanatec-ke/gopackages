# Peleza

A Go client for the [Peleza](https://docs.peleza.com) verification platform,
covering **every** documented API route (52 endpoints as of this writing).

It wraps Peleza's two product suites:

- **Identity Hub** — government ID (8 countries), Maisha number, alien ID,
  passport, phone & phone-ID, bank account, driving license, motor-vehicle
  records, KRA PIN, selfie face-match, reverse geocoding, manual (field) KYC,
  business/KYB, and biometric (document + selfie liveness).
- **Anti-Fraud Hub** — AML / PEP / adverse-media screening, background checks
  (BGC), credit reports, credit-risk statement assessment, and academic
  digital-credential verification.

The package follows the same structure and conventions as the `Dmvic` package
in this repo: a `Config` describes environment + credentials, `NewClient`
returns a `Client` interface, OAuth tokens are cached in a `TTLCache`, and every
call returns typed request/response structs with a rich `*ClientError` on
failure.

## Layout

| File                     | Purpose                                                   |
| ------------------------ | --------------------------------------------------------- |
| `config.go`              | `Config`, `Credentials`, environments, endpoint resolution |
| `constants.go`           | API paths, country codes, scopes, statuses, response codes |
| `errors.go`              | `ClientError`, error codes, classification helpers         |
| `types.go`               | Core types: auth, envelope, gov-ID, business, AML, BGC, biometric |
| `types_identity.go`      | Maisha/alien/passport/phone/bank/DL/MVR/KRA/selfie/geocode/manual-KYC |
| `types_credit.go`        | Credit reports & credit-risk types                         |
| `types_credentials.go`   | Digital-credential types                                   |
| `client.go`              | `Client` interface, `NewClient`, auth, core plumbing, Identity/AML/BGC/biometric |
| `identity.go`            | Extra Identity/KYC operations + shared multipart builder   |
| `credit.go`              | Credit operations                                          |
| `credentials.go`         | Digital-credential operations                              |
| `validation.go`          | Client-side `Validate*` request validators                 |
| `utils.go`               | Human-readable description helpers                         |
| `peleza.lib.go`          | Generic TTL cache used for token storage                   |

## Install

```go
import peleza "github.com/nana-tec/gopackages/Peleza"
```

---

## 1. Authentication flow

Peleza uses the **OAuth 2.0 client-credentials** grant. Create a
`client_id` / `client_secret` from the [dashboard](https://verify.peleza.com)
(*Manage Credentials*). Each environment has its own keys — never mix sandbox
keys with the production host.

- Production: `https://api.peleza.com`
- Sandbox: `https://sandbox.peleza.com`

```
NewClient(config)
      │
      ▼
first API call ──► no cached token? ──► POST /api/v1/oauth/token (form-encoded)
      │                                        │
      │              ◄── access_token (cached for expires_in, ~6 min) ──┘
      ▼
Authorization: Bearer <token>  on every call
      │
      ▼
HTTP 401 ──► token refreshed once, request retried automatically
```

You normally never call `Login()` yourself — it happens lazily. But you can:

```go
client, err := peleza.NewClient(&peleza.Config{
	Environment: peleza.Sandbox,
	Credentials: peleza.Credentials{
		ClientID:     "your-client-id",
		ClientSecret: "your-client-secret",
	},
	Debug: true,
})
if err != nil {
	log.Fatal(err)
}

_ = client.Login()               // optional; otherwise lazy
tok := client.GetToken()         // current cached bearer token
ok := client.IsTokenValid()      // non-expired token cached?
v, _ := client.ValidateToken()   // GET /api/v1/oauth/validate
fmt.Println(v.Valid, v.ExpiresAt)
```

**Token request** → `POST /api/v1/oauth/token`

```
grant_type=client_credentials&client_id=...&client_secret=...
```

**Token response**

```json
{ "access_token": "eyJhbGciOi...", "token_type": "Bearer", "expires_in": 360 }
```

### Wallet balance

```go
bal, _ := client.WalletBalance() // GET /api/v1/wallet/balance
fmt.Println(string(bal.Data))
```

```json
{
  "success": true,
  "response_code": 200,
  "data": {
    "wallet_account": "WAL-00123",
    "available_balance": 15230.50,
    "currency": "KES",
    "status": "active",
    "billing_type": "prepay"
  },
  "request_id": "0e5c..."
}
```

---

## 2. Identity Hub (synchronous)

### Government ID — `POST /api/v1/id/{country}`

Countries: `ke, ao, ug, za, zm, zw, gh, ng`.

```go
id, err := client.VerifyGovernmentID(peleza.CountryKenya, &peleza.GovernmentIDRequest{
	IDNumber: "12345678",
	Consent:  true,
	Scope:    peleza.ScopeFull, // "basic" or "full"
})
```

**Request**

```json
{ "id_number": "12345678", "consent": true, "scope": "full" }
```

**Response** (data payload is country-specific; exposed as raw JSON)

```json
{
  "success": true,
  "response_code": 200,
  "country": "ke",
  "data": {
    "full_name": "JANE A DOE",
    "first_name": "JANE",
    "last_name": "DOE",
    "id_number": "12345678",
    "gender": "FEMALE",
    "date_of_birth": "1990-05-01",
    "citizenship": "KENYAN",
    "photo_url": "https://.../photo.jpg",
    "is_valid": true
  },
  "request_id": "6b1e..."
}
```

Uganda voter lookups search by name instead of id number:

```go
client.VerifyGovernmentID(peleza.CountryUganda, &peleza.GovernmentIDRequest{
	IDType:    peleza.IDTypeVoter,
	FirstName: "Jane",
	LastName:  "Doe",
	Consent:   true,
})
```

### Other Kenya ID lookups

```go
client.VerifyMaishaNumber(&peleza.SimpleIDRequest{IDNumber: "12345678", Consent: true})
client.VerifyAlienID(&peleza.SimpleIDRequest{IDNumber: "987654", Consent: true})
client.VerifyDrivingLicense(&peleza.SimpleIDRequest{IDNumber: "12345678", Consent: true})

// Passport — at least one of passport_number / id_number
client.VerifyPassport(&peleza.PassportRequest{PassportNumber: "A1234567", Consent: true})
```

### Vehicle records — `POST /api/v1/mvr/ke`

```go
mvr, _ := client.VerifyVehiclePlate(&peleza.VehiclePlateRequest{
	PlateNumber: "KSA0001A", // sandbox test plate
	Consent:     true,
})
fmt.Println(string(mvr.Data))
```

```json
{
  "success": true, "response_code": 200, "country": "ke",
  "data": {
    "reg_no": "KSA001A",
    "vehicle": { "make": "TOYOTA", "model": "AXIO", "year_of_manufacture": 2015,
                 "chassis_number": "NZE1410xxxx", "engine_number": "1NZxxxx" },
    "owner":   { "full_name": "JANE DOE", "id_number": "12345678" },
    "is_valid": true
  }
}
```

### KRA PIN

```go
client.KRAPinByID(&peleza.KRAPinByIDRequest{TaxpayerID: "12345678", Consent: true})
client.KRAPinByPin(&peleza.KRAPinByPinRequest{KRAPin: "A123456789Z", Consent: true})
```

```json
{ "success": true, "data": {
  "taxpayer_pin": "A123456789Z", "taxpayer_name": "JANE DOE",
  "taxpayer_type": "KE", "status": "Active" } }
```

### Phone / Phone-ID / Bank

```go
client.VerifyPhoneNumber(peleza.PhoneCountryKenya, &peleza.PhoneNumberRequest{
	PhoneNumber: "0712345678", Consent: true,
})

// network_code required for gh, zm, tz, et, sn, cm, bj, tg
client.VerifyPhoneNumber(peleza.PhoneCountryGhana, &peleza.PhoneNumberRequest{
	PhoneNumber: "0241234567", NetworkCode: "MTN", Consent: true,
})

// phone matched to a national id (field is national_id, not id_number)
client.VerifyPhoneID(&peleza.PhoneIDRequest{
	PhoneNumber: "0712345678", NationalID: "12345678", Consent: true,
})

banks, _ := client.ListBanks(peleza.CountryKenya) // GET /api/v1/banks/ke
client.VerifyBankAccount(&peleza.BankAccountRequest{
	AccountNumber: "0123456789",
	BankID:        banks.Data.Banks[0].ID,
	Consent:       true,
})
```

### Selfie face-match & reverse geocode (not envelope-wrapped)

```go
face, _ := client.VerifySelfiePhotoID(&peleza.SelfiePhotoIDRequest{
	SelfieImage:  "https://.../selfie.jpg", // base64 or URL
	PhotoIDImage: "https://.../id.jpg",
})
fmt.Println(face.Entity.Match, face.Entity.ConfidenceValue)

addr, _ := client.ReverseGeocode("-1.2921", "36.8219")
fmt.Println(addr.Entity.FormattedAddress)
```

### Business / KYB — `POST /api/v1/business/ke`

```go
biz, _ := client.VerifyBusiness(peleza.CountryKenya, &peleza.BusinessRequest{
	RegistrationNumber: "CPV/2019/184726H", // sandbox test value
	SearchType:         peleza.SearchTypePrivate, // pvt | bn | llp | bo
	Consent:            true,
})
fmt.Println(biz.Data.BusinessName, biz.Data.Verified)
```

```json
{
  "success": true, "country": "ke",
  "data": {
    "registration_number": "CPV/2019/184726H",
    "business_name": "ACME LTD", "status": "Registered",
    "kra_pin": "P051xxxxxX", "verified": true,
    "partners": [{ "name": "JANE DOE", "id_number": "12345678",
                   "shares": [{ "name": "ORDINARY", "shareCount": 100 }] }]
  }
}
```

### Manual (field) KYC — async

```go
countries, _ := client.ListManualKYCCountries("")            // GET /kyc/countries
sub, _ := client.SubmitManualKYC(&peleza.ManualKYCRequest{   // POST /kyc/manual
	Country: "RW",
	Type:    peleza.ManualKYCTypeNationalID,
	ID:      "85940685", // sandbox: returns complete
})
status, _ := client.GetManualKYC(sub.Data.BatchToken)        // GET /kyc/manual/{token}
fmt.Println(status.Data.Status) // in_progress | complete | unable_to_verify

services, _ := client.ListKYCServices("individual", "KE", "") // GET /kyc/services
_ = services
```

---

## 3. Biometric (asynchronous)

```
CreateBiometricInvite ──► applicant completes hosted verification
        │                               │
        └─ reference ────► GetBiometricResult(reference) (poll)
```

```go
invite, _ := client.CreateBiometricInvite(&peleza.BiometricInviteRequest{
	FirstName:   "Jane",
	LastName:    "Doe",
	RedirectURL: "https://your-app.example.com/callback", // absolute HTTPS
	Consent:     true,
	Email:       "jane@example.com",
})
// invite.Data -> { "verification": { "reference": "...", "invitation_url": "..." } }

// Embedded WebSDK flow:
sess, _ := client.CreateBiometricEmbeddedSession(&peleza.BiometricEmbeddedRequest{
	FirstName: "Jane", LastName: "Doe",
	RedirectURL: "https://your-app.example.com/callback", Consent: true,
})
tok, _ := client.MintBiometricSDKToken("reference-from-session") // backend only

res, _ := client.GetBiometricResult("reference")
fmt.Println(string(res.Data)) // status: pending|in_progress|approved|rejected|...
_ = sess
_ = tok
```

---

## 4. AML / PEP screening (asynchronous)

```
ScreenAML ──► screening_id ──► GetAMLScreenResult(screening_id) (poll)
```

```go
ack, _ := client.ScreenAML(&peleza.AMLScreenRequest{
	SubjectType: peleza.SubjectIndividual,
	Scopes:      []string{peleza.ScreenScopePEP, peleza.ScreenScopeSanctions},
	Consent:     true,
	FirstName:   "John",
	LastName:    "Smith",
	Country:     "KE",
})

result, _ := client.GetAMLScreenResult(ack.Data.ScreeningID)
if result.Data.Status == peleza.StatusCompleted {
	fmt.Println(result.Data.Summary.RiskLevel, result.Data.Summary.Disposition)
}
```

**Submit request**

```json
{
  "subject_type": "individual",
  "scopes": ["pep", "sanctions"],
  "consent": true,
  "first_name": "John", "last_name": "Smith", "country": "KE"
}
```

**Submit response**

```json
{ "success": true, "response_code": 200,
  "data": { "screening_id": "b3c7...", "status": "processing",
            "scopes": ["pep","sanctions"], "subject_type": "individual" } }
```

**Result response**

```json
{
  "success": true,
  "data": {
    "status": "completed",
    "subject": { "name": "John Smith", "search_mode": "manual", "country": "KE" },
    "summary": { "risk_level": "low", "overall_risk_score": 12,
                 "disposition": "auto_clear" },
    "pep": { "status": "clear", "match_count": 0 },
    "sanctions": { "status": "clear", "match_count": 0 },
    "completed_at": "2026-12-17T09:30:00Z"
  }
}
```

---

## 5. Background checks (asynchronous)

```
ListBGCPackages ──► SubmitBGCRequest ──► GetBGCRequest(ref) (poll)
                                              └─► GetBGCReportPDF(ref, report_id)
```

```go
pkgs, _ := client.ListBGCPackages() // GET /api/v1/bgc/packages

// Bulk submission (JSON)
sub, _ := client.SubmitBGCRequest(&peleza.BGCRequest{
	PackageType: peleza.BGCPackageTypeSystem,
	PackageID:   pkgs.Packages()[0].ID,
	EntryType:   peleza.BGCEntryBulk,
	Consent:     peleza.BGCConsent{LegalCompliance: true, CandidateNotification: true, ExpressConsent: true},
	BulkCandidates: []peleza.BGCBulkCandidate{
		{Name: "Jane Doe", Email: "jane@example.com"},
	},
})

// Individual submission (multipart with file uploads)
client.SubmitBGCRequest(&peleza.BGCRequest{
	PackageType: peleza.BGCPackageTypeSystem,
	PackageID:   pkgs.Packages()[0].ID,
	EntryType:   peleza.BGCEntryIndividual,
	Consent:     peleza.BGCConsent{LegalCompliance: true, CandidateNotification: true, ExpressConsent: true},
	Candidate:   &peleza.BGCCandidate{FullName: "Jane Doe", Email: "jane@example.com"},
	SignedConsentForm: &peleza.BGCFileUpload{FileName: "consent.pdf", Content: pdfBytes},
	Documents: map[string]peleza.BGCFileUpload{
		"id_document": {FileName: "id.jpg", Content: idBytes},
	},
})

status, _ := client.GetBGCRequest(sub.Data.ReferenceNumber)
pdf, _ := client.GetBGCReportPDF(sub.Data.ReferenceNumber, "report-id")
fmt.Println(status.Data.Status, pdf.Data.PDFReady)
```

**Submit response**

```json
{ "success": true, "response_code": 201,
  "data": { "reference_number": "REF-20261120-0001", "status": "pending",
            "entry_type": "bulk", "total_candidates": 1, "total_amount": 500,
            "currency": "KES",
            "candidates": [{ "report_id": "RPT-1", "full_name": "Jane Doe",
                             "email": "jane@example.com", "status": "pending" }] } }
```

---

## 6. Credit

### Credit reports (Kenya CIR)

```go
rep, _ := client.CreditReportIndividual(&peleza.CreditReportIndividualRequest{
	IDNumber: "12345678",
	Provider: peleza.CreditProviderCreditInfo, // or metropol
	Consent:  true,
})
fmt.Println(string(rep.Data)) // large provider-shaped report

client.CreditReportBusiness(&peleza.CreditReportBusinessRequest{
	RegistrationNumber: "CPV/2019/184726H", Consent: true,
})
```

### Credit-risk statement assessment (asynchronous)

```
ListCreditRiskBanks ──► AssessCreditRisk ──► GetCreditRiskStatus(id) (poll)
                                                   └─► GetCreditRiskResults(id)
```

```go
banks, _ := client.ListCreditRiskBanks() // GET /api/v1/credit-risk/banks

ack, _ := client.AssessCreditRisk(&peleza.CreditRiskAssessRequest{
	DocumentType:  peleza.DocumentTypeBank, // or "MPESA"
	FileName:      "statement.pdf",
	File:          statementBytes,          // PDF/CSV/XLSX/XLS, max 10 MB
	BankCode:      banks.Data.Banks[0].Code, // required for BANK
	AccountNumber: "0123456789",             // required for BANK
	Consent:       true,
})

for {
	st, _ := client.GetCreditRiskStatus(ack.Data.UniqueID)
	if st.Data.Completed || st.Data.Failed {
		break
	}
	time.Sleep(5 * time.Second)
}
res, _ := client.GetCreditRiskResults(ack.Data.UniqueID)
fmt.Println(res.Data.Scores.Score, res.Data.Scores.RiskLevel)
```

---

## 7. Digital credentials (academic, asynchronous)

```
ListCredentialCountries / ListCredentialInstitutions
        │
SearchCredentials ──► search_id ──► GetCredentialSearchStatus(id) (poll)
                                          └─► GetCredentialSearchResults(id)
GetCredentialHistory  (paged listing)
```

```go
countries, _ := client.ListCredentialCountries()
_, _ = client.ListCredentialInstitutions()

search, _ := client.SearchCredentials(&peleza.CredentialSearchRequest{
	FullName:        "Jane Doe",
	Country:         countries.Data.Countries[0].Name,
	Type:            peleza.CredentialTypeTranscript, // Transcript | Certificate | Both
	Document:        &peleza.CredentialFile{FileName: "transcript.pdf", Content: docBytes},
	ConsentDocument: &peleza.CredentialFile{FileName: "consent.pdf", Content: consentBytes},
	StudentEmail:    "jane@uni.edu", // required unless Consent is true
})

st, _ := client.GetCredentialSearchStatus(fmt.Sprint(search.Data.SearchID))
if st.Data.Status == "Complete" {
	res, _ := client.GetCredentialSearchResults(fmt.Sprint(search.Data.SearchID))
	fmt.Println(res.Data.ResultsCount)
}

hist, _ := client.GetCredentialHistory(&peleza.CredentialHistoryQuery{Page: 1, PerPage: 15})
fmt.Println(hist.Data.Pagination.Total)
```

---

## Error handling

Every method returns a `*peleza.ClientError` (as `error`) on API/transport
failure, carrying the operation, a numeric code, the HTTP status and the Peleza
`response_code`:

```go
if _, err := client.VerifyBusiness(peleza.CountryKenya, req); err != nil {
	if ce, ok := err.(*peleza.ClientError); ok {
		switch {
		case ce.IsUnauthorized():        // 401 / 403
		case ce.IsInsufficientBalance(): // 402 — top up wallet
		case ce.IsNotFound():            // 404
		case ce.IsValidationError():     // 422
		case ce.IsRateLimited():         // 429
		}
	}
}
```

Successful responses embed `BaseResponse` (`Success`, `ResponseCode`,
`Message`, `ErrorMessage`, `RequestID`); call `resp.GetError()` for a
best-effort message when `Success` is false.

---

## Complete route coverage (52 endpoints)

| Method + Path | SDK method |
| --- | --- |
| POST /api/v1/oauth/token | `Login` |
| GET /api/v1/oauth/validate | `ValidateToken` |
| GET /api/v1/wallet/balance | `WalletBalance` |
| POST /api/v1/id/{country} | `VerifyGovernmentID` |
| POST /api/v1/maisha-number | `VerifyMaishaNumber` |
| POST /api/v1/alien-id | `VerifyAlienID` |
| POST /api/v1/passport/ke | `VerifyPassport` |
| POST /api/v1/phone-number/{country} | `VerifyPhoneNumber` |
| POST /api/v1/phone-id/ke | `VerifyPhoneID` |
| POST /api/v1/bank-account/ke | `VerifyBankAccount` |
| GET /api/v1/banks/ke | `ListBanks` |
| POST /api/v1/kyc/photoid/verify | `VerifySelfiePhotoID` |
| GET /api/v1/kyc/address/reverse_geocode | `ReverseGeocode` |
| GET /api/v1/kyc/countries | `ListManualKYCCountries` |
| POST /api/v1/kyc/manual | `SubmitManualKYC` |
| GET /api/v1/kyc/manual/{token} | `GetManualKYC` |
| GET /api/v1/kyc/services | `ListKYCServices` |
| POST /api/v1/business/ke | `VerifyBusiness` |
| POST /api/v1/dl/ke | `VerifyDrivingLicense` |
| POST /api/v1/mvr/ke | `VerifyVehiclePlate` |
| POST /api/v1/kra-pin-by-id | `KRAPinByID` |
| POST /api/v1/kra-pin-by-pin | `KRAPinByPin` |
| POST /api/v1/biometric/invite | `CreateBiometricInvite` |
| POST /api/v1/biometric/embedded/sessions | `CreateBiometricEmbeddedSession` |
| POST /api/v1/biometric/embedded/{ref}/sdk-token | `MintBiometricSDKToken` |
| GET /api/v1/biometric/{reference} | `GetBiometricResult` |
| POST /api/v1/check/screen | `ScreenAML` |
| GET /api/v1/check/screen/{screening_id} | `GetAMLScreenResult` |
| GET /api/v1/bgc/packages | `ListBGCPackages` |
| POST /api/v1/bgc/requests | `SubmitBGCRequest` |
| GET /api/v1/bgc/requests/{ref} | `GetBGCRequest` |
| GET /api/v1/bgc/requests/{ref}/pdf | `GetBGCReportPDF` |
| POST /api/v1/credit-info/individual/ke | `CreditReportIndividual` |
| POST /api/v1/credit-info/business/ke | `CreditReportBusiness` |
| GET /api/v1/credit-risk/banks | `ListCreditRiskBanks` |
| POST /api/v1/credit-risk/assess | `AssessCreditRisk` |
| GET /api/v1/credit-risk/status/{id} | `GetCreditRiskStatus` |
| GET /api/v1/credit-risk/results/{id} | `GetCreditRiskResults` |
| GET /api/v1/credentials/countries | `ListCredentialCountries` |
| GET /api/v1/credentials/institutions | `ListCredentialInstitutions` |
| POST /api/v1/credentials/search | `SearchCredentials` |
| GET /api/v1/credentials/status/{id} | `GetCredentialSearchStatus` |
| GET /api/v1/credentials/results/{id} | `GetCredentialSearchResults` |
| GET /api/v1/credentials/history | `GetCredentialHistory` |

(The 8 per-country government-ID routes `id/ke … id/zm` are all served by
`VerifyGovernmentID`.)

## Notes & caveats

- Large / provider-shaped or under-documented payloads (government ID records,
  vehicle records, credit reports, biometric sessions, phone-ID, wallet) are
  exposed as `json.RawMessage` `Data` so you can decode them into your own
  types.
- Field-name quirks preserved from the docs: phone-ID uses `national_id`;
  reverse geocode uses the `reverse_geocode` path with `latitude`/`longitude`
  query params; the AML result path takes the `screening_id`.
- Non-enveloped endpoints (`VerifySelfiePhotoID`, `ReverseGeocode`) return their
  result under `Entity` rather than the common envelope.
- The OAuth token request is form-encoded (OAuth 2.0 standard for
  `client_credentials`).
- Webhooks are mentioned by the docs but no event/payload schema is published,
  so no webhook types are modelled here.
- `Config.InsecureSkipVerify` is for local testing only.

Reference: <https://docs.peleza.com>
