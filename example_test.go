package pushee_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	pushee "github.com/pusheedotio/pushee-go"
)

func Example() {
	client := pushee.NewClient(os.Getenv("PUSHEE_API_KEY"))
	ctx := context.Background()

	n, err := client.Notifications.Create(ctx, &pushee.NotificationParams{
		Title:       "Order shipped",
		Body:        "Your order #1042 is on its way.",
		Data:        map[string]any{"order_id": "1042"},
		ExternalIDs: []string{"user-42"},
	}, pushee.WithIdempotencyKey("order-1042-shipped"))

	var apiErr *pushee.APIError
	switch {
	case errors.As(err, &apiErr) && apiErr.StatusCode == 422:
		log.Printf("invalid: %s %v", apiErr.Message, apiErr.Errors)
	case err != nil:
		log.Print(err)
	default:
		fmt.Println(n.ID, n.Status)
	}
}

func ExampleNotificationsService_Iter() {
	client := pushee.NewClient("sk_...")
	it := client.Notifications.Iter(context.Background(), &pushee.NotificationListParams{Status: "sent"})
	for it.Next() {
		n := it.Current()
		fmt.Println(n.ID, n.SentCount)
	}
	if err := it.Err(); err != nil {
		log.Print(err)
	}
}

func ExampleConstructWebhookEvent() {
	secret := os.Getenv("PUSHEE_WEBHOOK_SECRET")
	http.HandleFunc("/pushee", func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if err != nil {
			http.Error(w, "read error", http.StatusBadRequest)
			return
		}
		ev, err := pushee.ConstructWebhookEvent(body, r.Header.Get(pushee.WebhookSignatureHeader), secret)
		if err != nil {
			http.Error(w, "invalid signature", http.StatusBadRequest)
			return
		}
		log.Printf("event %s of type %s", ev.ID, ev.Type)
		w.WriteHeader(http.StatusNoContent)
	})
}

func ExampleIdentityHash() {
	fmt.Println(pushee.IdentityHash("user-42", "secret"))
	// Output: e286b7b944100ab478fe553b39122922de0000aee1d04087dc3e96eefc3a8d47
}
