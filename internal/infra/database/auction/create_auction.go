package auction

import (
	"context"
	"fullcycle-auction_go/configuration/logger"
	"fullcycle-auction_go/internal/entity/auction_entity"
	"fullcycle-auction_go/internal/internal_error"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

const (
	auctionDurationEnv = "AUCTION_DURATION"
	auctionIntervalEnv = "AUCTION_INTERVAL"
)

type AuctionEntityMongo struct {
	Id          string                          `bson:"_id"`
	ProductName string                          `bson:"product_name"`
	Category    string                          `bson:"category"`
	Description string                          `bson:"description"`
	Condition   auction_entity.ProductCondition `bson:"condition"`
	Status      auction_entity.AuctionStatus    `bson:"status"`
	Timestamp   int64                           `bson:"timestamp"`
}
type AuctionRepository struct {
	Collection *mongo.Collection
}

func NewAuctionRepository(database *mongo.Database) *AuctionRepository {
	return &AuctionRepository{
		Collection: database.Collection("auctions"),
	}
}

func (ar *AuctionRepository) CreateAuction(
	ctx context.Context,
	auctionEntity *auction_entity.Auction) *internal_error.InternalError {
	auctionEntityMongo := &AuctionEntityMongo{
		Id:          auctionEntity.Id,
		ProductName: auctionEntity.ProductName,
		Category:    auctionEntity.Category,
		Description: auctionEntity.Description,
		Condition:   auctionEntity.Condition,
		Status:      auctionEntity.Status,
		Timestamp:   auctionEntity.Timestamp.Unix(),
	}
	_, err := ar.Collection.InsertOne(ctx, auctionEntityMongo)
	if err != nil {
		logger.Error("Error trying to insert auction", err)
		return internal_error.NewInternalServerError("Error trying to insert auction")
	}

	ar.scheduleAuctionClosing(auctionEntity.Id, auctionEntity.Timestamp)

	return nil
}

func (ar *AuctionRepository) scheduleAuctionClosing(auctionId string, auctionCreatedAt time.Time) {
	duration := getAuctionDuration()

	go func() {
		closeAt := auctionCreatedAt.Add(duration)
		waitFor := time.Until(closeAt)
		if waitFor > 0 {
			timer := time.NewTimer(waitFor)
			defer timer.Stop()
			<-timer.C
		}

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		filter := bson.M{"_id": auctionId, "status": auction_entity.Active}
		update := bson.M{"$set": bson.M{"status": auction_entity.Completed}}
		if _, err := ar.Collection.UpdateOne(ctx, filter, update); err != nil {
			logger.Error("Error trying to close auction", err)
		}
	}()
}

func getAuctionDuration() time.Duration {
	if value := os.Getenv(auctionDurationEnv); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}

	if value := os.Getenv(auctionIntervalEnv); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}

	return 5 * time.Minute
}
