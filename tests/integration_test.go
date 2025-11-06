package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/ory/dockertest/v3"
)

type operation struct {
	WalletID      uuid.UUID `json:"walletId"`
	OperationType string    `json:"operationType"`
	Amount        int64     `json:"amount"`
}

func TestWalletIntegration(t *testing.T) {
	var err error

	pool, err := dockertest.NewPool("")
	if err != nil {
		t.Fatalf("Could not connect to docker: %s", err)
	}

	// запуск postgres контейнера
	resource, err := pool.Run("postgres", "15", []string{
		"POSTGRES_USER=postgres",
		"POSTGRES_PASSWORD=postgres",
		"POSTGRES_DB=wallets_db",
	})
	if err != nil {
		t.Fatalf("Could not start resource: %s", err)
	}

	defer pool.Purge(resource)

	if err = os.Setenv("DATABASE_URL", fmt.Sprintf("postgres://postgres:postgres@localhost:%s/wallets_db?sslmode=disable", resource.GetPort("5432/tcp"))); err != nil {
		return
	}

	if err = pool.Retry(func() error {
		var resp *http.Response
		if resp, err = http.Get("http://localhost:8080/healthz"); err != nil {
			return err
		}

		if err = resp.Body.Close(); err != nil {
			return err
		}

		return nil
	}); err != nil {
		t.Fatalf("Service not ready: %s", err)
	}

	walletID := uuid.New()

	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			op := operation{
				WalletID:      walletID,
				OperationType: "DEPOSIT",
				Amount:        100,
			}
			data, _ := json.Marshal(op)
			_, _ = http.Post("http://localhost:8080/api/v1/wallet", "application/json", bytes.NewReader(data))
		}()
	}

	wg.Wait()

	time.Sleep(2 * time.Second)

	var resp *http.Response
	if resp, err = http.Get(fmt.Sprintf("http://localhost:8080/api/v1/wallets/%s", walletID)); err != nil {
		t.Fatalf("GET balance failed: %v", err)
	}

	defer func(Body io.ReadCloser) {
		if err = Body.Close(); err != nil {
			return
		}
	}(resp.Body)
	body, _ := io.ReadAll(resp.Body)

	if !bytes.Contains(body, []byte("10000")) {
		t.Fatalf("unexpected balance: %s", string(body))
	}
}
