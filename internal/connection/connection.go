package connection

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/sirupsen/logrus"
	"linkedin-automation/internal/stealth"
)

// ConnectionRequest represents a connection request
type ConnectionRequest struct {
	ProfileURL string
	Name       string
	Note       string
	SentAt     time.Time
	Status     string
}

// Manager handles connection requests
type Manager struct {
	page        *rod.Page
	logger      *logrus.Logger
	stealth     *stealth.StealthEngine
	rateLimiter *stealth.RateLimiter
}

// NewManager creates a new connection manager
func NewManager(page *rod.Page, logger *logrus.Logger, stealthEngine *stealth.StealthEngine, rateLimiter *stealth.RateLimiter) *Manager {
	return &Manager{
		page:        page,
		logger:      logger,
		stealth:     stealthEngine,
		rateLimiter: rateLimiter,
	}
}

// SendConnectionRequest sends a connection request to a profile
func (m *Manager) SendConnectionRequest(profileURL, note string) error {
	m.logger.Infof("Sending connection request to: %s", profileURL)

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

	// Find and click Connect button
	if err := m.clickConnectButton(); err != nil {
		return err
	}

	m.stealth.RandomActionDelay()

	// Check if note dialog appeared
	if note != "" {
		if err := m.addNote(note); err != nil {
			m.logger.Warnf("Failed to add note: %v", err)
			// Continue anyway - note is optional
		}
	}

	// Click Send button
	if err := m.clickSendButton(); err != nil {
		return err
	}

	// Record action
	m.rateLimiter.RecordAction()

	m.logger.Info("Connection request sent successfully")
	return nil
}

// clickConnectButton finds and clicks the Connect button
func (m *Manager) clickConnectButton() error {
	m.logger.Debug("Looking for Connect button")

	// Try different selectors for Connect button
	selectors := []string{
		"button[aria-label*='Invite'][aria-label*='connect']",
		"button.pvs-profile-actions__action:has-text('Connect')",
		"button:has-text('Connect')",
	}

	var connectButton *rod.Element
	var err error

	for _, selector := range selectors {
		connectButton, err = m.page.Element(selector)
		if err == nil && connectButton != nil {
			break
		}
	}

	if connectButton == nil {
		// Check if already connected
		if m.isAlreadyConnected() {
			return errors.New("already connected to this profile")
		}

		// Check if connection pending
		if m.isPending() {
			return errors.New("connection request already pending")
		}

		// Check if More button needs to be clicked
		if err := m.clickMoreButton(); err == nil {
			// Try to find Connect in dropdown
			connectButton, err = m.page.Element("div[aria-label*='Connect']")
			if err != nil {
				return errors.New("connect button not found")
			}
		} else {
			return errors.New("connect button not found")
		}
	}

	m.logger.Debug("Clicking Connect button")
	if err := m.stealth.HumanClick(connectButton); err != nil {
		return fmt.Errorf("failed to click Connect button: %w", err)
	}

	return nil
}

// clickMoreButton clicks the More button to reveal additional actions
func (m *Manager) clickMoreButton() error {
	moreButton, err := m.page.Element("button[aria-label='More actions']")
	if err != nil {
		return err
	}

	return m.stealth.HumanClick(moreButton)
}

// addNote adds a personalized note to the connection request
func (m *Manager) addNote(note string) error {
	m.logger.Debug("Adding personalized note")

	// Click "Add a note" button
	addNoteButton, err := m.page.Element("button[aria-label='Add a note']")
	if err != nil {
		// Note dialog might already be open
		m.logger.Debug("Add note button not found, checking if dialog is open")
	} else {
		if err := m.stealth.HumanClick(addNoteButton); err != nil {
			return err
		}
		m.stealth.RandomActionDelay()
	}

	// Find note textarea
	noteTextarea, err := m.page.Element("textarea[name='message']")
	if err != nil {
		return fmt.Errorf("note textarea not found: %w", err)
	}

	// Validate note length (LinkedIn limit is 300 characters)
	if len(note) > 300 {
		note = note[:297] + "..."
		m.logger.Warn("Note truncated to 300 characters")
	}

	// Type note with human-like behavior
	if err := m.stealth.HumanType(noteTextarea, note); err != nil {
		return fmt.Errorf("failed to type note: %w", err)
	}

	m.logger.Debug("Note added successfully")
	return nil
}

// clickSendButton clicks the Send button to send the connection request
func (m *Manager) clickSendButton() error {
	m.logger.Debug("Clicking Send button")

	// Find Send button
	sendButton, err := m.page.Element("button[aria-label='Send invitation']")
	if err != nil {
		// Try alternative selector
		sendButton, err = m.page.Element("button:has-text('Send')")
		if err != nil {
			return fmt.Errorf("send button not found: %w", err)
		}
	}

	// Click Send button
	if err := m.stealth.HumanClick(sendButton); err != nil {
		return fmt.Errorf("failed to click Send button: %w", err)
	}

	// Wait for confirmation
	time.Sleep(2 * time.Second)

	return nil
}

// isAlreadyConnected checks if already connected to the profile
func (m *Manager) isAlreadyConnected() bool {
	// Look for "Message" button which indicates existing connection
	messageButton, err := m.page.Element("button:has-text('Message')")
	if err == nil && messageButton != nil {
		return true
	}

	// Look for connection degree indicator
	connectionDegree, err := m.page.Element(".dist-value")
	if err == nil && connectionDegree != nil {
		text, _ := connectionDegree.Text()
		if strings.Contains(text, "1st") {
			return true
		}
	}

	return false
}

// isPending checks if connection request is pending
func (m *Manager) isPending() bool {
	pendingButton, err := m.page.Element("button[aria-label*='Pending']")
	return err == nil && pendingButton != nil
}

// WithdrawRequest withdraws a pending connection request
func (m *Manager) WithdrawRequest(profileURL string) error {
	m.logger.Infof("Withdrawing connection request for: %s", profileURL)

	// Navigate to profile
	if err := m.page.Navigate(profileURL); err != nil {
		return fmt.Errorf("failed to navigate to profile: %w", err)
	}

	m.stealth.RandomActionDelay()

	// Find Pending button
	pendingButton, err := m.page.Element("button[aria-label*='Pending']")
	if err != nil {
		return errors.New("no pending request found")
	}

	// Click Pending button
	if err := m.stealth.HumanClick(pendingButton); err != nil {
		return err
	}

	m.stealth.RandomActionDelay()

	// Click Withdraw option
	withdrawButton, err := m.page.Element("button:has-text('Withdraw')")
	if err != nil {
		return errors.New("withdraw button not found")
	}

	if err := m.stealth.HumanClick(withdrawButton); err != nil {
		return err
	}

	m.logger.Info("Connection request withdrawn successfully")
	return nil
}

// GetConnectionStatus gets the connection status for a profile
func (m *Manager) GetConnectionStatus(profileURL string) (string, error) {
	if err := m.page.Navigate(profileURL); err != nil {
		return "", err
	}

	m.stealth.RandomActionDelay()

	if m.isAlreadyConnected() {
		return "connected", nil
	}

	if m.isPending() {
		return "pending", nil
	}

	return "not_connected", nil
}

// GetRemainingQuota returns the remaining connection quota
func (m *Manager) GetRemainingQuota() (daily int, hourly int) {
	return m.rateLimiter.GetDailyRemaining(), m.rateLimiter.GetHourlyRemaining()
}
