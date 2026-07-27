package http_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	infrathttp "orders-api/internal/infrastructure/http"

	"github.com/stretchr/testify/assert"
)

func TestCheckUser_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/users/1", r.URL.Path)
		assert.Equal(t, "secreto-interno-entre-gateway-y-microservicios", r.Header.Get("X-Gateway-Secret"))
		json.NewEncoder(w).Encode(map[string]interface{}{"id": 1, "email": "test@test.com"})
	}))
	defer server.Close()

	client := infrathttp.NewHttpClient(server.URL, server.URL, server.URL)
	exists, email, err := client.CheckUser(1)

	assert.NoError(t, err)
	assert.True(t, exists)
	assert.Equal(t, "test@test.com", email)
}

func TestCheckUser_Error(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := infrathttp.NewHttpClient(server.URL, server.URL, server.URL)
	exists, email, err := client.CheckUser(1)

	assert.Error(t, err)
	assert.False(t, exists)
	assert.Empty(t, email)
}

func TestDeductStock_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			json.NewEncoder(w).Encode(map[string]interface{}{"price": 25.0})
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := infrathttp.NewHttpClient(server.URL, server.URL, server.URL)
	total, err := client.DeductStock(10, 2)

	assert.NoError(t, err)
	assert.Equal(t, 50.0, total)
}

func TestDeductStock_NotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	client := infrathttp.NewHttpClient(server.URL, server.URL, server.URL)
	_, err := client.DeductStock(99, 1)

	assert.Error(t, err)
}

func TestSendNotification_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
	}))
	defer server.Close()

	client := infrathttp.NewHttpClient(server.URL, server.URL, server.URL)
	err := client.SendNotification(1, "test@test.com", "Hola")

	assert.NoError(t, err)
}

func TestSendNotification_Error(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer server.Close()

	client := infrathttp.NewHttpClient(server.URL, server.URL, server.URL)
	err := client.SendNotification(1, "test@test.com", "Hola")

	assert.Error(t, err)
}