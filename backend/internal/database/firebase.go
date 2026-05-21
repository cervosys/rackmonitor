package database

import (
	"context"
	"log"
	"os"

	"cloud.google.com/go/firestore"
	firebase "firebase.google.com/go/v4"
	"google.golang.org/api/option"
)

// FirestoreClient wraps the Firestore client and project ID.
type FirestoreClient struct {
	Client    *firestore.Client
	ProjectID string
}

// New initialises the Firebase Admin SDK and returns a Firestore client.
// It reads FIREBASE_CREDENTIALS_FILE from the environment (path to the
// service-account JSON). Falls back to the default credential chain if unset.
func New(ctx context.Context) *FirestoreClient {
	projectID := os.Getenv("FIREBASE_PROJECT_ID")
	if projectID == "" {
		projectID = "racktempmonitor"
	}

	credFile := os.Getenv("FIREBASE_CREDENTIALS_FILE")

	var opts []option.ClientOption
	if credFile != "" {
		opts = append(opts, option.WithCredentialsFile(credFile))
	}

	conf := &firebase.Config{ProjectID: projectID}
	app, err := firebase.NewApp(ctx, conf, opts...)
	if err != nil {
		log.Fatalf("firebase: init app: %v", err)
	}

	client, err := app.Firestore(ctx)
	if err != nil {
		log.Fatalf("firebase: init firestore: %v", err)
	}

	log.Printf("firebase: connected to project %q", projectID)
	return &FirestoreClient{Client: client, ProjectID: projectID}
}
