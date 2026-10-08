package users_test

import (
	"net/http"
	"strconv"
	"testing"

	"sevinde/internal/testutil"
)

func TestReportUser(t *testing.T) {
	r, _ := testutil.NewTestServer(t)
	tok, _ := testutil.RegisterAndLogin(t, r, "rep1@sevinde.test")
	_, other := testutil.RegisterAndLogin(t, r, "rep2@sevinde.test")

	w := testutil.DoJSON(t, r, http.MethodPost, "/api/v1/users/"+itoa(other.ID)+"/report", map[string]any{"reason": "spam", "details": "trimite linkuri"}, tok)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	w = testutil.DoJSON(t, r, http.MethodPost, "/api/v1/users/"+itoa(other.ID)+"/report", map[string]any{"reason": "spam"}, tok)
	if w.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d", w.Code)
	}
	w = testutil.DoJSON(t, r, http.MethodPost, "/api/v1/users/"+itoa(other.ID)+"/report", map[string]any{"reason": "nope"}, tok)
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d", w.Code)
	}
}

func itoa(n uint) string { return fmtUint(n) }

func fmtUint(n uint) string { return strconv.FormatUint(uint64(n), 10) }
