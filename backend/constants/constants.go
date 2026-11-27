
package constants

import "os"

const (
	USER_INDEX = "user"
	POST_INDEX = "post"
	GCS_BUCKET = "socialai2"
)

var (
	ES_URL      = os.Getenv("ES_URL")
	ES_USERNAME = os.Getenv("ES_USERNAME")
	ES_PASSWORD = os.Getenv("ES_PASSWORD")
)

