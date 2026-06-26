package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestGetSuccess(t *testing.T) {
	req := httptest.NewRequest(
		http.MethodGet,
		"/?name=Gideon&age=20",
		nil,
	)

	rr := httptest.NewRecorder()

	UserService(rr, req)

	expected := "Hello Gideon!\nYou are 20 years old."

	if strings.TrimSpace(rr.Body.String()) != expected {
		t.Errorf("expected %q got %q", expected, strings.TrimSpace(rr.Body.String()))
	}

	if rr.Code != http.StatusOK {
		t.Errorf("expected status 200 got %d", rr.Code)
	}
}

func TestGetMissingQuery(t *testing.T) {
	req := httptest.NewRequest(
		http.MethodGet,
		"/?name=Gideon",
		nil,
	)

	rr := httptest.NewRecorder()

	UserService(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected status 400 got %d", rr.Code)
	}

	if !strings.Contains(rr.Body.String(), "missing query") {
		t.Errorf("expected body to contain %q got %q", "missing query", rr.Body.String())
	}
}

func TestPostSuccess(t *testing.T) {
	form := url.Values{}
	form.Set("username", "Gideon")
	form.Set("country", "Nigeria")

	req := httptest.NewRequest(
		http.MethodPost,
		"/",
		strings.NewReader(form.Encode()),
	)

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	rr := httptest.NewRecorder()

	UserService(rr, req)

	expected := "Welcome Gideon from Nigeria!"

	if strings.TrimSpace(rr.Body.String()) != expected {
		t.Errorf("expected %q got %q", expected, strings.TrimSpace(rr.Body.String()))
	}

	if rr.Code != http.StatusOK {
		t.Errorf("expected status 200 got %d", rr.Code)
	}
}

func TestPostMissingField(t *testing.T) {
	form := url.Values{}
	form.Set("username", "Gideon")

	req := httptest.NewRequest(
		http.MethodPost,
		"/",
		strings.NewReader(form.Encode()),
	)

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	rr := httptest.NewRecorder()

	UserService(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected status 400 got %d", rr.Code)
	}

	if !strings.Contains(rr.Body.String(), "missing form field") {
		t.Errorf("expected body to contain %q got %q", "missing form field", rr.Body.String())
	}
}

func TestPostWrongCountry(t *testing.T) {
	form := url.Values{}
	form.Set("username", "Gideon")
	form.Set("country", "Canada")

	req := httptest.NewRequest(
		http.MethodPost,
		"/",
		strings.NewReader(form.Encode()),
	)

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	rr := httptest.NewRecorder()

	UserService(rr, req)

	expected := "country not allowed"

	if strings.TrimSpace(rr.Body.String()) != expected {
		t.Errorf("expected %q got %q", expected, strings.TrimSpace(rr.Body.String()))
	}

	if rr.Code != http.StatusForbidden {
		t.Errorf("expected status 403 got %d", rr.Code)
	}
}

func TestMethodNotAllowed(t *testing.T) {
	req := httptest.NewRequest(
		http.MethodDelete,
		"/",
		nil,
	)

	rr := httptest.NewRecorder()

	UserService(rr, req)

	expected := "method not allowed"

	if !strings.Contains(rr.Body.String(), expected) {
		t.Errorf("expected body to contain %q got %q", expected, rr.Body.String())
	}

	if rr.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected status 405 got %d", rr.Code)
	}
}
