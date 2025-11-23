package main

import (
	"fmt"
	"github.com/stretchr/testify/require"
	"net/http"
	"net/http/httptest"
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
	handler := http.HandlerFunc(mainHandle)

	city := "moscow"
	total := len(cafeList[city])

	requests := []struct {
		count int
		want  int
	}{
		{0, 0},
		{1, 1},
		{2, 2},
		{100, min(total, 100)},
	}

	for _, v := range requests {
		req := httptest.NewRequest("GET",
			fmt.Sprintf("/cafe?city=%s&count=%d", city, v.count),
			nil,
		)
		resp := httptest.NewRecorder()

		handler.ServeHTTP(resp, req)

		require.Equal(t, http.StatusOK, resp.Code)

		body := strings.TrimSpace(resp.Body.String())
		if body == "" {
			require.Equal(t, 0, v.want)
			continue
		}

		parts := strings.Split(body, ",")
		if len(parts) == 1 && parts[0] == "" {
			require.Equal(t, 0, v.want)
			continue
		}

		require.Equal(t, v.want, len(parts))
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	city := "moscow"

	requests := []struct {
		search    string
		wantCount int
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
	}

	for _, v := range requests {
		req := httptest.NewRequest("GET",
			fmt.Sprintf("/cafe?city=%s&search=%s", city, v.search),
			nil,
		)
		resp := httptest.NewRecorder()

		handler.ServeHTTP(resp, req)

		require.Equal(t, http.StatusOK, resp.Code)

		body := strings.TrimSpace(resp.Body.String())
		if body == "" {
			require.Equal(t, 0, v.wantCount)
			continue
		}

		parts := strings.Split(body, ",")
		if len(parts) == 1 && parts[0] == "" {
			require.Equal(t, 0, v.wantCount)
			continue
		}

		require.Equal(t, v.wantCount, len(parts))

		needle := strings.ToLower(v.search)

		for _, cafe := range parts {
			cafeLower := strings.ToLower(cafe)
			require.Contains(t, cafeLower, needle)
		}
	}
}
