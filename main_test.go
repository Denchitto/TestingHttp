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
	handler := http.HandlerFunc(mainHandle)
	//var handler http.HandlerFunc = mainHandle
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
		fmt.Println(response.Body.String())
	}
}

func TestCafeWhenNotOk(t *testing.T) {
	requests := []struct {
		request string
		status  int
		message string
	}{
		{"/cafe", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=omsk", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=tula&count=na", http.StatusBadRequest, "incorrect count"},
	}
	var handler http.HandlerFunc = mainHandle
	for _, v := range requests {
		res := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v.request, nil)
		handler.ServeHTTP(res, req)
		assert.Equal(t, v.status, res.Code)
		assert.Equal(t, v.message, strings.TrimSpace(res.Body.String()))
	}
}

func TestCafeCount(t *testing.T) {
	for city := range cafeList {
		requests := []struct {
			count int
			want  int
		}{
			{0, 0},
			{1, 1},
			{2, 2},
			{100, min(100, len(cafeList[city]))},
		}
		var handler http.HandlerFunc = mainHandle
		for _, request := range requests {
			res := httptest.NewRecorder()
			req := httptest.NewRequest("GET", "/cafe?city="+city+"&count="+strconv.Itoa(request.count), nil)
			handler.ServeHTTP(res, req)

			require.Equal(t, http.StatusOK, res.Code, res.Body.String())

			data := res.Body.String()
			count := 0
			if data != "" {
				slice := strings.Split(data, ",")
				count = len(slice)
			}
			assert.Equal(t, request.want, count)
		}
	}
}

func TestCafeSearch(t *testing.T) {
	requests := []struct {
		search    string
		wantCount int
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
	}

	var handler http.HandlerFunc = mainHandle
	for _, request := range requests {
		res := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/cafe?city=moscow&search="+request.search, nil)
		handler.ServeHTTP(res, req)

		require.Equal(t, http.StatusOK, res.Code, res.Body.String())

		data := res.Body.String()
		count := 0

		if data != "" {
			slice := strings.Split(data, ",")
			for _, v := range slice {
				if strings.Contains(strings.ToLower(v), strings.ToLower(request.search)) {
					count++
				}
			}
		}
		assert.Equal(t, request.wantCount, count)
	}
}
