package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/cenkalti/backoff/v4"
	"github.com/sony/gobreaker"

	"github.com/marcelofabianov/play/config"
	"github.com/marcelofabianov/play/models"
)

const (
	numWorkers      = 5
	totalOrders     = 20
	fraudServiceURL = "http://localhost:8081/v1/fraud-check"
)

var (
	cb  *gobreaker.CircuitBreaker
	cfg *config.Config
)

func init() {
	var err error
	cfg, err = config.LoadConfig(".")
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	var st gobreaker.Settings
	st.Name = "FraudServiceBreaker"
	st.MaxRequests = cfg.CircuitBreaker.MaxRequests
	st.Interval = cfg.CircuitBreaker.Interval
	st.Timeout = cfg.CircuitBreaker.Timeout
	st.ReadyToTrip = func(counts gobreaker.Counts) bool {
		return counts.ConsecutiveFailures > uint32(cfg.CircuitBreaker.ReadyToTrip)
	}

	cb = gobreaker.NewCircuitBreaker(st)
}

func main() {
	var wg sync.WaitGroup
	orders := make(chan models.Order, totalOrders)

	fmt.Printf("Starting worker pool with %d workers to process %d orders.\n", numWorkers, totalOrders)

	for i := 1; i <= numWorkers; i++ {
		wg.Add(1)
		go worker(i, orders, &wg)
	}

	for i := 1; i <= totalOrders; i++ {
		orders <- models.Order{ID: i, Status: "PENDING", CreatedAt: time.Now()}
	}
	close(orders)

	wg.Wait()
	fmt.Println("\nAll orders processed. Worker pool shutting down.")
}

func worker(id int, orders <-chan models.Order, wg *sync.WaitGroup) {
	defer wg.Done()

	client := &http.Client{
		Timeout: cfg.Worker.ProcessTimeout,
	}

	for order := range orders {
		log.Printf("[Worker %d] Processing order %d...", id, order.ID)

		expBackoff := backoff.NewExponentialBackOff()
		expBackoff.MaxElapsedTime = cfg.Worker.RetryDelay * time.Duration(cfg.Worker.RetryAttempts)
		expBackoff.InitialInterval = cfg.Worker.RetryDelay

		err := backoff.Retry(func() error {
			return processOrder(client, order.ID)
		}, expBackoff)

		if err != nil {
			log.Printf("[Worker %d] Order %d permanently failed after retries.", id, order.ID)
			sendToDLQ(order.ID, err)
		} else {
			log.Printf("[Worker %d] Order %d successfully processed.", id, order.ID)
		}
	}
}

func processOrder(client *http.Client, orderID int) error {
	reqBody, _ := json.Marshal(models.FraudCheckRequest{OrderID: orderID})
	request, err := http.NewRequest(http.MethodPost, fraudServiceURL, bytes.NewBuffer(reqBody))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	request.Header.Set("Content-Type", "application/json")

	_, err = cb.Execute(func() (interface{}, error) {
		resp, err := client.Do(request)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("fraud service returned status: %d", resp.StatusCode)
		}

		var fraudResp models.FraudCheckResponse
		if err := json.NewDecoder(resp.Body).Decode(&fraudResp); err != nil {
			return nil, fmt.Errorf("failed to decode response: %w", err)
		}

		if fraudResp.IsFraudulent {
			return nil, errors.New("order flagged as fraudulent")
		}

		return resp.Body, nil
	})

	return err
}

func sendToDLQ(orderID int, err error) {
	log.Printf("!!! [DLQ] Order %d permanently failed. Sending to DLQ. Reason: %v", orderID, err)
}
