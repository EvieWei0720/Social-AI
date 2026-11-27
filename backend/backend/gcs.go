package backend

import (
    "context"
    "fmt"
    "io"

    "socialai2/constants"

    "cloud.google.com/go/storage"
)

var (
    GCSBackend *GoogleCloudStorageBackend
)

type GoogleCloudStorageBackend struct {
    client *storage.Client
    bucket string
}

func InitGCSBackend() {
    client, err := storage.NewClient(context.Background())
    if err != nil {
        panic(err)
    }

    GCSBackend = &GoogleCloudStorageBackend{
        client: client,
        bucket: constants.GCS_BUCKET,
    }
}

func (backend *GoogleCloudStorageBackend) SaveToGCS(r io.Reader, objectName string) (string, error) {
    // r is the uploaded file
	ctx := context.Background()
    object := backend.client.Bucket(backend.bucket).Object(objectName) // get bucket path
    wc := object.NewWriter(ctx)
    if _, err := io.Copy(wc, r); err != nil {// copy the file to GCP's bucket
        return "", err
    }
    if err := wc.Close(); err != nil {
        return "", err
    }

    if err := object.ACL().Set(ctx, storage.AllUsers, storage.RoleReader); err != nil {
        return "", err
    } // make sure everyone from the internet can read this object with URL

    attrs, err := object.Attrs(ctx) // get URL 
    if err != nil {
        return "", err
    }

    fmt.Printf("File is saved to GCS: %s\n", attrs.MediaLink)
    return attrs.MediaLink, nil // only return the file's URL, not the exact file
}
