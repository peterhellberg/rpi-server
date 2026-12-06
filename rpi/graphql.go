package rpi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

func (s *Server) graphQL(ctx context.Context, query string, resp any) error {
	body, err := json.Marshal(struct {
		Query string `json:"query"`
	}{
		Query: query,
	})
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tibberGraphQLEndpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.tibberToken)

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	var response struct {
		Data   json.RawMessage `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}

	if err := json.NewDecoder(res.Body).Decode(&response); err != nil {
		if res.StatusCode != http.StatusOK {
			return fmt.Errorf("tibber: status %d", res.StatusCode)
		}

		return err
	}

	if len(response.Errors) > 0 {
		return errors.New(response.Errors[0].Message)
	}

	if len(response.Data) == 0 {
		return errors.New("tibber: empty data")
	}

	return json.Unmarshal(response.Data, resp)
}
