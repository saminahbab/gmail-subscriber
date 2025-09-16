package services

import (
	"fmt"
	"gmail-blocker/models"
	"strings"
	"sync"
)

type ClusterService struct {
	clusters map[string]*models.EmailCluster
	mu       sync.RWMutex
}

func NewClusterService() *ClusterService {
	return &ClusterService{
		clusters: make(map[string]*models.EmailCluster),
	}
}

func (cs *ClusterService) ClusterEmails(emails []models.Email) []*models.EmailCluster {
	cs.mu.Lock()
	defer cs.mu.Unlock()

	// Clear existing clusters
	cs.clusters = make(map[string]*models.EmailCluster)

	// Group emails by domain
	domainGroups := make(map[string][]models.Email)
	for _, email := range emails {
		if email.FromDomain != "" {
			domainGroups[email.FromDomain] = append(domainGroups[email.FromDomain], email)
		}
	}

	// Create clusters from domain groups
	for domain, domainEmails := range domainGroups {
		cluster := &models.EmailCluster{
			ID:     generateClusterID(domain),
			Name:   generateClusterName(domain, domainEmails),
			Domain: domain,
			Emails: domainEmails,
			Count:  len(domainEmails),
		}

		// Check if we can unsubscribe from this cluster
		unsubscribeLinks := cs.extractUnsubscribeLinks(domainEmails)
		cluster.CanUnsubscribe = len(unsubscribeLinks) > 0
		cluster.UnsubscribeLinks = unsubscribeLinks

		cs.clusters[cluster.ID] = cluster
	}

	// Convert map to slice
	var clusters []*models.EmailCluster
	for _, cluster := range cs.clusters {
		clusters = append(clusters, cluster)
	}

	return clusters
}

func (cs *ClusterService) GetClusters() []*models.EmailCluster {
	cs.mu.RLock()
	defer cs.mu.RUnlock()

	var clusters []*models.EmailCluster
	for _, cluster := range cs.clusters {
		clusters = append(clusters, cluster)
	}
	return clusters
}

func (cs *ClusterService) GetCluster(clusterID string) (*models.EmailCluster, bool) {
	cs.mu.RLock()
	defer cs.mu.RUnlock()

	cluster, exists := cs.clusters[clusterID]
	return cluster, exists
}

func generateClusterID(domain string) string {
	return fmt.Sprintf("cluster_%s", strings.ReplaceAll(domain, ".", "_"))
}

func generateClusterName(domain string, emails []models.Email) string {
	if len(emails) == 0 {
		return domain
	}

	// Try to extract a common sender name from the emails
	commonNames := make(map[string]int)
	for _, email := range emails {
		// Extract name from "Name <email>" format
		from := email.From
		if strings.Contains(from, "<") {
			name := strings.TrimSpace(strings.Split(from, "<")[0])
			if name != "" && name != domain {
				commonNames[name]++
			}
		}
	}

	// Find most common name
	var bestName string
	var maxCount int
	for name, count := range commonNames {
		if count > maxCount {
			maxCount = count
			bestName = name
		}
	}

	if bestName != "" {
		return fmt.Sprintf("%s (%s)", bestName, domain)
	}

	return domain
}

func (cs *ClusterService) extractUnsubscribeLinks(emails []models.Email) []string {
	linkSet := make(map[string]bool)

	for _, email := range emails {
		// Add links from List-Unsubscribe header
		if email.ListUnsubscribe != "" {
			linkSet[email.ListUnsubscribe] = true
		}

		// Add links from email body
		for _, link := range email.UnsubscribeLinks {
			linkSet[link] = true
		}
	}

	var links []string
	for link := range linkSet {
		links = append(links, link)
	}

	return links
}