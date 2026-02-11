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

func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		count int
		want  int
	}{
		{0, 5},   // 0 кафе, но возвращается 5
		{1, 1},   // будет 1 кафе
		{2, 2},   // будет 2 кафе
		{100, 5}, // запрос 100 - фидбек 5
	}
	city := "moscow"

	// формирование URL запроса с параметрами count
	for _, v := range requests {
		requestURL := "/cafe?city=" + city
		if v.count > 0 {
			requestURL += "&count=" + strconv.Itoa(v.count)
		}

		// отправляем HTTP-запрос
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", requestURL, nil)
		handler.ServeHTTP(response, req)

		// проверка статуса ответа - ok
		assert.Equal(t, http.StatusOK, response.Code)

		// получаем строку с кафе и бьём на слайссс
		cafeString := strings.TrimSpace(response.Body.String())
		cafeList := strings.Split(cafeString, ",")

		//сравниваем кол-во кафе с ответами
		actualCount := len(cafeList)
		assert.Equal(t, v.want, actualCount)
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		search    string //передаваемое значение search
		wantCount int    // ожидаемое кол-во кафе в ответе
	}{
		{"фасоль", 0}, // возвращено 0 кафе
		{"кофе", 2},   // возвращается 2 кафе
		{"вилка", 1},  // возвращается 1 кафе
	}

	city := "moscow"

	for _, v := range requests {
		// Формируем URL call with search
		requestURL := "/cafe?city=" + city + "&search=" + v.search

		// отправляем HTTP-запрос
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", requestURL, nil)
		handler.ServeHTTP(response, req)

		// проверяем статус ответа
		require.Equal(t, http.StatusOK, response.Code)

		// убираем лишние пробелы и переводы строк
		cafeString := strings.TrimSpace(response.Body.String())

		// разбиваем строку с названиями кафе на слайс
		cafeList := strings.Split(cafeString, ",")

		// thx for adwice
		if cafeString == "" {
			cafeList = []string{}
		}

		// проверяем кол-во найденных кафе
		actualCount := len(cafeList)
		require.Equal(t, v.wantCount, actualCount)

		// итог
		for _, cafeName := range cafeList {
			contains := strings.Contains(strings.ToLower(cafeName), strings.ToLower(v.search))
			require.True(t, contains)
		}
	}
}
