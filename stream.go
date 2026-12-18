package main

import (
	"context"
	"log"
	"time"

	"github.com/MrFoTog/sc-missile-alert/telemetry"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type frameHandler func(*telemetry.TelemetryStreamResponse)

func listen(ctx context.Context, address string, onFrame frameHandler, onDisconnect func()) error {
	connection, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return err
	}
	defer connection.Close()
	client := telemetry.NewGameTelemetryServiceClient(connection)
	passphrase := loadPassphrase(address)
	saveOnConnect := false
	onConnected := func() {
		log.Print("Connected")
		if saveOnConnect {
			if err := savePassphrase(address, passphrase); err != nil {
				log.Printf("Could not save telemetry passphrase: %v", err)
			}
			saveOnConnect = false
		}
	}

	const retryDelay = 3 * time.Second
	for ctx.Err() == nil {
		log.Printf("Waiting for Star Citizen's telemetry server at %s", address)
		err := watch(ctx, client, passphrase, onConnected, onFrame)
		onDisconnect()
		if ctx.Err() != nil {
			break
		}
		if status.Code(err) == codes.Unauthenticated {
			if passphrase != "" {
				log.Print("Telemetry passphrase rejected")
			}
			passphrase, err = promptPassphrase(ctx)
			if err != nil {
				return err
			}
			saveOnConnect = passphrase != ""
			continue
		}
		log.Printf("Telemetry interrupted (%v). Retrying in %s", status.Code(err), retryDelay)
		select {
		case <-ctx.Done():
		case <-time.After(retryDelay):
		}
	}
	return context.Cause(ctx)
}

func watch(ctx context.Context, client telemetry.GameTelemetryServiceClient, passphrase string, onConnected func(), onFrame frameHandler) error {
	if passphrase != "" {
		ctx = metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+passphrase)
	}
	stream, err := client.TelemetryStream(ctx, &telemetry.TelemetryStreamRequest{}, grpc.WaitForReady(true))
	if err != nil {
		return err
	}
	frame, err := stream.Recv()
	if err != nil {
		return err
	}
	onConnected()
	for err == nil {
		onFrame(frame)
		frame, err = stream.Recv()
	}
	return err
}
