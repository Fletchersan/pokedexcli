package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/Fletchersan/pokedexcli/commands/internal/pokecache"
)

const BaseAPIUrl string = "https://pokeapi.co/api/v2/"

type PokemonStat struct {
	BaseStat int64 `json:"base_stat"`
	Effort   int64 `json:"effort"`
	Stat     struct {
		Name string `json:"name"`
		Url  string `json:"url"`
	} `json:"stat"`
}

type Pokemon struct {
	Name           string `json:"name"`
	URL            string `json:"url"`
	BaseExperience int64  `json:"base_experience"`
	Height         int64  `json:"height"`
	Weight         int64  `json:"weight"`
	Stats          []PokemonStat
}

type PokemonEncounters struct {
	Pokemon Pokemon `json:"pokemon"`
}

type LocationArea struct {
	Name       string              `json:"name"`
	URL        string              `json:"url"`
	Encounters []PokemonEncounters `json:"pokemon_encounters"`
}

type LocationResponse struct {
	Count    int            `json:"count"`
	Next     *string        `json:"next"`
	Previous *string        `json:"previous"`
	Results  []LocationArea `json:"results"`
}

func fetchAndCache(url string, cache *pokecache.Cache) ([]byte, error) {
	if cache != nil {
		if cachedData, ok := cache.Get(url); ok {
			return cachedData, nil
		}
	}

	res, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	bodyBytes, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	if cache != nil {
		cache.Add(url, bodyBytes)
	}

	return bodyBytes, nil
}

func GetLocation[T LocationResponse | LocationArea](customURL *string, areaName *string, cache *pokecache.Cache) (T, error) {
	var zero T

	url := BaseAPIUrl + "location-area/"
	if areaName != nil {
		url += *areaName + "/"
	} else if customURL != nil {
		url = *customURL
	}

	bodyBytes, err := fetchAndCache(url, cache)
	if err != nil {
		return zero, err
	}

	var result T
	err = json.Unmarshal(bodyBytes, &result)
	return result, err
}

// func GetLocationAreas(customURL *string, area_name *string, cache *pokecache.Cache) (LocationResponse, error) {
// 	locationAPIUrl := BaseAPIUrl + "location-area/"
// 	if area_name != nil {
// 		locationAPIUrl += *area_name
// 	}
// 	if customURL != nil {
// 		locationAPIUrl = *customURL
// 	}
// 	if cache != nil {
// 		val, ok := cache.Get(locationAPIUrl)
// 		if ok {
// 			// unmarshal response
// 			var location LocationResponse
// 			err := json.Unmarshal(val, &location)
// 			if err == nil {
// 				return location, nil
// 			}
// 		}
// 	}
// 	// Fetch from API
// 	res, err := http.Get(locationAPIUrl)
// 	if err != nil {
// 		return LocationResponse{}, err
// 	}
// 	defer res.Body.Close()
// 	var location LocationResponse
// 	err = json.NewDecoder(res.Body).Decode(&location)
// 	if err != nil {
// 		return LocationResponse{}, err
// 	}
// 	if cache != nil {
// 		jsonified_response, err := json.Marshal(location)
// 		if err != nil {
// 			log.Printf("ERROR: Failed to marshal response: %v", err)
// 		} else {
// 			cache.Add(locationAPIUrl, jsonified_response)
// 		}
// 	}
// 	return location, nil
// }

func GetPokemon(name string, cache *pokecache.Cache) (Pokemon, error) {
	url := BaseAPIUrl + "pokemon/" + name
	bodyBytes, err := fetchAndCache(url, cache)
	if err != nil {
		return Pokemon{}, err
	}
	var result Pokemon
	err = json.Unmarshal(bodyBytes, &result)
	if err != nil {
		return Pokemon{}, err
	}
	return result, nil
}
