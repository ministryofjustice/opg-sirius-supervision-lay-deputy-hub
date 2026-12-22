package server

import (
	"fmt"
	"net/http"

	"github.com/ministryofjustice/opg-sirius-lay-deputy-hub/internal/sirius"
	"github.com/ministryofjustice/opg-sirius-lay-deputy-hub/internal/util"
)

func deleteDeathRecord(client LayDeputyHubClient, tmpl Template) Handler {
	return func(app AppVars, w http.ResponseWriter, r *http.Request) error {
		ctx := getContext(r)
		app.PageName = fmt.Sprintf("Delete death record of %s %s", app.DeputyDetails.DeputyFirstName, app.DeputyDetails.DeputySurname)

		vars := deputyDeathRecordVars{
			AppVars: app,
		}

		err := client.DeleteDeputyDeathRecord(ctx, app.DeputyDetails.ID)

		if verr, ok := err.(sirius.ValidationError); ok {
			vars.Errors = util.RenameErrors(verr.Errors)
			return tmpl.ExecuteTemplate(w, "page", vars)
		} else if err != nil {
			return err
		}

		return Redirect(fmt.Sprintf("/%d?success=deleteDeathRecord", app.DeputyID()))
	}
}
