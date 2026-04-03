package auction

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"fullcycle-auction_go/internal/entity/auction_entity"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func TestAuctionIsAutomaticallyClosedAfterDuration(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	ctx := context.Background()

	mongoC, mongoURI := startMongoContainer(t, ctx)
	defer func() {
		_ = mongoC.Terminate(ctx)
	}()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(mongoURI))
	if err != nil {
		t.Fatalf("failed to connect to mongo: %v", err)
	}
	defer func() {
		_ = client.Disconnect(ctx)
	}()

	db := client.Database("auctions")
	repo := NewAuctionRepository(db)

	oldDuration := os.Getenv("AUCTION_DURATION")
	t.Cleanup(func() {
		_ = os.Setenv("AUCTION_DURATION", oldDuration)
	})
	_ = os.Setenv("AUCTION_DURATION", "120ms")

	auction, ierr := auction_entity.CreateAuction(
		"PS5",
		"games",
		"Brand new sealed console",
		auction_entity.New,
	)
	if ierr != nil {
		t.Fatalf("failed to create auction entity: %v", ierr)
	}

	if err := repo.CreateAuction(ctx, auction); err != nil {
		t.Fatalf("failed to insert auction: %v", err)
	}

	deadline := time.Now().Add(3 * time.Second)
	for {
		stored, err := repo.FindAuctionById(ctx, auction.Id)
		if err == nil && stored.Status == auction_entity.Completed {
			return
		}

		if time.Now().After(deadline) {
			status := "<unknown>"
			if err == nil {
				status = fmt.Sprintf("%d", stored.Status)
			}
			t.Fatalf("auction was not auto-closed in time; lastStatus=%s err=%v", status, err)
		}

		time.Sleep(25 * time.Millisecond)
	}
}

func startMongoContainer(t *testing.T, ctx context.Context) (testcontainers.Container, string) {
	t.Helper()

	req := testcontainers.ContainerRequest{
		Image:        "mongo:7",
		ExposedPorts: []string{"27017/tcp"},
		WaitingFor:   wait.ForListeningPort("27017/tcp").WithStartupTimeout(30 * time.Second),
	}

	mongoC, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		t.Fatalf("failed to start mongo container: %v", err)
	}

	host, err := mongoC.Host(ctx)
	if err != nil {
		_ = mongoC.Terminate(ctx)
		t.Fatalf("failed to get mongo host: %v", err)
	}

	port, err := mongoC.MappedPort(ctx, "27017")
	if err != nil {
		_ = mongoC.Terminate(ctx)
		t.Fatalf("failed to get mapped port: %v", err)
	}

	return mongoC, "mongodb://" + host + ":" + port.Port()
}
