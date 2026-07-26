package estatapi

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/hayatok/estat-cli/internal/config"
)

func TestLiveAPIContract(t *testing.T) {
	if os.Getenv("ESTAT_LIVE_TEST") != "1" {
		t.Skip("ESTAT_LIVE_TEST is not set to 1")
	}
	loaded, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Config.AppID == "" {
		t.Skip("e-Stat application ID is not configured")
	}
	client, err := NewClient(ClientOptions{
		AppID:      loaded.Config.AppID,
		UserAgent:  "estat-cli-contract-test",
		MaxRetries: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	response, err := client.SearchTables(ctx, TableSearchOptions{
		Word:  "国勢調査",
		Limit: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if response.Data.SchemaVersion != SchemaVersion {
		t.Fatalf("schema version = %q", response.Data.SchemaVersion)
	}
	if response.Data.Page.Total < 1 || len(response.Data.Tables) != 1 {
		t.Fatalf("unexpected live API response: %#v", response.Data)
	}
	if response.Data.Tables[0].ID == "" {
		t.Fatal("live API returned an empty table ID")
	}
}
