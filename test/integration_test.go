// Package integration sobe a stack inteira contra um Postgres real
// (Testcontainers) e valida o fluxo HTTP de ponta a ponta.
package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/diegobufalo/golang-template/internal/config"
	"github.com/diegobufalo/golang-template/internal/database"
	"github.com/diegobufalo/golang-template/internal/handler"
	"github.com/diegobufalo/golang-template/internal/repository/postgres"
	"github.com/diegobufalo/golang-template/internal/server"
	"github.com/diegobufalo/golang-template/internal/service"
)

func setupServer(t *testing.T) *httptest.Server {
	t.Helper()
	ctx := context.Background()

	container, err := tcpostgres.Run(ctx, "postgres:16-alpine",
		tcpostgres.WithDatabase("app"),
		tcpostgres.WithUsername("app"),
		tcpostgres.WithPassword("app"),
		tcpostgres.BasicWaitStrategies(),
	)
	require.NoError(t, err)
	t.Cleanup(func() { _ = container.Terminate(ctx) })

	databaseURL, err := container.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	require.NoError(t, database.Migrate(databaseURL))

	pool, err := database.Connect(ctx, databaseURL)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	cfg := &config.Config{Env: "dev", CORSAllowedOrigins: []string{"*"}}
	userHandler := handler.NewUserHandler(service.NewUserService(postgres.NewUserRepository(pool)))
	router := server.NewRouter(cfg, slog.Default(), userHandler)

	ts := httptest.NewServer(router)
	t.Cleanup(ts.Close)
	return ts
}

func doJSON(t *testing.T, method, url, body string) (int, map[string]any) {
	t.Helper()
	req, err := http.NewRequest(method, url, bytes.NewBufferString(body))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	res, err := client.Do(req)
	require.NoError(t, err)
	defer res.Body.Close()

	raw, err := io.ReadAll(res.Body)
	require.NoError(t, err)

	var parsed map[string]any
	if len(raw) > 0 {
		require.NoError(t, json.Unmarshal(raw, &parsed), "body: %s", raw)
	}
	return res.StatusCode, parsed
}

func TestFullCrudFlow(t *testing.T) {
	ts := setupServer(t)
	base := ts.URL + "/api/v1/users"

	// create
	status, created := doJSON(t, http.MethodPost, base, `{"name":"Diego","email":"diego@example.com"}`)
	require.Equal(t, http.StatusCreated, status)
	id := created["id"].(string)
	require.NotEmpty(t, id)

	// read
	status, found := doJSON(t, http.MethodGet, base+"/"+id, "")
	require.Equal(t, http.StatusOK, status)
	assert.Equal(t, "diego@example.com", found["email"])

	// e-mail duplicado -> 409 no formato de erro do contrato
	status, conflict := doJSON(t, http.MethodPost, base, `{"name":"Outro","email":"diego@example.com"}`)
	require.Equal(t, http.StatusConflict, status)
	assert.Equal(t, "EMAIL_TAKEN", conflict["error"])

	// update parcial
	status, updated := doJSON(t, http.MethodPut, base+"/"+id, `{"name":"Diego Bufalo"}`)
	require.Equal(t, http.StatusOK, status)
	assert.Equal(t, "Diego Bufalo", updated["name"])
	assert.Equal(t, "diego@example.com", updated["email"])

	// list com envelope de paginação
	status, page := doJSON(t, http.MethodGet, fmt.Sprintf("%s?page=0&size=20", base), "")
	require.Equal(t, http.StatusOK, status)
	assert.Equal(t, float64(1), page["total"])

	// delete
	status, _ = doJSON(t, http.MethodDelete, base+"/"+id, "")
	require.Equal(t, http.StatusNoContent, status)
	status, _ = doJSON(t, http.MethodGet, base+"/"+id, "")
	require.Equal(t, http.StatusNotFound, status)
}

func TestHealthCheck(t *testing.T) {
	ts := setupServer(t)

	status, body := doJSON(t, http.MethodGet, ts.URL+"/health", "")
	require.Equal(t, http.StatusOK, status)
	assert.Equal(t, "ok", body["status"])
}
