package peleza

import (
	"encoding/json"
	"testing"
)

// Endpoint integration tests against the Peleza sandbox.
//
// Catalog GETs below are not billed and run with sandbox credentials present.
// Tests that consume wallet balance are gated behind PELEZA_RUN_BILLED=1.
//
//	go test ./Peleza/ -run TestSandbox -v                     # connectivity + catalogs
//	PELEZA_RUN_BILLED=1 go test ./Peleza/ -run TestSandbox -v  # everything

// apiResponded reports whether err represents a real API response (the server
// answered and the SDK parsed it) as opposed to an SDK/transport fault. A nil
// error, or a *ClientError that carries an HTTP status, both mean the SDK did
// its job; an internal error (bad marshal/unmarshal/transport) is a failure.
func apiResponded(t *testing.T, op string, err error) {
	t.Helper()
	if err == nil {
		return
	}
	ce, ok := err.(*ClientError)
	if !ok {
		t.Fatalf("%s: unexpected non-ClientError: %v", op, err)
	}
	if ce.Type == InternalError {
		t.Fatalf("%s: SDK internal error (marshal/parse/transport): %v", op, err)
	}
	if ce.HTTPStatus == 0 {
		t.Fatalf("%s: external error without HTTP status (transport failure): %v", op, err)
	}
	t.Logf("%s: API responded HTTP %d: %s", op, ce.HTTPStatus, ce.Message)
}

// ---- Non-billed catalog GETs ----

func TestSandboxCatalogs(t *testing.T) {
	c := newSandboxClient(t)

	t.Run("ListBanks", func(t *testing.T) {
		r, err := c.ListBanks(CountryKenya)
		apiResponded(t, "ListBanks", err)
		if err == nil {
			n := 0
			if r.Data != nil {
				n = len(r.Data.Banks)
			}
			t.Logf("banks=%d (first=%+v)", n, firstBank(r))
		}
	})

	t.Run("ListManualKYCCountries", func(t *testing.T) {
		r, err := c.ListManualKYCCountries("")
		apiResponded(t, "ListManualKYCCountries", err)
		if err == nil && r.Data != nil {
			t.Logf("countries=%d", len(r.Data.Countries))
		}
	})

	t.Run("ListKYCServices", func(t *testing.T) {
		r, err := c.ListKYCServices("", "", "")
		apiResponded(t, "ListKYCServices", err)
		if err == nil && r.Data != nil {
			t.Logf("services=%d (first=%+v)", len(r.Data.Services), firstService(r))
		}
	})

	t.Run("ListBGCPackages", func(t *testing.T) {
		r, err := c.ListBGCPackages()
		apiResponded(t, "ListBGCPackages", err)
		if err == nil {
			t.Logf("packages=%d", len(r.Packages()))
			for _, p := range r.Packages() {
				t.Logf("  pkg id=%d name=%q price=%.0f %s checks=%d", p.ID, p.Name, p.Price, p.Currency, len(p.Checks))
			}
		}
	})

	t.Run("ListCreditRiskBanks", func(t *testing.T) {
		r, err := c.ListCreditRiskBanks()
		apiResponded(t, "ListCreditRiskBanks", err)
		if err == nil && r.Data != nil {
			t.Logf("credit-risk banks=%d", len(r.Data.Banks))
		}
	})

	t.Run("ListCredentialCountries", func(t *testing.T) {
		r, err := c.ListCredentialCountries()
		apiResponded(t, "ListCredentialCountries", err)
		if err == nil && r.Data != nil {
			t.Logf("credential countries=%d", len(r.Data.Countries))
		}
	})

	t.Run("ListCredentialInstitutions", func(t *testing.T) {
		r, err := c.ListCredentialInstitutions()
		apiResponded(t, "ListCredentialInstitutions", err)
		if err == nil && r.Data != nil {
			t.Logf("credential institutions=%d", len(r.Data.Institutions))
		}
	})

	t.Run("GetCredentialHistory", func(t *testing.T) {
		r, err := c.GetCredentialHistory(&CredentialHistoryQuery{Page: 1, PerPage: 5})
		apiResponded(t, "GetCredentialHistory", err)
		if err == nil && r.Data != nil && r.Data.Pagination != nil {
			t.Logf("history total=%d", r.Data.Pagination.Total)
		}
	})
}

// ---- Billed endpoints (documented sandbox values) ----

func TestSandboxBusiness(t *testing.T) {
	billedAllowed(t)
	c := newSandboxClient(t)

	// Sandbox test registration numbers from the Peleza docs.
	cases := []struct {
		reg, search string
	}{
		{"CPV/2019/184726H", SearchTypePrivate},
		{"BN/2019/847261K", SearchTypeBusinessName},
		{"LLP/2020/084726L", SearchTypeLLP},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.search+"_"+tc.reg, func(t *testing.T) {
			r, err := c.VerifyBusiness(CountryKenya, &BusinessRequest{
				RegistrationNumber: tc.reg,
				SearchType:         tc.search,
				Consent:            true,
			})
			apiResponded(t, "VerifyBusiness", err)
			if err == nil && r.Data != nil {
				t.Logf("reg=%s name=%q status=%q verified=%v partners=%d",
					r.Data.RegistrationNumber, r.Data.BusinessName, r.Data.Status,
					r.Data.Verified.Bool(), len(r.Data.Partners))
			}
		})
	}
}

func TestSandboxVehiclePlate(t *testing.T) {
	billedAllowed(t)
	c := newSandboxClient(t)
	for _, plate := range []string{"KSA0001A", "KSA0002B"} {
		plate := plate
		t.Run(plate, func(t *testing.T) {
			r, err := c.VerifyVehiclePlate(&VehiclePlateRequest{PlateNumber: plate, Consent: true})
			apiResponded(t, "VerifyVehiclePlate", err)
			if err == nil {
				t.Logf("plate=%s data=%s", plate, truncate(r.Data, 300))
			}
		})
	}
}

func TestSandboxAMLScreen(t *testing.T) {
	billedAllowed(t)
	c := newSandboxClient(t)

	ack, err := c.ScreenAML(&AMLScreenRequest{
		SubjectType: SubjectIndividual,
		Scopes:      []string{ScreenScopeSanctions, ScreenScopePEP},
		Consent:     true,
		FirstName:   "John",
		LastName:    "Smith",
		Country:     "KE",
	})
	apiResponded(t, "ScreenAML", err)
	if err != nil || ack.Data == nil {
		return
	}
	t.Logf("screening_id=%s status=%s", ack.Data.ScreeningID, ack.Data.Status)

	res, err := c.GetAMLScreenResult(ack.Data.ScreeningID)
	apiResponded(t, "GetAMLScreenResult", err)
	if err == nil && res.Data != nil {
		t.Logf("result status=%s summary=%+v", res.Data.Status, res.Data.Summary)
	}
}

func TestSandboxManualKYC(t *testing.T) {
	billedAllowed(t)
	c := newSandboxClient(t)

	// Sandbox: RW 85940685 completes.
	sub, err := c.SubmitManualKYC(&ManualKYCRequest{
		Country: "RW",
		Type:    ManualKYCTypeNationalID,
		ID:      "85940685",
	})
	apiResponded(t, "SubmitManualKYC", err)
	if err != nil || sub.Data == nil {
		return
	}
	t.Logf("batch_token=%s status=%s", sub.Data.BatchToken, sub.Data.Status)

	st, err := c.GetManualKYC(sub.Data.BatchToken)
	apiResponded(t, "GetManualKYC", err)
	if err == nil && st.Data != nil {
		t.Logf("status=%s result=%s", st.Data.Status, truncate(st.Data.VerificationResult, 300))
	}
}

func TestSandboxGovernmentID(t *testing.T) {
	billedAllowed(t)
	c := newSandboxClient(t)
	// We have no documented sandbox ID number, so this asserts the SDK handles
	// whatever the API returns (success or a well-formed error).
	r, err := c.VerifyGovernmentID(CountryKenya, &GovernmentIDRequest{
		IDNumber: "12345678",
		Consent:  true,
		Scope:    ScopeBasic,
	})
	apiResponded(t, "VerifyGovernmentID", err)
	if err == nil {
		t.Logf("gov-id success=%v data=%s", r.Success, truncate(r.Data, 300))
	}
}

// ---- helpers ----

func truncate(raw json.RawMessage, n int) string {
	s := string(raw)
	if len(s) > n {
		return s[:n] + "…"
	}
	return s
}

func firstBank(r *BanksResponse) interface{} {
	if r.Data != nil && len(r.Data.Banks) > 0 {
		return r.Data.Banks[0]
	}
	return nil
}

func firstService(r *KYCServicesResponse) interface{} {
	if r.Data != nil && len(r.Data.Services) > 0 {
		return r.Data.Services[0].Title
	}
	return nil
}
