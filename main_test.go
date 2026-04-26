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

	requests := []struct {
		city  string
		count int
		want  int
	}{
		{"moscow", 0, 0},
		{"tula", 1, 1},
		{"tula", 2, 2},
		{"moscow", 100, len(cafeList["moscow"])},
		{"tula", 100, len(cafeList["tula"])},
	}

	for _, v := range requests {
		response := httptest.NewRecorder()

		request := fmt.Sprintf("/cafe?city=%s&count=%d", v.city, v.count)
		req := httptest.NewRequest("GET", request, nil)

		handler.ServeHTTP(response, req)

		require.Equal(t, http.StatusOK, response.Code)

		cafeCount := 0
		respString := strings.TrimSpace(response.Body.String())
		if strings.Compare(respString, "") != 0 {
			cafeCount = len(strings.Split(respString, ","))
		}
		assert.Equal(t, v.want, cafeCount)
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		search    string
		wantCount int
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
	}

	for _, v := range requests {
		response := httptest.NewRecorder()

		request := fmt.Sprintf("/cafe?city=moscow&search=%s", v.search)
		req := httptest.NewRequest("GET", request, nil)

		handler.ServeHTTP(response, req)

		require.Equal(t, http.StatusOK, response.Code)

		cafeCount := 0
		respString := strings.TrimSpace(response.Body.String())
		if strings.Compare(respString, "") != 0 {
			likelyCafe := strings.Split(respString, ",")
			for _, name := range likelyCafe {
				if strings.Contains(strings.ToLower(name), strings.ToLower(v.search)) {
					cafeCount++
				}
			}
		}
		assert.Equal(t, v.wantCount, cafeCount)
	}
}
