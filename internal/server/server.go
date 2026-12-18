package server

import (
	"html/template"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"github.com/ministryofjustice/opg-go-common/securityheaders"
	"github.com/ministryofjustice/opg-go-common/telemetry"
	"github.com/ministryofjustice/opg-sirius-lay-deputy-hub/internal/sirius"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

type Client interface {
	LayDeputyHubClient
	LayDeputyHubInformation
	DeputyDetailsInformation
	DeputyTypeInformation
	AdditionalInformationInformation
}

type Template interface {
	ExecuteTemplate(io.Writer, string, interface{}) error
}

func New(logger *slog.Logger, client Client, templates map[string]*template.Template, envVars EnvironmentVars) http.Handler {
	mux := http.NewServeMux()

	wrap := wrapHandler(logger, client, templates["error.gotmpl"], envVars)

	static := staticFileHandler(envVars.WebDir)
	mux.Handle("/static/assets/", static)
	mux.Handle("/static/javascript/", static)
	mux.Handle("/static/stylesheets/", static)

	mux.Handle("GET /{id}", wrap(getDeputyDetails(client, templates["deputy-details.gotmpl"])))
	mux.Handle("GET /{id}/additional-information", wrap(getAdditionalInformation(client, templates["manage-additional-information.gotmpl"])))
	mux.Handle("POST /{id}/additional-information", wrap(updateAdditionalInformation(client, templates["manage-additional-information.gotmpl"])))
	mux.Handle("GET /{id}/clients", wrap(getClients(client, templates["clients.gotmpl"])))
	mux.Handle("GET /{id}/death-record", wrap(getDeathRecord(client, templates["deputy-death-form.gotmpl"])))
	mux.Handle("POST /{id}/death-record/delete", wrap(deleteDeathRecord(client, templates["deputy-death-form.gotmpl"])))
	mux.Handle("POST /{id}/death-record", wrap(updateDeathRecord(client, templates["deputy-death-form.gotmpl"])))
	mux.Handle("GET /{id}/deputy-details", wrap(getDeputyContactDetails(templates["manage-deputy-details.gotmpl"])))
	mux.Handle("POST /{id}/deputy-details", wrap(updateDeputyContactDetails(client, templates["manage-deputy-details.gotmpl"])))
	mux.Handle("GET /{id}/timeline", wrap(getTimeline(client, templates["timeline.gotmpl"])))
	mux.Handle("GET /{id}/manage-deputy-type", wrap(renderTemplateForManageDeputyTypeGet(client, templates["manage-deputy-type.gotmpl"])))
	mux.Handle("POST /{id}/manage-deputy-type", wrap(renderTemplateForManageDeputyTypePost(client, templates["manage-deputy-type.gotmpl"])))
	mux.Handle("GET /health-check", healthCheck())

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_ = templates["error.gotmpl"].ExecuteTemplate(w, "page", ErrorVars{
			Code:            http.StatusNotFound,
			Error:           "Page not found",
			EnvironmentVars: envVars,
		})
	})

	securedMux := securityheaders.Use(allowSiriusFormAction(mux, envVars.SiriusPublicURL))
	return otelhttp.NewHandler(http.StripPrefix(envVars.Prefix, telemetry.Middleware(logger)(securedMux)), "supervision-lay-deputy-hub")
}

func allowSiriusFormAction(next http.Handler, siriusPublicURL string) http.Handler {
	u, err := url.Parse(siriusPublicURL)
	origin := ""
	if err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != "" && u.User == nil && (u.Path == "" || u.Path == "/") && u.RawQuery == "" && !u.ForceQuery && u.Fragment == "" {
		origin = u.Scheme + "://" + u.Host
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if origin != "" {
			policy := w.Header().Get("Content-Security-Policy")
			policy = strings.Replace(policy, "form-action 'self';", "form-action 'self' "+origin+";", 1)
			w.Header().Set("Content-Security-Policy", policy)
		}

		next.ServeHTTP(w, r)
	})
}

func getContext(r *http.Request) sirius.Context {
	token := ""

	if r.Method == http.MethodGet {
		if cookie, err := r.Cookie("XSRF-TOKEN"); err == nil {
			token, _ = url.QueryUnescape(cookie.Value)
		}
	} else {
		token = r.FormValue("xsrfToken")
	}

	return sirius.Context{
		Context:   r.Context(),
		Cookies:   r.Cookies(),
		XSRFToken: token,
	}
}

func staticFileHandler(webDir string) http.Handler {
	h := http.FileServer(http.Dir(webDir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "must-revalidate")
		h.ServeHTTP(w, r)
	})
}
