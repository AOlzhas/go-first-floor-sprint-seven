package main

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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

// ---- Проверка параметра count ----
func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	const city = "moscow"
	total := len(cafeList[city])

	requests := []struct {
		count int
		want  int
	}{
		{count: 0, want: 0},
		{count: 1, want: 1},
		{count: 2, want: 2},
		{count: 100, want: min(100, total)},
	}

	for _, tc := range requests {
		url := "/cafe?city=" + city + "&count=" + strconv.Itoa(tc.count)
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", url, nil)

		handler.ServeHTTP(response, req)

		require.Equal(t, http.StatusOK, response.Code)

		body := strings.TrimSpace(response.Body.String())
		got := countItems(body)

		assert.Equalf(t, tc.want, got, "count=%d, resp=%q", tc.count, body)
	}
}

// ---- Проверка параметра search ----
func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		search    string
		wantCount int
	}{
		{search: "фасоль", wantCount: 0},
		{search: "кофе", wantCount: 2},
		{search: "вилка", wantCount: 1},
	}

	for _, tc := range requests {
		url := "/cafe?city=moscow&search=" + tc.search
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", url, nil)

		handler.ServeHTTP(response, req)

		require.Equal(t, http.StatusOK, response.Code)

		body := strings.TrimSpace(response.Body.String())
		items := splitItems(body)

		// количество
		assert.Equalf(t, tc.wantCount, len(items), "search=%q, resp=%q", tc.search, body)

		// каждая позиция содержит подстроку (без учёта регистра)
		needle := strings.ToLower(tc.search)
		for _, name := range items {
			assert.Containsf(t, strings.ToLower(name), needle, "search=%q, name=%q", tc.search, name)
		}
	}
}

// --- Вспомогательные функции для тестов ---

func countItems(s string) int {
	if s == "" {
		return 0
	}
	return len(splitItems(s))
}

func splitItems(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	// если после Split единственный элемент — пустая строка, считаем, что элементов нет
	if len(parts) == 1 && parts[0] == "" {
		return nil
	}
	return parts
}
