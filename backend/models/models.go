package models

import "time"

type Email struct {
	ID          string    `json:"id"`
	Subject     string    `json:"subject"`
	From        string    `json:"from"`
	FromDomain  string    `json:"fromDomain"`
	Date        time.Time `json:"date"`
	Body        string    `json:"body"`
	UnsubscribeLinks []string `json:"unsubscribeLinks"`
	ListUnsubscribe  string   `json:"listUnsubscribe"`
}

type EmailCluster struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Domain      string   `json:"domain"`
	Emails      []Email  `json:"emails"`
	Count       int      `json:"count"`
	CanUnsubscribe bool   `json:"canUnsubscribe"`
	UnsubscribeLinks []string `json:"unsubscribeLinks"`
}

type User struct {
	Email        string `json:"email"`
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
}

type UnsubscribeRequest struct {
	ClusterIDs []string `json:"clusterIds"`
}

type UnsubscribeResult struct {
	Success []string `json:"success"`
	Failed  []string `json:"failed"`
	Errors  map[string]string `json:"errors"`
}