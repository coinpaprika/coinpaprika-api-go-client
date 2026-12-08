package coinpaprika

import (
	"encoding/json"
	"fmt"
)

// PeopleService is used to get data about people.
//
// Deprecated: the CoinPaprika API no longer serves /v1/people/{id}, so every
// call to GetByID returns a 404 error. This service will be removed in the
// next major version. Person data is still available in the team array of
// Coins.GetByID and in the people array of Search results.
type PeopleService service

// Position represents person position with relation to specific coin.
type Position struct {
	CoinID   *string `json:"coin_id"`
	CoinName *string `json:"coin_name"`
	Position *string `json:"position"`
}

// SocialLink represents a link to social media profile with followers count.
type SocialLink struct {
	URL       *string `json:"url"`
	Followers *int64  `json:"followers"`
}

// Person stores information about a person.
type Person struct {
	ID          *string                 `json:"id"`
	Name        *string                 `json:"name"`
	Position    *string                 `json:"position"`
	TeamsCount  *int64                  `json:"teams_count"`
	Description *string                 `json:"description"`
	Positions   []Position              `json:"positions"`
	Links       map[string][]SocialLink `json:"links"`
}

// GetByID gets person by person id (eg. vitalik-buterin).
//
// Deprecated: the CoinPaprika API no longer serves /v1/people/{id}. Calls
// return a 404 error. This method will be removed in the next major version.
func (s *PeopleService) GetByID(personID string) (person *Person, err error) {
	encodedPersonID, err := encodePathSegment(personID)
	if err != nil {
		return nil, err
	}
	url := fmt.Sprintf("%s/people/%s", baseURL, encodedPersonID)

	body, err := sendGET(s.httpClient, url)
	if err != nil {
		return nil, err
	}

	err = json.Unmarshal(body, &person)
	return person, err
}
