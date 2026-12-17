package sirius

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetUserDetails(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/supervision-api/v1/users/current", r.URL.Path)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id": 61,
			"name": "case",
			"phoneNumber": "12345678",
			"teams": [],
			"displayName": "case manager",
			"deleted": false,
			"email": "case.manager@opgtest.com",
			"firstname": "case",
			"surname": "manager",
			"roles": [
				"OPG User",
				"Case Manager",
				"Manager"
			],
			"locked": false,
			"suspended": false
		}`))
	}))
	t.Cleanup(server.Close)

	client, err := NewClient(server.Client(), server.URL)
	require.NoError(t, err)

	user, err := client.GetUserDetails(getContext(nil))

	require.NoError(t, err)
	assert.Equal(t, User{
		Id:          61,
		PhoneNumber: "12345678",
		Roles:       []string{"OPG User", "Case Manager", "Manager"},
		Email:       "case.manager@opgtest.com",
		DisplayName: "case manager",
	}, user)
}

func TestUserDetailsReturnsNewStatusError(t *testing.T) {
	svr := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusMethodNotAllowed)
	}))
	defer svr.Close()

	client, _ := NewClient(http.DefaultClient, svr.URL)

	userDetails, err := client.GetUserDetails(getContext(nil))

	expectedResponse := User{Id: 0}

	assert.Equal(t, expectedResponse, userDetails)
	assert.Equal(t, StatusError{
		Code:   http.StatusMethodNotAllowed,
		URL:    svr.URL + "/supervision-api/v1/users/current",
		Method: http.MethodGet,
	}, err)
}

func TestUserDetailsReturnsUnauthorisedClientError(t *testing.T) {
	svr := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer svr.Close()

	client, _ := NewClient(http.DefaultClient, svr.URL)

	userDetails, err := client.GetUserDetails(getContext(nil))

	expectedResponse := User{Id: 0}

	assert.Equal(t, ErrUnauthorized, err)
	assert.Equal(t, expectedResponse, userDetails)
}

func TestUserDetails(t *testing.T) {
	t.Run("with Manager", func(t *testing.T) {
		assert.True(t, User{Roles: []string{"OPG User", "Manager"}}.IsManager())
	})

	t.Run("without Manager", func(t *testing.T) {
		assert.False(t, User{Roles: []string{"OPG User", "Case Manager"}}.IsManager())
	})

	t.Run("with System Admin", func(t *testing.T) {
		assert.False(t, User{Roles: []string{"OPG User", "System Admin"}}.IsManager())
	})
}
