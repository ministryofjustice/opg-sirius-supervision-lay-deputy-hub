package sirius

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/ministryofjustice/opg-sirius-lay-deputy-hub/internal/shared"
)

type DeputyTypeForm struct {
	DeputyType string `json:"deputyType"`
}

func (c *Client) UpdateDeputyType(ctx Context, deputyID int, deputyType DeputyTypeForm) error {
	var body bytes.Buffer
	err := json.NewEncoder(&body).Encode(deputyType)
	if err != nil {
		return err
	}

	requestURL := fmt.Sprintf(shared.SupervisionAPIPath+"/v1/deputies/%d/deputy-type", deputyID)

	req, err := c.newRequest(ctx, http.MethodPut, requestURL, &body)

	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}

	defer unchecked(resp.Body.Close)

	if resp.StatusCode == http.StatusUnauthorized {
		return ErrUnauthorized
	}
	if resp.StatusCode == http.StatusBadRequest {
		var v struct {
			ValidationErrors ValidationErrors `json:"validation_errors"`
		}

		if err := json.NewDecoder(resp.Body).Decode(&v); err == nil && len(v.ValidationErrors) > 0 {
			return ValidationError{
				Errors: v.ValidationErrors,
			}
		}
	}

	if resp.StatusCode != http.StatusOK {
		return newStatusError(resp)
	}

	return nil
}
