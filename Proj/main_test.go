package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func postRequest(form url.Values) (*httptest.ResponseRecorder, *http.Request) {
	req := httptest.NewRequest(
		http.MethodPost,
		"/",
		strings.NewReader(form.Encode()),
	)

	req.Header.Set(
		"Content-Type",
		"application/x-www-form-urlencoded",
	)

	w := httptest.NewRecorder()

	return w, req
}

func TestHomeGET(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()

	Home(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected %d got %d", http.StatusOK, w.Code)
	}
}

func TestSuccessfulRegistration(t *testing.T) {

	form := url.Values{}
	form.Set("name", "Gideon")
	form.Set("age", "21")
	form.Set("course", "Go")

	w, req := postRequest(form)

	Home(w, req)

	if w.Code != http.StatusSeeOther {
		t.Fatalf("expected %d got %d", http.StatusSeeOther, w.Code)
	}

	location := w.Header().Get("Location")

	if location != "/success" {
		t.Fatalf("expected /success got %s", location)
	}
}

func TestEmptyName(t *testing.T) {

	form := url.Values{}
	form.Set("name", "")
	form.Set("age", "20")
	form.Set("course", "Go")

	w, req := postRequest(form)

	Home(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatal("expected bad request")
	}
}

func TestEmptyAge(t *testing.T) {

	form := url.Values{}
	form.Set("name", "Gideon")
	form.Set("age", "")
	form.Set("course", "Go")

	w, req := postRequest(form)

	Home(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatal("expected bad request")
	}
}

func TestEmptyCourse(t *testing.T) {

	form := url.Values{}
	form.Set("name", "Gideon")
	form.Set("age", "20")
	form.Set("course", "")

	w, req := postRequest(form)

	Home(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatal("expected bad request")
	}
}

func TestInvalidAgeLetters(t *testing.T) {

	form := url.Values{}
	form.Set("name", "Gideon")
	form.Set("age", "abc")
	form.Set("course", "Go")

	w, req := postRequest(form)

	Home(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatal("expected bad request")
	}
}

func TestAgeTooSmall(t *testing.T) {

	form := url.Values{}
	form.Set("name", "Gideon")
	form.Set("age", "12")
	form.Set("course", "Go")

	w, req := postRequest(form)

	Home(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatal("expected bad request")
	}
}

func TestNegativeAge(t *testing.T) {

	form := url.Values{}
	form.Set("name", "Gideon")
	form.Set("age", "-4")
	form.Set("course", "Go")

	w, req := postRequest(form)

	Home(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatal("expected bad request")
	}
}

func TestSuccessPage(t *testing.T) {

	req := httptest.NewRequest(http.MethodGet, "/success", nil)
	w := httptest.NewRecorder()

	Success(w, req)

	if w.Code != http.StatusOK {
		t.Fatal("expected 200")
	}

	if !strings.Contains(w.Body.String(), "Registration Successful") {
		t.Fatal("missing success message")
	}
}

func TestStudentQuery(t *testing.T) {

	req := httptest.NewRequest(
		http.MethodGet,
		"/student?name=Gideon&course=Go",
		nil,
	)

	w := httptest.NewRecorder()

	Student(w, req)

	body := w.Body.String()

	if !strings.Contains(body, "Welcome Gideon") {
		t.Fatal("welcome text missing")
	}

	if !strings.Contains(body, "Go") {
		t.Fatal("course missing")
	}
}

func TestStudentMissingName(t *testing.T) {

	req := httptest.NewRequest(
		http.MethodGet,
		"/student?course=Go",
		nil,
	)

	w := httptest.NewRecorder()

	Student(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatal("expected bad request")
	}
}

func TestStudentMissingCourse(t *testing.T) {

	req := httptest.NewRequest(
		http.MethodGet,
		"/student?name=Gideon",
		nil,
	)

	w := httptest.NewRecorder()

	Student(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatal("expected bad request")
	}
}

func TestStudentNoQuery(t *testing.T) {

	req := httptest.NewRequest(
		http.MethodGet,
		"/student",
		nil,
	)

	w := httptest.NewRecorder()

	Student(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatal("expected bad request")
	}
}

func TestHomePUTMethod(t *testing.T) {

	req := httptest.NewRequest(http.MethodPut, "/", nil)
	w := httptest.NewRecorder()

	Home(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected %d got %d", http.StatusMethodNotAllowed, w.Code)
	}
}

func TestHomeDeleteMethod(t *testing.T) {

	req := httptest.NewRequest(http.MethodDelete, "/", nil)
	w := httptest.NewRecorder()

	Home(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected %d got %d", http.StatusMethodNotAllowed, w.Code)
	}
}
