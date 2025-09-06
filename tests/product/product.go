package product

import (
	"encoding/json"
	"go-api-tests/internal/api"
	"go-api-tests/tests/helpers"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	Endpoint  = "/Product/products"
	Endpoints = Endpoint + "/"
)

type CreateRequest struct {
	Priority int    `json:"priority"`
	Number   string `json:"number"`
	Customer string `json:"customer"`
	Count    int    `json:"count"`
}

type CreateResponse struct {
	Priority   int    `json:"priority"`
	Number     string `json:"number"`
	Customer   string `json:"customer"`
	PlanNumber string `json:"plan_number"`
	Count      int    `json:"count"`
}

func Create(t *testing.T, c *api.Client, endpoint string, body CreateRequest) (*http.Response, CreateResponse) {
	t.Helper()

	resp, err := c.Do(http.MethodPost, endpoint, body)
	require.NoError(t, err, "failed to create production order")

	b := helpers.ReadAllAndClose(t, resp)

	var po CreateResponse
	require.NoErrorf(t, json.Unmarshal(b, &po), "invalid JSON: %s", string(b))

	return resp, po
}
