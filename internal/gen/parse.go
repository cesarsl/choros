package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type rawISO3166_1 struct {
	Items []struct {
		Alpha2       string `json:"alpha_2"`
		Alpha3       string `json:"alpha_3"`
		Name         string `json:"name"`
		CommonName   string `json:"common_name"`
		OfficialName string `json:"official_name"`
		Numeric      string `json:"numeric"`
	} `json:"3166-1"`
}
type rawISO3166_2 struct {
	Items []struct {
		Code   string `json:"code"`
		Name   string `json:"name"`
		Type   string `json:"type"`
		Parent string `json:"parent"`
	} `json:"3166-2"`
}
type rawISO3166_3 struct {
	Items []struct {
		Alpha2         string `json:"alpha_2"`
		Alpha3         string `json:"alpha_3"`
		Alpha4         string `json:"alpha_4"`
		Name           string `json:"name"`
		Numeric        string `json:"numeric"`
		WithdrawalDate string `json:"withdrawal_date"`
		Comment        string `json:"comment"`
	} `json:"3166-3"`
}
type rawISO4217 struct {
	Items []struct {
		Alpha3  string `json:"alpha_3"`
		Name    string `json:"name"`
		Numeric string `json:"numeric"`
	} `json:"4217"`
}
type rawISO639_2 struct {
	Items []struct {
		Alpha2        string `json:"alpha_2"`
		Alpha3        string `json:"alpha_3"`
		Bibliographic string `json:"bibliographic"`
		Name          string `json:"name"`
	} `json:"639-2"`
}
type rawISO639_3 struct {
	Items []struct {
		Alpha2 string `json:"alpha_2"`
		Alpha3 string `json:"alpha_3"`
		Name   string `json:"name"`
		Scope  string `json:"scope"`
		Type   string `json:"type"`
	} `json:"639-3"`
}
type rawISO15924 struct {
	Items []struct {
		Alpha4  string `json:"alpha_4"`
		Name    string `json:"name"`
		Numeric string `json:"numeric"`
	} `json:"15924"`
}
type coordPair struct {
	Lat float64
	Lon float64
}

func readJSONFile(path string, target any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	if err := json.Unmarshal(b, target); err != nil {
		return fmt.Errorf("unmarshal %s: %w", path, err)
	}
	return nil
}
