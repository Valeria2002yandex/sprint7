package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCafeNegative(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		request string
		status  int
		message string
	}{
		{"/cafe", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=omsk", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=tula&count=na", http.StatusBadRequest, "incorrect count"},
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v.request, nil)
		handler.ServeHTTP(response, req)

		assert.Equal(t, v.status, response.Code)
		assert.Equal(t, v.message, strings.TrimSpace(response.Body.String()))
	}
}

func TestCafeWhenOk(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []string{
		"/cafe?count=2&city=moscow",
		"/cafe?city=tula",
		"/cafe?city=moscow&search=ложка",
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v, nil)

		handler.ServeHTTP(response, req)

		assert.Equal(t, http.StatusOK, response.Code)
	}
}

func TestCafeCount(t *testing.T) {

	city := "moscow"
	totalInCity := len(cafeList[city])

	want100 := totalInCity
	if want100 > 100 {
		want100 = 100
	}

	requests := []struct {
		count int
		want  int
	}{
		{count: 0, want: 0},
		{count: 1, want: 1},
		{count: 2, want: 2},
		{count: 100, want: want100},
	}
	for _, tc := range requests {
		t.Run("count_"+strconv.Itoa(tc.count), func(t *testing.T) {

			req, err := http.NewRequest("GET", "/cafe?count="+strconv.Itoa(tc.count)+"&city="+city, nil)
			if err != nil {
				t.Fatal(err)
			}

			rr := httptest.NewRecorder()

			handler := http.HandlerFunc(mainHandle)
			handler.ServeHTTP(rr, req)

			body := rr.Body.String()
			var result []string
			if body != "" {

				result = strings.Split(body, ",")
			} else {

				result = []string{}
			}

			if len(result) != tc.want {
				t.Errorf("count=%d: ожидалось %d кафе, получено %d. Тело ответа: %s",
					tc.count, tc.want, len(result), body)
			}
		})
	}
}

func TestCafeSearch(t *testing.T) {

	handler := http.HandlerFunc(mainHandle)

	city := "moscow"

	requests := []struct {
		search    string
		wantCount int
	}{
		{search: "фасоль", wantCount: 0},
		{search: "кофе", wantCount: 2},
		{search: "вилка", wantCount: 1},
	}

	for _, tc := range requests {
		tc := tc
		t.Run(fmt.Sprintf("search=%s", tc.search), func(t *testing.T) {

			u := "/cafe?city=" + url.QueryEscape(city) + "&search=" + url.QueryEscape(tc.search)

			req := httptest.NewRequest("GET", u, nil)
			rr := httptest.NewRecorder()

			handler.ServeHTTP(rr, req)

			if rr.Code != http.StatusOK {
				t.Fatalf("unexpected status code: got %d, want %d", rr.Code, http.StatusOK)
			}

			body := strings.TrimSpace(rr.Body.String())

			var result []string
			if body == "" {
				result = []string{}
			} else {
				result = strings.Split(body, ",")
			}

			if len(result) != tc.wantCount {
				t.Errorf("search=%q: ожидалось %d кафе, получено %d. Тело ответа: %q",
					tc.search, tc.wantCount, len(result), body)
			}

			searchLower := strings.ToLower(tc.search)
			for i, name := range result {
				if !strings.Contains(strings.ToLower(name), searchLower) {
					t.Errorf("search=%q: элемент %d %q не содержит %q", tc.search, i, name, tc.search)
				}
			}
		})
	}

}
