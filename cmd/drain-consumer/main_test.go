package main

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/razvandimescu/numa-metrics/internal/serve"
	"github.com/razvandimescu/numa-metrics/internal/state"
)

func TestDrainToken(t *testing.T) {
	for c, ok := range map[struct{ agent, consumer string }]bool{
		{"", ""}: true, {"s3cret", ""}: false, {"s3cret", "wrong"}: false, {"s3cret", "s3cret"}: true,
	} {
		agent := httptest.NewServer(serve.New(state.New(1), "s", c.agent))
		err := (&consumer{url: agent.URL, token: c.consumer, client: agent.Client()}).drain(context.Background())
		agent.Close()
		if (err == nil) != ok {
			t.Errorf("%+v: drain err = %v, want ok=%v", c, err, ok)
		}
	}
}
