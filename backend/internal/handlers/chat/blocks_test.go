package chat_test

import (
	"fmt"
	"net/http"
	"testing"
)

func errorCode(m map[string]any) string {
	e, _ := m["error"].(map[string]any)
	c, _ := e["code"].(string)
	return c
}

func TestBlockRoutes(t *testing.T) {
	e := newEnv(t)
	sellerPath := fmt.Sprintf("/api/v1/users/%d/block", e.sellerU.ID)

	// self → 422, unknown → 404, anonymous → 401
	e.do("POST", fmt.Sprintf("/api/v1/users/%d/block", e.buyerU.ID), nil, e.buyer, http.StatusUnprocessableEntity)
	e.do("POST", "/api/v1/users/99999/block", nil, e.buyer, http.StatusNotFound)
	e.do("POST", sellerPath, nil, "", http.StatusUnauthorized)

	// block (idempotent) and list
	for i := 0; i < 2; i++ {
		m := e.do("POST", sellerPath, nil, e.buyer, http.StatusOK)
		if m["blocked"] != true || m["user_id"].(float64) != float64(e.sellerU.ID) {
			t.Fatalf("block = %v", m)
		}
	}
	m := e.do("GET", "/api/v1/users/me/blocks", nil, e.buyer, http.StatusOK)
	items := m["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("blocks = %v", m)
	}
	u := items[0].(map[string]any)
	if u["id"].(float64) != float64(e.sellerU.ID) || u["name"] == nil {
		t.Fatalf("blocked user = %v", u)
	}
	if _, leaked := u["email"]; leaked {
		t.Fatal("public user must not contain email")
	}
	if m := e.do("GET", "/api/v1/users/me/blocks", nil, e.seller, http.StatusOK); len(m["items"].([]any)) != 0 {
		t.Fatalf("seller blocks = %v", m)
	}

	// unblock (idempotent)
	for i := 0; i < 2; i++ {
		if m := e.do("DELETE", sellerPath, nil, e.buyer, http.StatusOK); m["blocked"] != false {
			t.Fatalf("unblock = %v", m)
		}
	}
	if m := e.do("GET", "/api/v1/users/me/blocks", nil, e.buyer, http.StatusOK); len(m["items"].([]any)) != 0 {
		t.Fatalf("blocks after unblock = %v", m)
	}
}

func TestBlockEffectsOnChat(t *testing.T) {
	e := newEnv(t)
	convID := e.openConversation()
	convPath := fmt.Sprintf("/api/v1/conversations/%d", convID)
	e.do("POST", convPath+"/messages", map[string]any{"text": "Bună, mai e disponibil?"}, e.buyer, http.StatusCreated)
	offer := e.do("POST", convPath+"/offers", map[string]any{"amount": 1500}, e.buyer, http.StatusCreated)

	// The seller blocks the buyer.
	e.do("POST", fmt.Sprintf("/api/v1/users/%d/block", e.buyerU.ID), nil, e.seller, http.StatusOK)

	blocked := func(method, path string, body any, token string) {
		t.Helper()
		m := e.do(method, path, body, token, http.StatusForbidden)
		if errorCode(m) != "blocked" || m["error"].(map[string]any)["message"] != "Nu poți contacta acest utilizator" {
			t.Fatalf("%s %s = %v", method, path, m)
		}
	}
	// Both directions are blocked.
	blocked("POST", "/api/v1/conversations", map[string]any{"listing_id": e.listing.ID}, e.buyer)
	blocked("POST", convPath+"/messages", map[string]any{"text": "Alo?"}, e.buyer)
	blocked("POST", convPath+"/messages", map[string]any{"text": "Nu mai vând."}, e.seller)
	blocked("POST", convPath+"/offers", map[string]any{"amount": 1600}, e.buyer)
	blocked("POST", fmt.Sprintf("/api/v1/offers/%d/counter", int(offer["id"].(float64))), map[string]any{"amount": 1900}, e.seller)

	// GET /conversations: hidden for the blocker, still visible for the blocked user.
	m := e.do("GET", "/api/v1/conversations", nil, e.seller, http.StatusOK)
	if m["total"].(float64) != 0 || len(m["items"].([]any)) != 0 || m["counts"].(map[string]any)["sell"].(float64) != 0 {
		t.Fatalf("seller list = %v", m)
	}
	m = e.do("GET", "/api/v1/conversations", nil, e.buyer, http.StatusOK)
	if m["total"].(float64) != 1 {
		t.Fatalf("buyer list = %v", m)
	}

	// GET /conversations/:id flags.
	m = e.do("GET", convPath, nil, e.seller, http.StatusOK)
	if m["is_blocked"] != true || m["blocked_by_other"] != false {
		t.Fatalf("seller view = %v / %v", m["is_blocked"], m["blocked_by_other"])
	}
	m = e.do("GET", convPath, nil, e.buyer, http.StatusOK)
	if m["is_blocked"] != false || m["blocked_by_other"] != true {
		t.Fatalf("buyer view = %v / %v", m["is_blocked"], m["blocked_by_other"])
	}

	// A third user is not affected.
	e.do("POST", "/api/v1/conversations", map[string]any{"listing_id": e.listing.ID}, e.other, http.StatusCreated)

	// Unblock restores contact.
	e.do("DELETE", fmt.Sprintf("/api/v1/users/%d/block", e.buyerU.ID), nil, e.seller, http.StatusOK)
	e.do("POST", convPath+"/messages", map[string]any{"text": "Am revenit."}, e.seller, http.StatusCreated)
	m = e.do("GET", "/api/v1/conversations", nil, e.seller, http.StatusOK)
	if m["total"].(float64) != 1 {
		t.Fatalf("seller list after unblock = %v", m)
	}
	if m := e.do("GET", convPath, nil, e.buyer, http.StatusOK); m["is_blocked"] != false || m["blocked_by_other"] != false {
		t.Fatalf("flags after unblock = %v", m)
	}
}
