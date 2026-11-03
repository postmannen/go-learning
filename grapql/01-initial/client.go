package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// simulateClient acts like any ordinary GraphQL client. Query documents
// are static strings; values are passed as GraphQL variables instead of
// being interpolated into the query with sprintf.
func simulateClient(endpoint string) error {
	// ids := []string{"1", "2", "3", "4", "5"}
	// for _, id := range ids {
	// 	const byID = `query ($id: ID!) { student(id: $id) { name program credits email } }`
	// 	if err := runQuery(endpoint, byID, map[string]any{"id": id}); err != nil {
	// 		return err
	// 	}
	// }

	{
		// Search by mail address.
		const byEmail = `query ($email: String!) { studentByEmail(email: $email) { id name program credits } }`
		if err := runQuery(endpoint, byEmail, map[string]any{"email": "janne@uni.no"}); err != nil {
			return err
		}
	}

	{
		// Search by name.
		const byName = `query ($name: String!) { studentByName(name: $name) { id email program credits } }`
		if err := runQuery(endpoint, byName, map[string]any{"name": "Ingrid Li"}); err != nil {
			return err
		}
	}

	return nil
}

// runQuery POSTs a single GraphQL query document and its variables and
// prints the result.
func runQuery(endpoint, query string, variables map[string]any) error {
	body, err := json.Marshal(map[string]any{"query": query, "variables": variables})
	if err != nil {
		return err
	}

	resp, err := http.Post(endpoint, "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	var pretty bytes.Buffer
	if err := json.Indent(&pretty, respBody, "", "  "); err != nil {
		return err
	}

	fmt.Printf("POST %s\nquery: %s\nvariables: %v\n%s\n\n", endpoint, query, variables, pretty.String())
	return nil
}
