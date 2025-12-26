package auth

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
	"github.com/sirupsen/logrus"
	"linkedin-automation/internal/stealth"
)

// Authenticator handles LinkedIn authentication
type Authenticator struct {
	page        *rod.Page
	logger      *logrus.Logger
	stealth     *stealth.StealthEngine
	email       string
	password    string
	cookiePath  string
}

// NewAuthenticator creates a new authenticator
func NewAuthenticator(page *rod.Page, logger *logrus.Logger, stealthEngine *stealth.StealthEngine, email, password, cookiePath string) *Authenticator {
	return &Authenticator{
		page:       page,
		logger:     logger,
		stealth:    stealthEngine,
		email:      email,
		password:   password,
		cookiePath: cookiePath,
	}
}

// Login performs LinkedIn login
func (a *Authenticator) Login() error {
	a.logger.Info("Starting LinkedIn authentication")

	// Try to load existing cookies first
	if a.cookiePath != "" {
		if err := a.loadCookies(); err == nil {
			a.logger.Info("Loaded existing session cookies")
			if err := a.page.Navigate("https://www.linkedin.com/feed/"); err == nil {
				a.stealth.RandomActionDelay()
				
				// Verify login by checking for feed
				if a.isLoggedIn() {
					a.logger.Info("Successfully authenticated using saved session")
					return nil
				}
			}
		}
		a.logger.Info("Saved session invalid, performing fresh login")
	}

	// Perform fresh login
	if err := a.performLogin(); err != nil {
		return err
	}

	// Save cookies after successful login
	if a.cookiePath != "" {
		if err := a.saveCookies(); err != nil {
			a.logger.Warnf("Failed to save cookies: %v", err)
		}
	}

	a.logger.Info("Authentication completed successfully")
	return nil
}

// performLogin performs the actual login process
func (a *Authenticator) performLogin() error {
	a.logger.Info("Navigating to LinkedIn login page")

	// Navigate to login page
	if err := a.page.Navigate("https://www.linkedin.com/login"); err != nil {
		return fmt.Errorf("failed to navigate to login page: %w", err)
	}

	a.stealth.RandomActionDelay()

	// Wait for login form
	emailInput, err := a.page.Element("#username")
	if err != nil {
		return fmt.Errorf("failed to find email input: %w", err)
	}

	passwordInput, err := a.page.Element("#password")
	if err != nil {
		return fmt.Errorf("failed to find password input: %w", err)
	}

	// Type email with human-like behavior
	a.logger.Debug("Entering email address")
	if err := a.stealth.HumanType(emailInput, a.email); err != nil {
		return fmt.Errorf("failed to enter email: %w", err)
	}

	a.stealth.RandomActionDelay()

	// Type password with human-like behavior
	a.logger.Debug("Entering password")
	if err := a.stealth.HumanType(passwordInput, a.password); err != nil {
		return fmt.Errorf("failed to enter password: %w", err)
	}

	a.stealth.RandomActionDelay()

	// Find and click login button
	loginButton, err := a.page.Element("button[type='submit']")
	if err != nil {
		return fmt.Errorf("failed to find login button: %w", err)
	}

	a.logger.Debug("Clicking login button")
	if err := a.stealth.HumanClick(loginButton); err != nil {
		return fmt.Errorf("failed to click login button: %w", err)
	}

	// Wait for navigation
	time.Sleep(5 * time.Second)

	// Check for security challenges
	if err := a.handleSecurityChallenges(); err != nil {
		return err
	}

	// Verify successful login
	if !a.isLoggedIn() {
		return errors.New("login verification failed - not authenticated")
	}

	a.logger.Info("Login successful")
	return nil
}

// handleSecurityChallenges detects and handles security challenges
func (a *Authenticator) handleSecurityChallenges() error {
	// Check for 2FA
	twoFAElement, err := a.page.Element("input[name='pin']")
	if err == nil && twoFAElement != nil {
		a.logger.Warn("Two-factor authentication detected")
		return errors.New("2FA detected - manual intervention required")
	}

	// Check for CAPTCHA
	captchaElement, err := a.page.Element(".g-recaptcha")
	if err == nil && captchaElement != nil {
		a.logger.Warn("CAPTCHA detected")
		return errors.New("CAPTCHA detected - manual intervention required")
	}

	// Check for security verification
	verificationElement, err := a.page.Element("#email-pin-challenge")
	if err == nil && verificationElement != nil {
		a.logger.Warn("Email verification challenge detected")
		return errors.New("email verification challenge detected - manual intervention required")
	}

	// Check for unusual activity
	unusualElement, err := a.page.Element("h1")
	if err == nil && unusualElement != nil {
		text, _ := unusualElement.Text()
		if text == "Let's do a quick security check" || text == "Help us protect your account" {
			a.logger.Warn("Security checkpoint detected")
			return errors.New("security checkpoint detected - manual intervention required")
		}
	}

	return nil
}

// isLoggedIn checks if the user is logged in
func (a *Authenticator) isLoggedIn() bool {
	// Check for feed elements
	_, err := a.page.Element(".feed-identity-module")
	if err == nil {
		return true
	}

	// Check for navigation bar
	_, err = a.page.Element("nav.global-nav")
	if err == nil {
		return true
	}

	// Check for profile image
	_, err = a.page.Element(".global-nav__me-photo")
	return err == nil
}

// saveCookies saves session cookies to file
func (a *Authenticator) saveCookies() error {
	a.logger.Debug("Saving session cookies")

	cookies, err := a.page.Cookies([]string{"https://www.linkedin.com"})
	if err != nil {
		return fmt.Errorf("failed to get cookies: %w", err)
	}

	data, err := json.MarshalIndent(cookies, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal cookies: %w", err)
	}

	// Create directory if it doesn't exist
	if err := os.MkdirAll("./data", 0755); err != nil {
		return fmt.Errorf("failed to create data directory: %w", err)
	}

	if err := os.WriteFile(a.cookiePath, data, 0600); err != nil {
		return fmt.Errorf("failed to write cookies file: %w", err)
	}

	a.logger.Info("Session cookies saved successfully")
	return nil
}

// loadCookies loads session cookies from file
func (a *Authenticator) loadCookies() error {
	a.logger.Debug("Loading session cookies")

	data, err := os.ReadFile(a.cookiePath)
	if err != nil {
		return fmt.Errorf("failed to read cookies file: %w", err)
	}

	var cookies []*proto.NetworkCookie
	if err := json.Unmarshal(data, &cookies); err != nil {
		return fmt.Errorf("failed to unmarshal cookies: %w", err)
	}

	if err := a.page.SetCookies(cookies); err != nil {
		return fmt.Errorf("failed to set cookies: %w", err)
	}

	a.logger.Info("Session cookies loaded successfully")
	return nil
}

// Logout performs logout
func (a *Authenticator) Logout() error {
	a.logger.Info("Logging out")

	// Navigate to home
	if err := a.page.Navigate("https://www.linkedin.com"); err != nil {
		return err
	}

	// Click on profile menu
	profileButton, err := a.page.Element(".global-nav__me-photo")
	if err != nil {
		return err
	}

	if err := a.stealth.HumanClick(profileButton); err != nil {
		return err
	}

	a.stealth.RandomActionDelay()

	// Click logout
	logoutButton, err := a.page.Element("a[data-control-name='nav.settings_signout']")
	if err != nil {
		return err
	}

	if err := a.stealth.HumanClick(logoutButton); err != nil {
		return err
	}

	a.logger.Info("Logged out successfully")
	return nil
}
