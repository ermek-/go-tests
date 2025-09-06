package product

import (
	"fmt"
	"go-api-tests/tests/helpers"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCreate(t *testing.T) {
	c := helpers.TestClient(t)
	number := fmt.Sprintf("TEST-%d", helpers.RandomNumber())
	customer := fmt.Sprintf("TEST-%d", helpers.RandomNumber())

	req := CreateRequest{Number: number, Customer: customer}
	resp, po := Create(t, c, Endpoints, req)
	require.Equal(t, http.StatusCreated, resp.StatusCode, "expected 201 Created")
	require.Equal(t, number, po.Number, "expected production order number to match")
	//require.NotZero(t, po.ID, "server must return non-zero id")
	//require.Equal(t, "Создан", po.Status, "expected production order status to match")
}
