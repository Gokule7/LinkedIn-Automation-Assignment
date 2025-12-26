package stealth

import (
	"math/rand"
	"time"

	"github.com/go-rod/rod"
	"github.com/sirupsen/logrus"
)

// BrowserFingerprint masks browser automation signatures
type BrowserFingerprint struct {
	page   *rod.Page
	logger *logrus.Logger
}

// NewBrowserFingerprint creates a new fingerprint masker
func NewBrowserFingerprint(page *rod.Page, logger *logrus.Logger) *BrowserFingerprint {
	return &BrowserFingerprint{
		page:   page,
		logger: logger,
	}
}

// ApplyMasking applies anti-detection techniques to the browser
func (bf *BrowserFingerprint) ApplyMasking() error {
	bf.logger.Info("Applying browser fingerprint masking")

	// Hide webdriver property
	if err := bf.hideWebDriver(); err != nil {
		bf.logger.Warnf("Failed to hide webdriver: %v", err)
	}

	// Randomize navigator properties
	if err := bf.randomizeNavigator(); err != nil {
		bf.logger.Warnf("Failed to randomize navigator: %v", err)
	}

	// Override permissions
	if err := bf.overridePermissions(); err != nil {
		bf.logger.Warnf("Failed to override permissions: %v", err)
	}

	// Add random plugins
	if err := bf.addRandomPlugins(); err != nil {
		bf.logger.Warnf("Failed to add plugins: %v", err)
	}

	bf.logger.Info("Browser fingerprint masking applied")
	return nil
}

// hideWebDriver removes the webdriver property
func (bf *BrowserFingerprint) hideWebDriver() error {
	script := `
		Object.defineProperty(navigator, 'webdriver', {
			get: () => undefined
		});
	`
	return bf.page.Eval(script).Error
}

// randomizeNavigator randomizes navigator properties
func (bf *BrowserFingerprint) randomizeNavigator() error {
	// Randomize language
	languages := []string{"en-US", "en-GB", "en"}
	lang := languages[rand.Intn(len(languages))]

	// Randomize platform
	platforms := []string{"Win32", "MacIntel", "Linux x86_64"}
	platform := platforms[rand.Intn(len(platforms))]

	script := `
		Object.defineProperty(navigator, 'language', {
			get: () => '` + lang + `'
		});
		Object.defineProperty(navigator, 'languages', {
			get: () => ['` + lang + `', 'en']
		});
		Object.defineProperty(navigator, 'platform', {
			get: () => '` + platform + `'
		});
		Object.defineProperty(navigator, 'hardwareConcurrency', {
			get: () => ` + string(rune(4+rand.Intn(12))) + `
		});
	`
	return bf.page.Eval(script).Error
}

// overridePermissions modifies permission queries
func (bf *BrowserFingerprint) overridePermissions() error {
	script := `
		const originalQuery = window.navigator.permissions.query;
		window.navigator.permissions.query = (parameters) => (
			parameters.name === 'notifications' ?
				Promise.resolve({ state: Notification.permission }) :
				originalQuery(parameters)
		);
	`
	return bf.page.Eval(script).Error
}

// addRandomPlugins adds random plugin data
func (bf *BrowserFingerprint) addRandomPlugins() error {
	script := `
		Object.defineProperty(navigator, 'plugins', {
			get: () => [
				{
					name: 'Chrome PDF Plugin',
					filename: 'internal-pdf-viewer',
					description: 'Portable Document Format'
				},
				{
					name: 'Chrome PDF Viewer',
					filename: 'mhjfbmdgcfjbbpaeojofohoefgiehjai',
					description: ''
				}
			]
		});
	`
	return bf.page.Eval(script).Error
}

// RateLimiter manages action rate limiting
type RateLimiter struct {
	dailyLimit   int
	hourlyLimit  int
	dailyCount   int
	hourlyCount  int
	lastReset    time.Time
	hourReset    time.Time
	logger       *logrus.Logger
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(dailyLimit, hourlyLimit int, logger *logrus.Logger) *RateLimiter {
	now := time.Now()
	return &RateLimiter{
		dailyLimit:  dailyLimit,
		hourlyLimit: hourlyLimit,
		dailyCount:  0,
		hourlyCount: 0,
		lastReset:   now,
		hourReset:   now,
		logger:      logger,
	}
}

// CanPerformAction checks if an action can be performed
func (rl *RateLimiter) CanPerformAction() bool {
	now := time.Now()

	// Reset counters if needed
	if now.Sub(rl.lastReset) >= 24*time.Hour {
		rl.dailyCount = 0
		rl.lastReset = now
		rl.logger.Info("Daily rate limit counter reset")
	}

	if now.Sub(rl.hourReset) >= time.Hour {
		rl.hourlyCount = 0
		rl.hourReset = now
		rl.logger.Info("Hourly rate limit counter reset")
	}

	// Check limits
	if rl.dailyCount >= rl.dailyLimit {
		rl.logger.Warn("Daily rate limit reached")
		return false
	}

	if rl.hourlyCount >= rl.hourlyLimit {
		rl.logger.Warn("Hourly rate limit reached")
		return false
	}

	return true
}

// RecordAction records that an action was performed
func (rl *RateLimiter) RecordAction() {
	rl.dailyCount++
	rl.hourlyCount++
	rl.logger.Debugf("Action recorded. Daily: %d/%d, Hourly: %d/%d",
		rl.dailyCount, rl.dailyLimit, rl.hourlyCount, rl.hourlyLimit)
}

// GetDailyRemaining returns remaining daily actions
func (rl *RateLimiter) GetDailyRemaining() int {
	return rl.dailyLimit - rl.dailyCount
}

// GetHourlyRemaining returns remaining hourly actions
func (rl *RateLimiter) GetHourlyRemaining() int {
	return rl.hourlyLimit - rl.hourlyCount
}

// ActivityScheduler manages activity timing
type ActivityScheduler struct {
	logger *logrus.Logger
}

// NewActivityScheduler creates a new activity scheduler
func NewActivityScheduler(logger *logrus.Logger) *ActivityScheduler {
	return &ActivityScheduler{
		logger: logger,
	}
}

// IsBusinessHours checks if current time is within business hours
func (as *ActivityScheduler) IsBusinessHours() bool {
	now := time.Now()
	hour := now.Hour()
	weekday := now.Weekday()

	// Monday-Friday, 9 AM - 5 PM
	isWeekday := weekday >= time.Monday && weekday <= time.Friday
	isWorkHours := hour >= 9 && hour < 17

	return isWeekday && isWorkHours
}

// GetNextBusinessHour returns when the next business hour starts
func (as *ActivityScheduler) GetNextBusinessHour() time.Time {
	now := time.Now()
	
	// If it's weekend, wait until Monday 9 AM
	if now.Weekday() == time.Saturday {
		return time.Date(now.Year(), now.Month(), now.Day()+2, 9, 0, 0, 0, now.Location())
	} else if now.Weekday() == time.Sunday {
		return time.Date(now.Year(), now.Month(), now.Day()+1, 9, 0, 0, 0, now.Location())
	}

	// If before 9 AM, wait until 9 AM
	if now.Hour() < 9 {
		return time.Date(now.Year(), now.Month(), now.Day(), 9, 0, 0, 0, now.Location())
	}

	// If after 5 PM, wait until next day 9 AM
	if now.Hour() >= 17 {
		nextDay := now.Add(24 * time.Hour)
		if nextDay.Weekday() == time.Saturday {
			nextDay = nextDay.Add(48 * time.Hour) // Skip to Monday
		}
		return time.Date(nextDay.Year(), nextDay.Month(), nextDay.Day(), 9, 0, 0, 0, now.Location())
	}

	return now
}

// WaitForBusinessHours waits until business hours if needed
func (as *ActivityScheduler) WaitForBusinessHours() {
	if !as.IsBusinessHours() {
		nextBusiness := as.GetNextBusinessHour()
		waitDuration := time.Until(nextBusiness)
		as.logger.Infof("Outside business hours. Waiting until %v (in %v)", nextBusiness, waitDuration)
		time.Sleep(waitDuration)
	}
}

// AddRandomBreak adds a random break to simulate human behavior
func (as *ActivityScheduler) AddRandomBreak() {
	// 10% chance of taking a break
	if rand.Float64() < 0.1 {
		breakDuration := time.Duration(5+rand.Intn(15)) * time.Minute
		as.logger.Infof("Taking a random break for %v", breakDuration)
		time.Sleep(breakDuration)
	}
}
