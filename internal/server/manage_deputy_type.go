package server

import (
	"net/http"

	"github.com/ministryofjustice/opg-sirius-lay-deputy-hub/internal/sirius"
)

type DeputyTypeInformation interface {
	UpdateDeputyType(sirius.Context, int, sirius.DeputyTypeForm) error
}

type ManageDeputyTypeVars struct {
	AppVars
	DeputyType string
}

func renderTemplateForManageDeputyTypeGet(_ DeputyTypeInformation, tmpl Template) Handler {
	return func(app AppVars, w http.ResponseWriter, r *http.Request) error {
		app.PageName = "Change deputy type"

		vars := ManageDeputyTypeVars{AppVars: app, DeputyType: app.DeputyDetails.DeputyType.Handle}

		return tmpl.ExecuteTemplate(w, "page", vars)
	}
}

func renderTemplateForManageDeputyTypePost(client DeputyTypeInformation, _ Template) Handler {
	return func(app AppVars, w http.ResponseWriter, r *http.Request) error {
		app.PageName = "Change deputy type"

		deputyType := r.PostFormValue("type")

		err := client.UpdateDeputyType(getContext(r), app.DeputyID(), sirius.DeputyTypeForm{DeputyType: deputyType})
		if err != nil {
			return err
		}

		return RedirectToDeputyHub(app.DeputyID())

		//vars := ManageDeputyTypeVars{AppVars: app, DeputyType: deputyType}
		//
		//return tmpl.ExecuteTemplate(w, "page", vars)
	}
}

//
//func renderTemplateForManageAdditionalInformationPost(client AdditionalInformationInformation, tmpl Template) Handler {
//	return func(app AppVars, w http.ResponseWriter, r *http.Request) error {
//		ctx := getContext(r)
//		app.PageName = "Manage additional information"
//
//		form := sirius.AdditionalInformationForm{
//			InterpreterRequired: r.PostFormValue("interpreter-required"),
//			SpecialCorrespondenceRequirements: sirius.SpecialCorrespondenceRequirementsType{
//				AudioTape:       r.PostFormValue("audio") == "on",
//				LargePrint:      r.PostFormValue("large-print") == "on",
//				HearingImpaired: r.PostFormValue("hearing-impaired") == "on",
//			},
//			AdditionalNotes:       r.PostFormValue("additional-notes"),
//			CorrespondenceByWelsh: r.PostFormValue("welsh") == "on",
//			CorrespondenceByEmail: app.DeputyDetails.CorrespondenceByEmail,
//			CorrespondenceByPhone: app.DeputyDetails.CorrespondenceByPhone,
//			CorrespondenceByPost:  app.DeputyDetails.CorrespondenceByPost,
//		}
//
//		vars := ManageAdditionalInformationVars{AppVars: app, Form: form}
//
//		err := client.UpdateAdditionalInformation(ctx, app.DeputyID(), form)
//
//		if verr, ok := err.(sirius.ValidationError); ok {
//			vars.Errors = util.RenameErrors(verr.Errors)
//			vars.Form = form
//			return tmpl.ExecuteTemplate(w, "page", vars)
//		} else if err != nil {
//			return err
//		}
//
//		return Redirect(fmt.Sprintf("/%d?success=additionalInformation", app.DeputyID()))
//	}
//}
