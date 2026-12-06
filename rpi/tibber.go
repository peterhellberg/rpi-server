package rpi

import (
	"context"
	"time"
)

const tibberGraphQLEndpoint = "https://api.tibber.com/v1-beta/gql"

const tibberCurrentPriceQuery = `{
  viewer {
    home(id: "11995374-1a29-42e4-9087-e512cb1607a6") {
      currentSubscription{
        priceInfo{
          current{
            total
            energy
            tax
          }
        }
      }
    }
  }
}`

type tibberPrice struct {
	Total  float64
	Energy float64
	Tax    float64
}

const tibberTTL = time.Minute

func (s *Server) tibberCurrentPrice(ctx context.Context) (tibberPrice, error) {
	s.tibberMu.Lock()
	if time.Since(s.tibberAt) < tibberTTL {
		cached := s.cachedPrice
		s.tibberMu.Unlock()

		return cached, nil
	}
	s.tibberMu.Unlock()

	var resp struct {
		Viewer struct {
			Home struct {
				CurrentSubscription struct {
					PriceInfo struct {
						Current tibberPrice
					}
				}
			}
		}
	}

	if err := s.graphQL(ctx, tibberCurrentPriceQuery, &resp); err != nil {
		return tibberPrice{}, err
	}

	price := resp.Viewer.Home.CurrentSubscription.PriceInfo.Current

	s.tibberMu.Lock()
	s.cachedPrice = price
	s.tibberAt = time.Now()
	s.tibberMu.Unlock()

	return price, nil
}
