package auction

import (
    "context"
    "os"
    "testing"
    "time"

    "fullcycle-auction_go/configuration/database/mongodb"
    "fullcycle-auction_go/internal/entity/auction_entity"
    "go.mongodb.org/mongo-driver/bson"
)

// TestAutomaticAuctionClosure validates that an auction is automatically closed
// after the configured AUCTION_INTERVAL.
func TestAutomaticAuctionClosure(t *testing.T) {
    // Ensure a short interval for the test
    _ = os.Setenv("AUCTION_INTERVAL", "200ms")

    // Use env vars to connect to MongoDB; skip if not available
    ctx := context.Background()
    db, err := mongodb.NewMongoDBConnection(ctx)
    if err != nil {
        t.Skip("MongoDB not available, skipping integration test")
        return
    }

    repo := NewAuctionRepository(db)

    auctionEntity, ierr := auction_entity.CreateAuction(
        "Test Product", "Category", "A product description for testing.", auction_entity.New,
    )
    if ierr != nil {
        t.Fatalf("failed to create auction entity: %v", ierr)
    }

    // Insert auction (this schedules the auto-close)
    if ierr := repo.CreateAuction(ctx, auctionEntity); ierr != nil {
        t.Fatalf("failed to insert auction: %v", ierr)
    }

    // Cleanup inserted auction document at the end
    t.Cleanup(func() {
        _, _ = repo.Collection.DeleteOne(ctx, bson.M{"_id": auctionEntity.Id})
    })

    // Wait longer than the interval to allow auto-close to trigger
    time.Sleep(600 * time.Millisecond)

    // Verify auction status is Completed
    stored, ierr := repo.FindAuctionById(ctx, auctionEntity.Id)
    if ierr != nil {
        t.Fatalf("failed to find auction by id: %v", ierr)
    }

    if stored.Status != auction_entity.Completed {
        t.Fatalf("expected auction status to be Completed, got: %v", stored.Status)
    }
}


