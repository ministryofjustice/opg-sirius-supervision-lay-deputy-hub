# opg-sirius-supervision-lay-deputy-hub

### Major dependencies

- [Go](https://golang.org/) (>= 1.26.2)
- [docker compose](https://docs.docker.com/compose/install/) (>= 2.26.0)

#### Installing dependencies locally:
(This is only necessary if running without docker)

- `npm install`
- `go mod download`
---

## Local development

The application ran using the following commands. This hosts it on `localhost:1234/supervision/deputies/lay/1`
To enable debugging and hot-reloading of Go files:

`make dev-up`

Hot-reloading is managed independently and should happen seamlessly. Debugging is available on port :2345

To run the lay deputy hub in the context of your local sirius environment:

In opg-sirius:

`make dev-up`

In this repo:

`make dev-up-sirius`

---

## Run *one* Cypress test headless (i.e. not in UI)
`make cypress-single SPEC=deputy-details.cy.js`

## Run *all* the Cypress tests headless
`make build-all` (optional)
`make cypress`

## Run the Cypress tests in UI
`make dev-up` in one terminal (wait for the app to build)
`cd cypress`
(if its your first time building you'll need to run `npm install` to download the specific cypress package-json files)
`npx cypress open` in another terminal