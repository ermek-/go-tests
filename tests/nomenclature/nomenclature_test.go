package nomenclature

import (
	"fmt"
	"go-api-tests/tests/helpers"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreate(t *testing.T) {
	c := helpers.TestClient(t)
	name := fmt.Sprintf("TEST-%d", helpers.RandomNumber())
	prodProcess := 1
	status := "create"
	timePlanned := "10:10:10"

	req := CreateRequest{
		Name:           name,
		IsComposite:    false,
		ProdProcess:    prodProcess,
		Count:          0,
		Status:         status,
		TimePlanned:    timePlanned,
		AvailableCount: 0,
		RemainedCount:  0,
		ActualTime:     timePlanned,
		Material:       name,
		Assortment:     name,
		Dimensions:     name,
		PassedCount:    0,
	}
	resp, po := helpers.Create[CreateRequest, CreateResponse](t, c, Endpoints, req)
	require.Equal(t, http.StatusCreated, resp.StatusCode, "expected 201 Created")
	require.Equal(t, name, po.Name, "expected production order name to match")
	require.NotZero(t, po.Name, "server must return non-zero id")
	require.Equal(t, "create", po.Status, "expected production order status to match")

	getResp, got := helpers.GetByID[CreateResponse](t, c, Endpoint, po.Id)
	require.Equal(t, http.StatusOK, getResp.StatusCode, "expected 200 OK on GET by id")
	assert.Equal(t, po.Name, got.Name, "GET should return the same ID")
	assert.Equal(t, name, got.Name, "GET should return the same Name")
	assert.Equal(t, "Создан", got.Status, "status should match after create")

	t.Cleanup(func() { helpers.Delete(t, c, Endpoint, po.Id) })
}

func TestGetList(t *testing.T) {
	c := helpers.TestClient(t)

	resp, body, list := helpers.GetList[CreateResponse](t, c, Endpoint)
	require.Equal(t, http.StatusOK, resp.StatusCode, "expected 200 OK")
	require.NotEmpty(t, list, "list must not be empty")
	helpers.AssertAllObjectsHaveKeysJSON(t, body,
		"id", "name", "prod_process", "is_composite", "count",
		"status", "time_planned", "avaible_count", "remained_count", "actual_time", "material", "assortiment",
		"dimensions", "passed_count", "priory", "client_order_number", "batch_number", "plan_number",
		"tecnological_process", "dispatcher",
	)
}
