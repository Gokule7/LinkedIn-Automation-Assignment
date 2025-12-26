package messaging

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/sirupsen/logrus"
	"linkedin-automation/internal/stealth"
)

// Message represents a LinkedIn message
type Message struct {
	ProfileURL  string
	RecipientName string
	Content     string
	SentAt      time.Time
	Status      string
}

// Template represents a message template
type Template struct {
	Name    string
	Content string
	Variables []string
}

// Messenger handles LinkedIn messaging
type Messenger struct {
	page        *rod.Page
	logger      *logrus.Logger
	stealth     *stealth.StealthEngine
	rateLimiter *stealth.RateLimiter
	templates   map[string]Template
}

// NewMessenger creates a new messenger
func NewMessenger(page *rod.Page, logger *logrus.Logger, stealthEngine *stealth.StealthEngine, rateLimiter *stealth.RateLimiter) *Messenger {
	return &Messenger{
		page:        page,
		logger:      logger,
		stealth:     stealthEngine,
		rateLimiter: rateLimiter,
		templates:   make(map[string]Template),
	}
}

// SendMessage sends a message to a connection
func (m *Messenger) SendMessage(profileURL, content string) error {
	m.logger.Infof("Sending message to: %s", profileURL)

	// Check rate limits
	if !m.rateLimiter.CanPerformAction() {
		return errors.New("rate limit reached")
	}

	// Navigate to profile
	if err := m.page.Navigate(profileURL); err != nil {
		return fmt.Errorf("failed to navigate to profile: %w", err)
	}

	m.stealth.RandomActionDelay()

	// Wait for page to load
	time.Sleep(2 * time.Second)

	// Click Message button
	if err := m.clickMessageButton(); err != nil {
		return err
	}

	m.stealth.RandomActionDelay()

	// Type message
	if err := m.typeMessage(content); err != nil {
		return err
	}

	m.stealth.RandomActionDelay()

	// Send message
	if err := m.clickSendButton(); err != nil {
		return err
	}

	// Record action
	m.rateLimiter.RecordAction()

	m.logger.Info("Message sent successfully")
	return nil
}

// clickMessageButton finds and clicks the Message button
func (m *Messenger) clickMessageButton() error {
	m.logger.Debug("Looking for Message button")

	// Try different selectors
	selectors := []string{
		"button.pvs-profile-actions__action:has-text('Message')",
		"button[aria-label*='Message']",
		"a.message-anywhere-button",
	}

	var messageButton *rod.Element
	var err error

	for _, selector := range selectors {
		messageButton, err = m.page.Element(selector)
		if err == nil && messageButton != nil {
			break
		}
	}

	if messageButton == nil {
		return errors.New("message button not found - user may not be a connection")
	}

	m.logger.Debug("Clicking Message button")
	if err := m.stealth.HumanClick(messageButton); err != nil {
		return fmt.Errorf("failed to click Message button: %w", err)
	}

	// Wait for message dialog to appear
	time.Sleep(2 * time.Second)

	return nil
}

// typeMessage types the message content
func (m *Messenger) typeMessage(content string) error {
	m.logger.Debug("Typing message content")

	// Find message input
	messageInput, err := m.page.Element("div.msg-form__contenteditable")
	if err != nil {
		return fmt.Errorf("message input not found: %w", err)
	}

	// Click to focus
	if err := m.stealth.HumanClick(messageInput); err != nil {
		return err
	}

	m.stealth.RandomActionDelay()

	// Type message with human-like behavior
	if err := m.stealth.HumanType(messageInput, content); err != nil {
		return fmt.Errorf("failed to type message: %w", err)
	}

	m.logger.Debug("Message typed successfully")
	return nil
}

// clickSendButton clicks the Send button
func (m *Messenger) clickSendButton() error {
	m.logger.Debug("Clicking Send button")

	sendButton, err := m.page.Element("button.msg-form__send-button")
	if err != nil {
		return fmt.Errorf("send button not found: %w", err)
	}

	// Check if button is enabled
	disabled, _ := sendButton.Attribute("disabled")
	if disabled != nil {
		return errors.New("send button is disabled - message may be empty")
	}

	if err := m.stealth.HumanClick(sendButton); err != nil {
		return fmt.Errorf("failed to click Send button: %w", err)
	}

	// Wait for message to be sent
	time.Sleep(2 * time.Second)

	return nil
}

// AddTemplate adds a message template
func (m *Messenger) AddTemplate(name, content string, variables []string) {
	m.templates[name] = Template{
		Name:      name,
		Content:   content,
		Variables: variables,
	}
	m.logger.Debugf("Added template: %s", name)
}

// RenderTemplate renders a template with given variables
func (m *Messenger) RenderTemplate(templateName string, vars map[string]string) (string, error) {
	template, exists := m.templates[templateName]
	if !exists {
		return "", fmt.Errorf("template '%s' not found", templateName)
	}

	content := template.Content

	// Replace variables
	for key, value := range vars {
		placeholder := "{" + key + "}"
		content = strings.ReplaceAll(content, placeholder, value)
	}

	// Check for unreplaced variables
	if strings.Contains(content, "{") && strings.Contains(content, "}") {
		m.logger.Warn("Template contains unreplaced variables")
	}

	return content, nil
}

// SendTemplateMessage sends a message using a template
func (m *Messenger) SendTemplateMessage(profileURL, templateName string, vars map[string]string) error {
	content, err := m.RenderTemplate(templateName, vars)
	if err != nil {
		return err
	}

	return m.SendMessage(profileURL, content)
}

// GetNewConnections checks for newly accepted connections
func (m *Messenger) GetNewConnections() ([]string, error) {
	m.logger.Info("Checking for new connections")

	// Navigate to My Network page
	if err := m.page.Navigate("https://www.linkedin.com/mynetwork/"); err != nil {
		return nil, fmt.Errorf("failed to navigate to My Network: %w", err)
	}

	m.stealth.RandomActionDelay()

	// Wait for page to load
	time.Sleep(2 * time.Second)

	var newConnections []string

	// Find invitation accepted notifications
	notifications, err := m.page.Elements(".mn-invitation-card")
	if err != nil {
		m.logger.Debug("No new connection notifications found")
		return newConnections, nil
	}

	for _, notification := range notifications {
		// Extract profile URL
		linkElement, err := notification.Element("a.mn-connection-card__link")
		if err != nil {
			continue
		}

		profileURL, err := linkElement.Attribute("href")
		if err != nil || profileURL == nil {
			continue
		}

		newConnections = append(newConnections, *profileURL)
	}

	m.logger.Infof("Found %d new connections", len(newConnections))
	return newConnections, nil
}

// SendFollowUpMessages sends follow-up messages to new connections
func (m *Messenger) SendFollowUpMessages(templateName string, vars map[string]string) error {
	m.logger.Info("Sending follow-up messages to new connections")

	newConnections, err := m.GetNewConnections()
	if err != nil {
		return err
	}

	if len(newConnections) == 0 {
		m.logger.Info("No new connections to follow up with")
		return nil
	}

	for _, profileURL := range newConnections {
		if !m.rateLimiter.CanPerformAction() {
			m.logger.Warn("Rate limit reached, stopping follow-up messages")
			break
		}

		m.logger.Infof("Sending follow-up to: %s", profileURL)

		if err := m.SendTemplateMessage(profileURL, templateName, vars); err != nil {
			m.logger.Errorf("Failed to send follow-up message: %v", err)
			continue
		}

		// Add delay between messages
		delay := time.Duration(300+time.Now().UnixNano()%300) * time.Second
		m.logger.Debugf("Waiting %v before next message", delay)
		time.Sleep(delay)
	}

	return nil
}

// GetConversations retrieves recent conversations
func (m *Messenger) GetConversations() ([]string, error) {
	m.logger.Info("Retrieving conversations")

	// Navigate to messaging
	if err := m.page.Navigate("https://www.linkedin.com/messaging/"); err != nil {
		return nil, err
	}

	m.stealth.RandomActionDelay()

	var conversations []string

	// Find conversation items
	items, err := m.page.Elements(".msg-conversation-listitem")
	if err != nil {
		return conversations, nil
	}

	for _, item := range items {
		// Extract conversation ID or profile URL
		linkElement, err := item.Element("a")
		if err != nil {
			continue
		}

		href, err := linkElement.Attribute("href")
		if err != nil || href == nil {
			continue
		}

		conversations = append(conversations, *href)
	}

	m.logger.Infof("Found %d conversations", len(conversations))
	return conversations, nil
}
