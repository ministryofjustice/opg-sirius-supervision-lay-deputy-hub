package sirius

import (
	"bytes"
	stdjson "encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ministryofjustice/opg-sirius-lay-deputy-hub/internal/mocks"
	"github.com/ministryofjustice/opg-sirius-lay-deputy-hub/internal/shared"
	"github.com/stretchr/testify/assert"
)

func TestUpdateDeputyType(t *testing.T) {
	mockClient := &mocks.MockClient{}
	client, _ := NewClient(mockClient, "http://localhost:3000")
	responseBody := io.NopCloser(bytes.NewReader([]byte(`{}`)))

	mocks.GetDoFunc = func(req *http.Request) (*http.Response, error) {
		body, err := io.ReadAll(req.Body)
		assert.NoError(t, err)

		var payload map[string]interface{}
		assert.NoError(t, stdjson.Unmarshal(body, &payload))
		assert.Equal(t, map[string]interface{}{"deputyType": "PA"}, payload)
		assert.Equal(t, http.MethodPut, req.Method)
		assert.Equal(t, "/supervision-api/v1/deputies/1/deputy-type", req.URL.Path)

		return &http.Response{StatusCode: http.StatusOK, Body: responseBody}, nil
	}

	err := client.UpdateDeputyType(getContext(nil), 1, DeputyTypeForm{DeputyType: "PA"})
	assert.NoError(t, err)
}

func TestUpdateDeputyTypeReturnsNewStatusError(t *testing.T) {
	svr := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusMethodNotAllowed)
		_, _ = w.Write([]byte("{}"))
	}))
	defer svr.Close()

	client, _ := NewClient(http.DefaultClient, svr.URL)
	err := client.UpdateDeputyType(getContext(nil), 1, DeputyTypeForm{DeputyType: "PA"})

	assert.Equal(t, StatusError{
		Code:   http.StatusMethodNotAllowed,
		URL:    fmt.Sprintf("%v/v1/deputies/%d/deputy-type", svr.URL+shared.SupervisionAPIPath, 1),
		Method: http.MethodPut,
	}, err)
}

func TestUpdateDeputyTypeReturnsUnauthorisedClientError(t *testing.T) {
	svr := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer svr.Close()

	client, _ := NewClient(http.DefaultClient, svr.URL)
	err := client.UpdateDeputyType(getContext(nil), 1, DeputyTypeForm{DeputyType: "PA"})

	assert.Equal(t, ErrUnauthorized, err)
}
