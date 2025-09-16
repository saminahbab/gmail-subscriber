package services

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"

	"gmail-blocker/models"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/gmail/v1"
	"google.golang.org/api/option"
)

type tokenTransport struct {
	token string
}

func (t *tokenTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req.Header.Set("Authorization", "Bearer "+t.token)
	return http.DefaultTransport.RoundTrip(req)
}

type GmailService struct {
	config *oauth2.Config
	users  map[string]*models.User
	mu     sync.RWMutex
}

func NewGmailService() *GmailService {
	clientID := os.Getenv("GOOGLE_CLIENT_ID")
	if clientID == "" {
		clientID = "your-client-id-here"
	}

	clientSecret := os.Getenv("GOOGLE_CLIENT_SECRET")
	if clientSecret == "" {
		clientSecret = "your-client-secret-here"
	}

	config := &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURL:  "http://localhost:3000",
		Scopes: []string{
			gmail.GmailReadonlyScope,
			gmail.GmailModifyScope,
		},
		Endpoint: google.Endpoint,
	}

	return &GmailService{
		config: config,
		users:  make(map[string]*models.User),
	}
}

func (gs *GmailService) GetAuthURL(state string) string {
	return gs.config.AuthCodeURL(state, oauth2.AccessTypeOffline)
}

func (gs *GmailService) HandleCallback(code string) (*models.User, error) {
	token, err := gs.config.Exchange(context.Background(), code)
	if err != nil {
		return nil, fmt.Errorf("failed to exchange code: %v", err)
	}

	client := gs.config.Client(context.Background(), token)
	service, err := gmail.NewService(context.Background(), option.WithHTTPClient(client))
	if err != nil {
		return nil, fmt.Errorf("failed to create Gmail service: %v", err)
	}

	profile, err := service.Users.GetProfile("me").Do()
	if err != nil {
		return nil, fmt.Errorf("failed to get user profile: %v", err)
	}

	user := &models.User{
		Email:        profile.EmailAddress,
		AccessToken:  token.AccessToken,
		RefreshToken: token.RefreshToken,
	}

	gs.mu.Lock()
	gs.users[user.Email] = user
	gs.mu.Unlock()

	return user, nil
}

func (gs *GmailService) FetchEmailsWithToken(accessToken, userEmail string, days int) ([]models.Email, error) {
	// Create HTTP client with the token in Authorization header
	client := &http.Client{
		Transport: &tokenTransport{
			token: accessToken,
		},
	}

	service, err := gmail.NewService(context.Background(), option.WithHTTPClient(client))
	if err != nil {
		return nil, fmt.Errorf("failed to create Gmail service: %v", err)
	}

	// Calculate date range
	since := time.Now().AddDate(0, 0, -days).Unix()
	query := fmt.Sprintf("after:%d", since)

	// Get message list
	listCall := service.Users.Messages.List("me").Q(query).MaxResults(500)
	messages, err := listCall.Do()
	if err != nil {
		return nil, fmt.Errorf("failed to list messages: %v", err)
	}

	var emails []models.Email
	for _, msg := range messages.Messages {
		email, err := gs.fetchEmailDetails(service, msg.Id)
		if err != nil {
			log.Printf("Failed to fetch email %s: %v", msg.Id, err)
			continue
		}
		emails = append(emails, *email)
	}

	return emails, nil
}

func (gs *GmailService) FetchEmails(userEmail string, days int) ([]models.Email, error) {
	gs.mu.RLock()
	user, exists := gs.users[userEmail]
	gs.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("user not authenticated")
	}

	token := &oauth2.Token{
		AccessToken:  user.AccessToken,
		RefreshToken: user.RefreshToken,
	}

	client := gs.config.Client(context.Background(), token)
	service, err := gmail.NewService(context.Background(), option.WithHTTPClient(client))
	if err != nil {
		return nil, fmt.Errorf("failed to create Gmail service: %v", err)
	}

	// Calculate date range
	since := time.Now().AddDate(0, 0, -days).Unix()
	query := fmt.Sprintf("after:%d", since)

	// Get message list
	listCall := service.Users.Messages.List("me").Q(query).MaxResults(500)
	messages, err := listCall.Do()
	if err != nil {
		return nil, fmt.Errorf("failed to list messages: %v", err)
	}

	var emails []models.Email
	for _, msg := range messages.Messages {
		email, err := gs.fetchEmailDetails(service, msg.Id)
		if err != nil {
			log.Printf("Failed to fetch email %s: %v", msg.Id, err)
			continue
		}
		emails = append(emails, *email)
	}

	return emails, nil
}

func (gs *GmailService) fetchEmailDetails(service *gmail.Service, messageID string) (*models.Email, error) {
	msg, err := service.Users.Messages.Get("me", messageID).Do()
	if err != nil {
		return nil, err
	}

	email := &models.Email{
		ID: messageID,
	}

	// Parse headers
	for _, header := range msg.Payload.Headers {
		switch header.Name {
		case "Subject":
			email.Subject = header.Value
		case "From":
			email.From = header.Value
			email.FromDomain = extractDomain(header.Value)
		case "Date":
			if date, err := time.Parse(time.RFC1123Z, header.Value); err == nil {
				email.Date = date
			}
		case "List-Unsubscribe":
			email.ListUnsubscribe = header.Value
		}
	}

	// Get body and extract unsubscribe links
	body := extractBody(msg.Payload)
	email.Body = body
	email.UnsubscribeLinks = extractUnsubscribeLinks(body, email.ListUnsubscribe)

	return email, nil
}

func extractDomain(fromHeader string) string {
	// Extract email address from "Name <email@domain.com>" format
	re := regexp.MustCompile(`<([^>]+)>|([^\s<>]+@[^\s<>]+)`)
	matches := re.FindStringSubmatch(fromHeader)
	var emailAddr string
	if len(matches) > 1 && matches[1] != "" {
		emailAddr = matches[1]
	} else if len(matches) > 2 && matches[2] != "" {
		emailAddr = matches[2]
	}

	// Extract domain
	if strings.Contains(emailAddr, "@") {
		parts := strings.Split(emailAddr, "@")
		return parts[1]
	}
	return ""
}

func extractBody(payload *gmail.MessagePart) string {
	if payload.Body.Data != "" {
		return payload.Body.Data
	}

	var body strings.Builder
	for _, part := range payload.Parts {
		if part.MimeType == "text/plain" || part.MimeType == "text/html" {
			if part.Body.Data != "" {
				body.WriteString(part.Body.Data)
			}
		}
	}
	return body.String()
}

func extractUnsubscribeLinks(body, listUnsubscribe string) []string {
	var links []string

	// Extract from List-Unsubscribe header
	if listUnsubscribe != "" {
		re := regexp.MustCompile(`<(https?://[^>]+)>`)
		matches := re.FindAllStringSubmatch(listUnsubscribe, -1)
		for _, match := range matches {
			if len(match) > 1 {
				links = append(links, match[1])
			}
		}
	}

	// Extract from body
	re := regexp.MustCompile(`https?://[^\s<>"']+(?:unsubscribe|opt-out|remove)[^\s<>"']*`)
	bodyMatches := re.FindAllString(body, -1)
	links = append(links, bodyMatches...)

	// Remove duplicates
	seen := make(map[string]bool)
	var unique []string
	for _, link := range links {
		if !seen[link] {
			seen[link] = true
			unique = append(unique, link)
		}
	}

	return unique
}

func (gs *GmailService) Unsubscribe(links []string) error {
	// Simple HTTP GET to unsubscribe links
	client := &http.Client{Timeout: 10 * time.Second}

	for _, link := range links {
		resp, err := client.Get(link)
		if err != nil {
			log.Printf("Failed to unsubscribe via %s: %v", link, err)
			continue
		}
		resp.Body.Close()
	}

	return nil
}