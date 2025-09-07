package nomenclature

import (
	"encoding/json"
	"fmt"
	"go-api-tests/internal/api"
	"go-api-tests/tests/helpers"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	Endpoint  = "/Nomenclature/v1/nomenclatures"
	Endpoints = Endpoint + "/"
)

type CreateRequest struct {
	Name           string `json:"name"`
	IsComposite    bool   `json:"is_composite"`
	ProdProcess    int    `json:"prod_process"`
	Count          int    `json:"count"`
	Status         string `json:"status"`
	TimePlanned    string `json:"time_planned"`
	AvailableCount int    `json:"avaible_count"`
	RemainedCount  int    `json:"remained_count"`
	ActualTime     string `json:"actual_time"`
	Material       string `json:"material"`
	Assortment     string `json:"assortiment"`
	Dimensions     string `json:"dimensions"`
	PassedCount    int    `json:"passed_count"`
}

type CreateResponse struct {
	Id                      int         `json:"id"`
	Name                    string      `json:"name"`
	IsComposite             bool        `json:"is_composite"`
	NomenclatureInProcessId int         `json:"nomenclature_in_process_id"`
	ProdProcess             int         `json:"prod_process"`
	Count                   int         `json:"count"`
	Status                  string      `json:"status"`
	TimePlanned             string      `json:"time_planned"`
	AvailableCount          int         `json:"avaible_count"`
	RemainedCount           int         `json:"remained_count"`
	ActualTime              string      `json:"actual_time"`
	Material                string      `json:"material"`
	Assortment              string      `json:"assortiment"`
	Dimensions              string      `json:"dimensions"`
	PassedCount             int         `json:"passed_count"`
	Dispatcher              interface{} `json:"dispatcher"`
}
type GetResponse struct {
	Id                   int    `json:"id"`
	Name                 string `json:"name"`
	ProdProcess          int    `json:"prod_process"`
	IsComposite          bool   `json:"is_composite"`
	Count                int    `json:"count"`
	Status               string `json:"status"`
	TimePlanned          string `json:"time_planned"`
	AvailableCount       int    `json:"avaible_count"`
	RemainedCount        int    `json:"remained_count"`
	ActualTime           string `json:"actual_time"`
	Material             string `json:"material"`
	Assortment           string `json:"assortiment"`
	Dimensions           string `json:"dimensions"`
	PassedCount          int    `json:"passed_count"`
	Priory               string `json:"priory"`
	ClientOrderNumber    string `json:"client_order_number"`
	BatchNumber          string `json:"batch_number"`
	PlanNumber           string `json:"plan_number"`
	TechnologicalProcess string `json:"tecnological_process"`
	Dispatcher           struct {
		Id      int    `json:"id"`
		Surname string `json:"surname"`
	} `json:"dispatcher"`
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

func GetList(t *testing.T, c *api.Client, endpoint string) (*http.Response, []byte, []CreateResponse) {
	t.Helper()

	path := fmt.Sprintf("%s/", endpoint)
	resp, err := c.Do(http.MethodGet, path, nil)
	require.NoError(t, err, "failed to GET production orders")

	body := helpers.ReadAllAndClose(t, resp)

	var list []CreateResponse
	require.NoErrorf(t, json.Unmarshal(body, &list), "invalid JSON: %s", string(body))

	return resp, body, list
}

func GetById(t *testing.T, c *api.Client, endpoint string, id int) (*http.Response, CreateResponse) {
	t.Helper()

	path := fmt.Sprintf("%s/%d/", endpoint, id)
	resp, err := c.Do(http.MethodGet, path, nil)
	require.NoError(t, err, "failed to get production order")

	b := helpers.ReadAllAndClose(t, resp)

	var po CreateResponse
	require.NoErrorf(t, json.Unmarshal(b, &po), "invalid JSON: %s", string(b))

	return resp, po
}

func Delete(t *testing.T, c *api.Client, endpoint string, id int) {
	t.Helper()
	path := fmt.Sprintf("%s/%d/", endpoint, id)
	resp, err := c.Do(http.MethodDelete, path, nil)
	require.NoError(t, err, "Failed to delete production order")
	require.Equalf(t, http.StatusOK, resp.StatusCode, "Expected 200 OK, got %d", resp.StatusCode)
	_ = resp.Body.Close()
}
