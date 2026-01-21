package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCafeWhenOk(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []string{
		"/cafe?count=2&city=moscow",
		"/cafe?city=tula",
		"/cafe?city=moscow&search=ложка",
	}
	for _, url := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", url, nil)

		handler.ServeHTTP(response, req)

		require.Equal(t, http.StatusOK, response.Code)

	}
}

// TestCafeNegative - проверка негативных сценариев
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

	for _, tc := range requests {
		t.Run(tc.request, func(t *testing.T) {
			response := httptest.NewRecorder()
			req := httptest.NewRequest("GET", tc.request, nil)

			handler.ServeHTTP(response, req)

			assert.Equal(t, tc.status, response.Code)
			assert.Equal(t, tc.message, strings.TrimSpace(response.Body.String()))
		})
	}
}

// TestCafeCount — проверка параметра count
func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
	city := "moscow"
	totalCafes := len(cafeList[city])

	tests := []struct {
		count int
		want  int
	}{
		{count: 0, want: 0},
		{count: 1, want: 1},
		{count: 2, want: 2},
		{count: 100, want: totalCafes},
	}

	for _, tc := range tests {
		t.Run(fmt.Sprintf("count=%d", tc.count), func(t *testing.T) {
			url := fmt.Sprintf("/cafe?city=%s&count=%d", city, tc.count)
			response := httptest.NewRecorder()
			req := httptest.NewRequest("GET", url, nil)

			handler.ServeHTTP(response, req)

			require.Equal(t, http.StatusOK, response.Code)

			body := strings.TrimSpace(response.Body.String())
			var cafes []string
			if body != "" {
				parts := strings.Split(body, ",")
				for _, part := range parts {
					trimmed := strings.TrimSpace(part)
					if trimmed != "" { // на случай пустых элементов
						cafes = append(cafes, trimmed)
					}
				}

			}

			assert.Len(t, cafes, tc.want)

			// Проверяем, что все возвращённые кафе есть в исходном списке
			for _, cafe := range cafes {
				assert.Contains(t, cafeList[city], cafe,
					"Returned cafe not in original cafeList")
			}
		})
	}
}

// TestCafeSearch — проверка параметра search (без учёта регистра)
func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
	city := "moscow"

	tests := []struct {
		search    string
		wantCount int
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
	}

	for _, tc := range tests {
		t.Run(fmt.Sprintf("search=%s", tc.search), func(t *testing.T) {
			url := fmt.Sprintf("/cafe?city=%s&search=%s", city, tc.search)
			response := httptest.NewRecorder()
			req := httptest.NewRequest("GET", url, nil)

			handler.ServeHTTP(response, req)

			require.Equal(t, http.StatusOK, response.Code)

			body := strings.TrimSpace(response.Body.String())
			var cafes []string
			if body != "" {
				parts := strings.Split(body, ",")
				for _, part := range parts {
					trimmed := strings.TrimSpace(part)
					if trimmed != "" { // на случай пустых элементов
						cafes = append(cafes, trimmed)
					}
				}

			}

			assert.Len(t, cafes, tc.wantCount)

			searchLower := strings.ToLower(tc.search)
			for _, cafe := range cafes {
				// Проверка: на регистр
				assert.True(t, strings.Contains(strings.ToLower(cafe), searchLower),
					"Cafe %q does not contain search term %q", cafe, tc.search)

				// Проверка: кафе есть в исходном списке
				assert.Contains(t, cafeList[city], cafe,
					"Returned cafe not in original cafeList")
			}
		})
	}
}
