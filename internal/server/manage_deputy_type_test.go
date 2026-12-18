package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ministryofjustice/opg-sirius-lay-deputy-hub/internal/sirius"
	"github.com/stretchr/testify/assert"
)

type mockDeputyTypeInformation struct {
	count     int
	lastID    int
	lastForm  sirius.DeputyTypeForm
	updateErr error
}

func (m *mockDeputyTypeInformation) UpdateDeputyType(_ sirius.Context, deputyID int, form sirius.DeputyTypeForm) error {
	m.count++
	m.lastID = deputyID
	m.lastForm = form

	return m.updateErr
}

func TestPostManageDeputyTypeRedirectsToDeputyHub(t *testing.T) {
	client := &mockDeputyTypeInformation{}
	r := httptest.NewRequest(http.MethodPost, "/123/manage-deputy-type", strings.NewReader("type=PA"))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	app := AppVars{DeputyDetails: sirius.DeputyDetails{ID: 123}}
	template := &mockTemplates{}

	err := renderTemplateForManageDeputyTypePost(client, template)(app, w, r)

	assert.Equal(t, RedirectToDeputyHub(123), err)
	assert.Equal(t, 1, client.count)
	assert.Equal(t, 123, client.lastID)
	assert.Equal(t, sirius.DeputyTypeForm{DeputyType: "PA"}, client.lastForm)
}
