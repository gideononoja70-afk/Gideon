package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestHomeGET(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()

	Home(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200 got %d", rr.Code)
	}

	body := rr.Body.String()

	if !strings.Contains(body, "Student Registration") {
		t.Error("home page should contain Student Registration")
	}

	if !strings.Contains(body, "/register") {
		t.Error("home page should contain link to /register")
	}
}

func TestRegisterGET(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/register", nil)
	rr := httptest.NewRecorder()

	Register(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200 got %d", rr.Code)
	}

	body := rr.Body.String()

	tests := []string{
		`name="name"`,
		`name="age"`,
		`name="course"`,
		"Register",
	}

	for _, tc := range tests {
		if !strings.Contains(body, tc) {
			t.Errorf("expected page to contain %q", tc)
		}
	}
}

func TestRegisterPOSTSuccess(t *testing.T) {
	form := url.Values{}
	form.Set("name", "Gideon")
	form.Set("age", "20")
	form.Set("course", "Go")

	req := httptest.NewRequest(
		http.MethodPost,
		"/register",
		strings.NewReader(form.Encode()),
	)

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	rr := httptest.NewRecorder()

	Register(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200 got %d", rr.Code)
	}

	body := rr.Body.String()

	tests := []string{
		"Registration Successful",
		"Gideon",
		"20",
		"Go",
	}

	for _, tc := range tests {
		if !strings.Contains(body, tc) {
			t.Errorf("expected page to contain %q", tc)
		}
	}
}

func TestRegisterPOSTMissingName(t *testing.T) {
	form := url.Values{}
	form.Set("age", "20")
	form.Set("course", "Go")

	req := httptest.NewRequest(
		http.MethodPost,
		"/register",
		strings.NewReader(form.Encode()),
	)

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	rr := httptest.NewRecorder()

	Register(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400 got %d", rr.Code)
	}

	if !strings.Contains(rr.Body.String(), "All fields are required") {
		t.Error("wrong error message")
	}
}

func TestRegisterPOSTMissingAge(t *testing.T) {
	form := url.Values{}
	form.Set("name", "Gideon")
	form.Set("course", "Go")

	req := httptest.NewRequest(
		http.MethodPost,
		"/register",
		strings.NewReader(form.Encode()),
	)

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	rr := httptest.NewRecorder()

	Register(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400 got %d", rr.Code)
	}
}

func TestRegisterPOSTMissingCourse(t *testing.T) {
	form := url.Values{}
	form.Set("name", "Gideon")
	form.Set("age", "20")

	req := httptest.NewRequest(
		http.MethodPost,
		"/register",
		strings.NewReader(form.Encode()),
	)

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	rr := httptest.NewRecorder()

	Register(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400 got %d", rr.Code)
	}
}

func TestHomeWrongMethod(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", nil)
	rr := httptest.NewRecorder()

	Home(rr, req)

	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected status 405 got %d", rr.Code)
	}
}

func TestRegisterWrongMethod(t *testing.T) {
	req := httptest.NewRequest(http.MethodDelete, "/register", nil)
	rr := httptest.NewRecorder()

	Register(rr, req)

	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected status 405 got %d", rr.Code)
	}
}
