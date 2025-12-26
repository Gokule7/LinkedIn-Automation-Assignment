package search

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/sirupsen/logrus"
	"linkedin-automation/internal/stealth"
)

// SearchCriteria defines search parameters
type SearchCriteria struct {
	Keywords string
	JobTitle string
	Company  string
	Location string
	Page     int
}

// ProfileResult represents a search result
type ProfileResult struct {
	ProfileURL string
	Name       string
	Headline   string
	Location   string
}

// Searcher handles LinkedIn search operations
type Searcher struct {
	page    *rod.Page
	logger  *logrus.Logger
	stealth *stealth.StealthEngine
	visited map[string]bool
}

// NewSearcher creates a new searcher
func NewSearcher(page *rod.Page, logger *logrus.Logger, stealthEngine *stealth.StealthEngine) *Searcher {
	return &Searcher{
		page:    page,
		logger:  logger,
		stealth: stealthEngine,
		visited: make(map[string]bool),
	}
}

// SearchPeople searches for people based on criteria
func (s *Searcher) SearchPeople(criteria SearchCriteria) ([]ProfileResult, error) {
	s.logger.Infof("Searching for people with criteria: %+v", criteria)

	// Build search URL
	searchURL := s.buildSearchURL(criteria)
	s.logger.Debugf("Search URL: %s", searchURL)

	// Navigate to search page
	if err := s.page.Navigate(searchURL); err != nil {
		return nil, fmt.Errorf("failed to navigate to search page: %w", err)
	}

	s.stealth.RandomActionDelay()

	// Wait for results to load
	time.Sleep(3 * time.Second)

	// Scroll to load all results
	if err := s.stealth.HumanScroll(800); err != nil {
		s.logger.Warnf("Failed to scroll: %v", err)
	}

	s.stealth.RandomActionDelay()

	// Extract profile results
	results, err := s.extractProfiles()
	if err != nil {
		return nil, fmt.Errorf("failed to extract profiles: %w", err)
	}

	// Filter duplicates
	uniqueResults := s.filterDuplicates(results)

	s.logger.Infof("Found %d unique profiles", len(uniqueResults))
	return uniqueResults, nil
}

// buildSearchURL constructs the LinkedIn search URL
func (s *Searcher) buildSearchURL(criteria SearchCriteria) string {
	baseURL := "https://www.linkedin.com/search/results/people/"
	params := url.Values{}

	// Build keywords
	keywords := []string{}
	if criteria.Keywords != "" {
		keywords = append(keywords, criteria.Keywords)
	}
	if criteria.JobTitle != "" {
		keywords = append(keywords, criteria.JobTitle)
	}

	if len(keywords) > 0 {
		params.Add("keywords", strings.Join(keywords, " "))
	}

	// Add location
	if criteria.Location != "" {
		params.Add("geoUrn", s.encodeLocation(criteria.Location))
	}

	// Add page
	if criteria.Page > 1 {
		params.Add("page", fmt.Sprintf("%d", criteria.Page))
	}

	return baseURL + "?" + params.Encode()
}

// encodeLocation converts location string to LinkedIn URN
func (s *Searcher) encodeLocation(location string) string {
	// Simplified location encoding - in production, use proper LinkedIn URN
	return url.QueryEscape(location)
}

// extractProfiles extracts profile information from search results
func (s *Searcher) extractProfiles() ([]ProfileResult, error) {
	var results []ProfileResult

	// Find all search result items
	items, err := s.page.Elements(".reusable-search__result-container")
	if err != nil {
		return nil, fmt.Errorf("failed to find search results: %w", err)
	}

	s.logger.Debugf("Found %d search result items", len(items))

	for i, item := range items {
		// Extract profile URL
		linkElement, err := item.Element("a.app-aware-link")
		if err != nil {
			s.logger.Debugf("Skipping item %d: no profile link found", i)
			continue
		}

		profileURL, err := linkElement.Attribute("href")
		if err != nil || profileURL == nil {
			continue
		}

		// Clean URL (remove query parameters)
		cleanURL := s.cleanProfileURL(*profileURL)

		// Extract name
		nameElement, err := item.Element(".entity-result__title-text a span")
		var name string
		if err == nil {
			nameText, _ := nameElement.Text()
			name = strings.TrimSpace(nameText)
		}

		// Extract headline
		headlineElement, err := item.Element(".entity-result__primary-subtitle")
		var headline string
		if err == nil {
			headlineText, _ := headlineElement.Text()
			headline = strings.TrimSpace(headlineText)
		}

		// Extract location
		locationElement, err := item.Element(".entity-result__secondary-subtitle")
		var location string
		if err == nil {
			locationText, _ := locationElement.Text()
			location = strings.TrimSpace(locationText)
		}

		result := ProfileResult{
			ProfileURL: cleanURL,
			Name:       name,
			Headline:   headline,
			Location:   location,
		}

		results = append(results, result)
		s.logger.Debugf("Extracted profile: %s - %s", name, cleanURL)
	}

	return results, nil
}

// cleanProfileURL removes query parameters from profile URL
func (s *Searcher) cleanProfileURL(rawURL string) string {
	// Parse URL
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return rawURL
	}

	// Remove query parameters
	parsedURL.RawQuery = ""
	parsedURL.Fragment = ""

	return parsedURL.String()
}

// filterDuplicates removes duplicate profiles
func (s *Searcher) filterDuplicates(results []ProfileResult) []ProfileResult {
	var unique []ProfileResult

	for _, result := range results {
		if !s.visited[result.ProfileURL] {
			s.visited[result.ProfileURL] = true
			unique = append(unique, result)
		}
	}

	return unique
}

// NavigateToNextPage navigates to the next search results page
func (s *Searcher) NavigateToNextPage() error {
	s.logger.Debug("Navigating to next page")

	// Find next button
	nextButton, err := s.page.Element("button[aria-label='Next']")
	if err != nil {
		return fmt.Errorf("next button not found: %w", err)
	}

	// Check if button is disabled
	disabled, _ := nextButton.Attribute("disabled")
	if disabled != nil {
		return fmt.Errorf("no more pages available")
	}

	// Click next button
	if err := s.stealth.HumanClick(nextButton); err != nil {
		return fmt.Errorf("failed to click next button: %w", err)
	}

	s.stealth.RandomActionDelay()

	// Wait for results to load
	time.Sleep(3 * time.Second)

	return nil
}

// HasNextPage checks if there's a next page
func (s *Searcher) HasNextPage() bool {
	nextButton, err := s.page.Element("button[aria-label='Next']")
	if err != nil {
		return false
	}

	disabled, _ := nextButton.Attribute("disabled")
	return disabled == nil
}

// GetTotalResults gets the total number of search results
func (s *Searcher) GetTotalResults() int {
	resultsElement, err := s.page.Element(".search-results-container h2")
	if err != nil {
		return 0
	}

	text, _ := resultsElement.Text()
	// Parse result count from text like "About 1,234 results"
	// Simplified parsing
	return 0 // Placeholder
}
