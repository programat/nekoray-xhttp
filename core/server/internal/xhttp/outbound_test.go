package xhttp

import (
	"context"
	"errors"
	"net"
	"testing"
)

func TestPooledStreamLifetime(t *testing.T) {
	ctx, finishDial := context.WithCancel(t.Context())
	defer finishDial()
	client, server := net.Pipe()
	defer server.Close()
	var stream context.Context
	conn, err := dialStream(ctx, t.Context(), func(ctx context.Context) (net.Conn, error) {
		stream = ctx
		return client, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	finishDial()
	if stream.Err() != nil {
		t.Fatal("pooled stream closed after first DNS query")
	}
	if err := conn.Close(); err != nil {
		t.Fatal(err)
	}
	if !errors.Is(stream.Err(), context.Canceled) {
		t.Fatal("stream remains active after close")
	}
}

func TestDialCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	_, err := dialStream(ctx, t.Context(), func(stream context.Context) (net.Conn, error) {
		cancel()
		<-stream.Done()
		return nil, stream.Err()
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("unexpected error %v", err)
	}
}
