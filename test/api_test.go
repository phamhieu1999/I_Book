package test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

// API test helpers - có thể dùng để test HTTP endpoints

type APITestCase struct {
	Name           string
	Method         string
	URL            string
	Body           interface{}
	Headers        map[string]string
	ExpectedStatus int
	ExpectedBody   interface{}
	ValidateFunc   func(*testing.T, *httptest.ResponseRecorder)
}

func RunAPITest(t *testing.T, router *gin.Engine, tc APITestCase) {
	t.Run(tc.Name, func(t *testing.T) {
		var reqBody []byte
		if tc.Body != nil {
			var err error
			reqBody, err = json.Marshal(tc.Body)
			assert.NoError(t, err)
		}

		req, err := http.NewRequest(tc.Method, tc.URL, bytes.NewBuffer(reqBody))
		assert.NoError(t, err)

		req.Header.Set("Content-Type", "application/json")
		for k, v := range tc.Headers {
			req.Header.Set(k, v)
		}

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, tc.ExpectedStatus, w.Code)

		if tc.ExpectedBody != nil {
			var expected, actual interface{}
			json.Unmarshal(w.Body.Bytes(), &actual)
			expectedBytes, _ := json.Marshal(tc.ExpectedBody)
			json.Unmarshal(expectedBytes, &expected)
			assert.Equal(t, expected, actual)
		}

		if tc.ValidateFunc != nil {
			tc.ValidateFunc(t, w)
		}
	})
}

// Example test cases structure

var UserRegistrationTestCases = []APITestCase{
	{
		Name:   "Register with valid data",
		Method: "POST",
		URL:    "/api/v1/users/register",
		Body: map[string]interface{}{
			"email":    "test@example.com",
			"name":     "Test User",
			"password": "password123",
		},
		ExpectedStatus: http.StatusCreated,
	},
	{
		Name:   "Register with invalid email",
		Method: "POST",
		URL:    "/api/v1/users/register",
		Body: map[string]interface{}{
			"email":    "invalid-email",
			"name":     "Test",
			"password": "password123",
		},
		ExpectedStatus: http.StatusBadRequest,
	},
	{
		Name:   "Register with short password",
		Method: "POST",
		URL:    "/api/v1/users/register",
		Body: map[string]interface{}{
			"email":    "test@example.com",
			"name":     "Test",
			"password": "short",
		},
		ExpectedStatus: http.StatusBadRequest,
	},
}

var LoginTestCases = []APITestCase{
	{
		Name:   "Login with valid credentials",
		Method: "POST",
		URL:    "/api/v1/users/login",
		Body: map[string]interface{}{
			"email":    "test@example.com",
			"password": "password123",
		},
		ExpectedStatus: http.StatusOK,
		ValidateFunc: func(t *testing.T, w *httptest.ResponseRecorder) {
			var resp map[string]interface{}
			json.Unmarshal(w.Body.Bytes(), &resp)
			assert.Contains(t, resp, "access_token")
			assert.Contains(t, resp, "refresh_token")
		},
	},
	{
		Name:   "Login with invalid credentials",
		Method: "POST",
		URL:    "/api/v1/users/login",
		Body: map[string]interface{}{
			"email":    "test@example.com",
			"password": "wrongpassword",
		},
		ExpectedStatus: http.StatusUnauthorized,
	},
}

