package helpers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"go-api-tests/internal/api"

	"github.com/stretchr/testify/require"
)

func Create[Req any, Resp any](t *testing.T, c *api.Client, endpoint string, body Req) (*http.Response, Resp) {
	t.Helper()

	resp, err := c.Do(http.MethodPost, endpoint, body)
	require.NoError(t, err, "failed to create resource")

	b := ReadAllAndClose(t, resp)

	var out Resp
	require.NoErrorf(t, json.Unmarshal(b, &out), "invalid JSON: %s", string(b))

	return resp, out
}

func Update[Req any](t *testing.T, c *api.Client, endpoint string, body Req, id int) *http.Response {
	t.Helper()

	path := fmt.Sprintf("%s/%d/", endpoint, id)
	resp, err := c.Do(http.MethodPut, path, body)
	require.NoError(t, err, "failed to update resource")

	_ = resp.Body.Close()
	return resp
}

func Patch[Req any](t *testing.T, c *api.Client, endpoint string, body Req, id int) *http.Response {
	t.Helper()

	path := fmt.Sprintf("%s/%d/", endpoint, id)
	resp, err := c.Do(http.MethodPatch, path, body)
	require.NoError(t, err, "failed to patch resource")

	_ = resp.Body.Close()
	return resp
}

func GetList[Resp any](t *testing.T, c *api.Client, endpoint string) (*http.Response, []byte, []Resp) {
	t.Helper()

	path := fmt.Sprintf("%s/", endpoint)
	resp, err := c.Do(http.MethodGet, path, nil)
	require.NoError(t, err, "failed to GET list")

	body := ReadAllAndClose(t, resp)

	var list []Resp
	require.NoErrorf(t, json.Unmarshal(body, &list), "invalid JSON: %s", string(body))

	return resp, body, list
}

func GetByID[Resp any](t *testing.T, c *api.Client, endpoint string, id int) (*http.Response, Resp) {
	t.Helper()

	path := fmt.Sprintf("%s/%d/", endpoint, id)
	resp, err := c.Do(http.MethodGet, path, nil)
	require.NoError(t, err, "failed to get resource")

	b := ReadAllAndClose(t, resp)

	var out Resp
	require.NoErrorf(t, json.Unmarshal(b, &out), "invalid JSON: %s", string(b))

	return resp, out
}

func Delete(t *testing.T, c *api.Client, endpoint string, id int) {
	t.Helper()

	path := fmt.Sprintf("%s/%d/", endpoint, id)
	resp, err := c.Do(http.MethodDelete, path, nil)
	require.NoError(t, err, "Failed to delete resource")
	require.Equalf(t, http.StatusOK, resp.StatusCode, "Expected 200 OK, got %d", resp.StatusCode)
	_ = resp.Body.Close()
}
