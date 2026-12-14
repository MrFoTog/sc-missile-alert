package main

import (
	"context"
	"log"
	"time"

	"github.com/MrFoTog/sc-missile-alert/telemetry"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type frameHandler func(*telemetry.TelemetryStreamResponse)

func listen(ctx context.Context, address string, onFrame frameHandler, onDisconnect func()) error {
	connection, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return err
	}
	defer connection.Close()
	client := telemetry.NewGameTelemetryServiceClient(connection)
	log.Printf("Listening on %s", address)
	const retryDelay = 3 * time.Second
	for ctx.Err() == nil {
		err := watch(ctx, client, onFrame)
		onDisconnect()
		if ctx.Err() != nil {
			break
		}
		log.Printf("Telemetry: %v; retrying in %s", err, retryDelay)
		select {
		case <-ctx.Done():
		case <-time.After(retryDelay):
		}
	}
	return context.Cause(ctx)
}

func watch(ctx context.Context, client telemetry.GameTelemetryServiceClient, onFrame frameHandler) error {
	stream, err := client.TelemetryStream(ctx, &telemetry.TelemetryStreamRequest{}, grpc.WaitForReady(true))
	if err != nil {
		return err
	}
	for {
		frame, err := stream.Recv()
		if err != nil {
			return err
		}
		onFrame(frame)
	}
}
