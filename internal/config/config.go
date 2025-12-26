package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
	"gopkg.in/yaml.v3"
)

// Config holds all application configuration
type Config struct {
	LinkedIn   LinkedInConfig   `yaml:"linkedin"`
	Browser    BrowserConfig    `yaml:"browser"`
	Stealth    StealthConfig    `yaml:"stealth"`
	Limits     LimitsConfig     `yaml:"limits"`
	Timing     TimingConfig     `yaml:"timing"`
	Persistence PersistenceConfig `yaml:"persistence"`
	Logging    LoggingConfig    `yaml:"logging"`
}

type LinkedInConfig struct {
	Email    string `yaml:"email"`
	Password string `yaml:"password"`
}

type BrowserConfig struct {
	Headless  bool   `yaml:"headless"`
	UserAgent string `yaml:"user_agent"`
	Viewport  struct {
		Width  int `yaml:"width"`
		Height int `yaml:"height"`
	} `yaml:"viewport"`
	Path string `yaml:"path"`
}

type StealthConfig struct {
	MouseMovement struct {
		BezierPoints         int     `yaml:"bezier_points"`
		SpeedVariance        float64 `yaml:"speed_variance"`
		OvershootProbability float64 `yaml:"overshoot_probability"`
	} `yaml:"mouse_movement"`
	Typing struct {
		TypoProbability    float64 `yaml:"typo_probability"`
		BackspaceDelayMin  int     `yaml:"backspace_delay_min"`
		BackspaceDelayMax  int     `yaml:"backspace_delay_max"`
	} `yaml:"typing"`
	Scrolling struct {
		SpeedMin              int     `yaml:"speed_min"`
		SpeedMax              int     `yaml:"speed_max"`
		ScrollBackProbability float64 `yaml:"scroll_back_probability"`
	} `yaml:"scrolling"`
}

type LimitsConfig struct {
	DailyConnections  int `yaml:"daily_connections"`
	HourlyConnections int `yaml:"hourly_connections"`
	DailyMessages     int `yaml:"daily_messages"`
	HourlyMessages    int `yaml:"hourly_messages"`
}

type TimingConfig struct {
	ActionDelayMin   int `yaml:"action_delay_min"`
	ActionDelayMax   int `yaml:"action_delay_max"`
	TypingDelayMin   int `yaml:"typing_delay_min"`
	TypingDelayMax   int `yaml:"typing_delay_max"`
	PageLoadTimeout  int `yaml:"page_load_timeout"`
}

type PersistenceConfig struct {
	DBPath     string `yaml:"db_path"`
	CookiePath string `yaml:"cookie_path"`
}

type LoggingConfig struct {
	Level  string `yaml:"level"`
	File   string `yaml:"file"`
	Format string `yaml:"format"`
}

// Load loads configuration from YAML file and environment variables
func Load(configPath string) (*Config, error) {
	// Load environment variables
	_ = godotenv.Load()

	// Load YAML config
	var cfg Config
	if configPath != "" {
		data, err := os.ReadFile(configPath)
		if err != nil {
			return nil, fmt.Errorf("failed to read config file: %w", err)
		}

		if err := yaml.Unmarshal(data, &cfg); err != nil {
			return nil, fmt.Errorf("failed to parse config file: %w", err)
		}
	}

	// Override with environment variables
	if email := os.Getenv("LINKEDIN_EMAIL"); email != "" {
		cfg.LinkedIn.Email = email
	}
	if password := os.Getenv("LINKEDIN_PASSWORD"); password != "" {
		cfg.LinkedIn.Password = password
	}
	if headless := os.Getenv("HEADLESS"); headless != "" {
		cfg.Browser.Headless = headless == "true"
	}
	if browserPath := os.Getenv("BROWSER_PATH"); browserPath != "" {
		cfg.Browser.Path = browserPath
	}
	if dbPath := os.Getenv("DB_PATH"); dbPath != "" {
		cfg.Persistence.DBPath = dbPath
	}
	if logLevel := os.Getenv("LOG_LEVEL"); logLevel != "" {
		cfg.Logging.Level = logLevel
	}
	if logFile := os.Getenv("LOG_FILE"); logFile != "" {
		cfg.Logging.File = logFile
	}

	// Parse timing overrides
	if minDelay := os.Getenv("MIN_ACTION_DELAY"); minDelay != "" {
		if val, err := strconv.Atoi(minDelay); err == nil {
			cfg.Timing.ActionDelayMin = val
		}
	}
	if maxDelay := os.Getenv("MAX_ACTION_DELAY"); maxDelay != "" {
		if val, err := strconv.Atoi(maxDelay); err == nil {
			cfg.Timing.ActionDelayMax = val
		}
	}

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return &cfg, nil
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	if c.LinkedIn.Email == "" {
		return fmt.Errorf("LinkedIn email is required")
	}
	if c.LinkedIn.Password == "" {
		return fmt.Errorf("LinkedIn password is required")
	}
	if c.Limits.DailyConnections <= 0 {
		return fmt.Errorf("daily connection limit must be positive")
	}
	if c.Timing.ActionDelayMin < 0 || c.Timing.ActionDelayMax < c.Timing.ActionDelayMin {
		return fmt.Errorf("invalid action delay configuration")
	}
	return nil
}

// GetRandomDelay returns a random delay between min and max
func (c *Config) GetRandomDelay(min, max int) time.Duration {
	if min >= max {
		return time.Duration(min) * time.Millisecond
	}
	delay := min + int(time.Now().UnixNano()%int64(max-min))
	return time.Duration(delay) * time.Millisecond
}
