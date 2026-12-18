package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ministryofjustice/opg-sirius-lay-deputy-hub/internal/sirius"
	"github.com/stretchr/testify/assert"
)

func TestDeleteDeputyDeathRecord(t *testing.T) {
	assert := assert.New(t)
	client := &mockApiClient{
		DeathRecord: sirius.DeputyDeathRecord{},
	}

	template := &mockTemplates{}

	w := httptest.NewRecorder()
	r, _ := http.NewRequest(
		"GET",
		"/death-record",
		strings.NewReader(""))

	handler := deleteDeathRecord(client, template)
	err := handler(AppVars{
		Path: "/death-record",
		DeputyDetails: sirius.DeputyDetails{
			ID:              333,
			DeputyFirstName: "Test",
			DeputySurname:   "Deputy",
			DeputyType: sirius.DeputyType{
				Handle: "LAY",
				Label:  "Lay Deputy",
			},
		},
	}, w, r)

	assert.Equal(Redirect("/333?success=deleteDeathRecord"), err)

	resp := w.Result()
	assert.Equal(http.StatusOK, resp.StatusCode)
}

func TestDeleteDeputyDeathRecordHandlesErrors(t *testing.T) {
	assert := assert.New(t)
	client := &mockApiClient{
		DeathRecord: sirius.DeputyDeathRecord{},
	}

	template := &mockTemplates{}
	client.error = sirius.StatusError{Code: 500}

	w := httptest.NewRecorder()
	r, _ := http.NewRequest(
		"GET",
		"/death-record",
		strings.NewReader(""))

	handler := deleteDeathRecord(client, template)
	err := handler(AppVars{
		Path: "/death-record",
		DeputyDetails: sirius.DeputyDetails{
			ID:              333,
			DeputyFirstName: "Test",
			DeputySurname:   "Deputy",
			DeputyType: sirius.DeputyType{
				Handle: "LAY",
				Label:  "Lay Deputy",
			},
		},
	}, w, r)

	assert.Equal(client.error, err)
}
