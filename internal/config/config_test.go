package config

import (
	"os"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	// Set required environment variables for testing
	os.Setenv("LINKEDIN_EMAIL", "test@example.com")
	os.Setenv("LINKEDIN_PASSWORD", "testpassword")

	cfg := &Config{
		LinkedIn: LinkedInConfig{
			Email:    "test@example.com",
			Password: "testpassword",
		},
		Limits: LimitsConfig{
			DailyConnections: 50,
		},
		Timing: TimingConfig{
			ActionDelayMin: 1000,
			ActionDelayMax: 5000,
		},
	}

	if err := cfg.Validate(); err != nil {
		t.Errorf("Validation failed: %v", err)
	}
}

func TestValidation(t *testing.T) {
	tests := []struct {
		name    string
		config  *Config
		wantErr bool
	}{
		{
			name: "valid config",
			config: &Config{
				LinkedIn: LinkedInConfig{
					Email:    "test@example.com",
					Password: "password",
				},
				Limits: LimitsConfig{
					DailyConnections: 50,
				},
				Timing: TimingConfig{
					ActionDelayMin: 1000,
					ActionDelayMax: 5000,
				},
			},
			wantErr: false,
		},
		{
			name: "missing email",
			config: &Config{
				LinkedIn: LinkedInConfig{
					Password: "password",
				},
				Limits: LimitsConfig{
					DailyConnections: 50,
				},
				Timing: TimingConfig{
					ActionDelayMin: 1000,
					ActionDelayMax: 5000,
				},
			},
			wantErr: true,
		},
		{
			name: "invalid limits",
			config: &Config{
				LinkedIn: LinkedInConfig{
					Email:    "test@example.com",
					Password: "password",
				},
				Limits: LimitsConfig{
					DailyConnections: 0,
				},
				Timing: TimingConfig{
					ActionDelayMin: 1000,
					ActionDelayMax: 5000,
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
