package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCafeWhenOk(t *testing.T) {

	fmt.Println("Проверка положительных-верных сценариев")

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

		require.Equal(t, http.StatusOK, response.Code)
	}
}

func TestCafeNegative(t *testing.T) {

	fmt.Println("Проверка негативных сценариев")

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

		require.Equal(t, v.status, response.Code)
		assert.Equal(t, v.message, strings.TrimSpace(response.Body.String()))
	}
}

func TestCafeCount(t *testing.T) {

	fmt.Println("Тестирование различных значений count без учёта отрицательного значения")

	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		count int // передаваемое значение count
		want  int // ожидаемое количество кафе в ответе
	}{
		{0, 0},
		{1, 1},
		{2, 2},
		{100, len(cafeList["tula"])},
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/cafe", nil)
		q := req.URL.Query()
		q.Set("city", "tula")
		q.Set("count", strconv.Itoa(v.count))
		req.URL.RawQuery = q.Encode()

		handler.ServeHTTP(response, req)

		var resultCount int

		if body := strings.TrimSpace(response.Body.String()); body != "" {
			resultCount = len(strings.Split(body, ","))
		}

		require.Equal(t, http.StatusOK, response.Code)
		assert.Equal(t, v.want, resultCount)
	}
}

func TestCafeSearch(t *testing.T) {

	fmt.Println("Проверка запросов search")

	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		search    string // передаваемое значение поиска кафе
		wantCount int    // ожидаемое значение количества кафе
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
		{"сытый", 1},
	}

	for _, v := range requests {

		response := httptest.NewRecorder()
		req := httptest.NewRequest("Get", "/cafe", nil)

		q := req.URL.Query()
		q.Set("city", "moscow")
		q.Set("search", v.search)
		req.URL.RawQuery = q.Encode()

		handler.ServeHTTP(response, req)

		var resultCount int
		var wrongString []string
		if body := strings.TrimSpace(response.Body.String()); body != "" {
			cafe := strings.Split(body, ",")
			resultCount = len(cafe)
			for _, name := range cafe {
				if !strings.Contains(strings.ToLower(name), strings.ToLower(v.search)) {
					wrongString = append(wrongString, name)
				}
			}
			assert.Empty(t, wrongString, "request cafe: %s, cafe not matching: %v", v.search, wrongString)
		}
		require.Equal(t, http.StatusOK, response.Code)
		assert.Equal(t, v.wantCount, resultCount)
	}
}