// Command semantic-search stores a few sentences in Upstash Vector, and finds the
// ones that are closest in meaning to a question.
//
//	go run ./examples/semantic-search "How do I get my money back?"
package main

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/upstash/vector-go"
)

// The example keeps its vectors in a namespace, apart from the others in the index.
const namespace = "semantic-search-example"

var documents = []vector.UpsertData{
	{Id: "refunds", Data: "Refunds are paid within five days of a return.", Metadata: map[string]any{"topic": "billing"}},
	{Id: "invoices", Data: "Invoices are sent on the first day of the month.", Metadata: map[string]any{"topic": "billing"}},
	{Id: "password", Data: "Reset your password from the login page.", Metadata: map[string]any{"topic": "account"}},
	{Id: "shipping", Data: "Orders are shipped the next business day.", Metadata: map[string]any{"topic": "delivery"}},
}

func main() {
	log.SetFlags(0)
	question := "How do I get my money back?"
	if len(os.Args) > 1 {
		question = strings.Join(os.Args[1:], " ")
	}
	if err := run(question); err != nil {
		log.Fatal(err)
	}
}

func run(question string) error {
	url, token := os.Getenv(vector.UrlEnvProperty), os.Getenv(vector.TokenEnvProperty)
	if url == "" || token == "" {
		return errors.New("set UPSTASH_VECTOR_REST_URL and UPSTASH_VECTOR_REST_TOKEN, see examples/.env.example")
	}
	index := vector.NewIndexWith(vector.Options{
		Url:    url,
		Token:  token,
		Client: &http.Client{Timeout: 10 * time.Second},
	})
	ns := index.Namespace(namespace)

	// The embedding model of the index turns the text into vectors.
	if err := ns.UpsertDataMany(documents); err != nil {
		return fmt.Errorf("failed to upsert: %w", err)
	}
	if err := waitUntilIndexed(index); err != nil {
		return err
	}

	results, err := ns.QueryData(vector.QueryData{
		Data:            question,
		TopK:            2,
		IncludeData:     true,
		IncludeMetadata: true,
		// Set Filter to search only some of the documents, such as `topic = 'billing'`.
	})
	if err != nil {
		return fmt.Errorf("failed to query: %w", err)
	}

	fmt.Println(question)
	for _, result := range results {
		fmt.Printf("%.3f  %s (topic: %v)\n", result.Score, result.Data, result.Metadata["topic"])
	}
	return nil
}

// waitUntilIndexed waits for the new vectors to become available to queries,
// since Upstash Vector is eventually consistent.
func waitUntilIndexed(index *vector.Index) error {
	for range 30 {
		info, err := index.Info()
		if err != nil {
			return fmt.Errorf("failed to get index info: %w", err)
		}
		ns := info.Namespaces[namespace]
		if ns.PendingVectorCount == 0 && ns.VectorCount >= len(documents) {
			return nil
		}
		time.Sleep(time.Second)
	}
	return errors.New("timed out while waiting for the vectors to be indexed")
}
