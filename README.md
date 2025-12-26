# LinkedIn Automation Tool

> ⚠️ **CRITICAL DISCLAIMER: EDUCATIONAL PURPOSE ONLY**
>
> This project is designed exclusively for technical evaluation and educational purposes. It demonstrates advanced browser automation concepts and anti-detection techniques in a controlled environment.
>
> **DO NOT USE THIS TOOL ON REAL LINKEDIN ACCOUNTS**
>
> Using automation tools violates LinkedIn's Terms of Service and may result in:
> - Permanent account bans
> - Legal action
> - Loss of professional network
>
> This tool exists solely to demonstrate technical capabilities and automation engineering skills.

A comprehensive Go-based LinkedIn automation tool built with the Rod library, showcasing advanced browser automation capabilities, human-like behavior simulation, and sophisticated anti-bot detection techniques.

## 🎯 Project Overview

This proof-of-concept demonstrates:

- **Advanced Browser Automation**: Seamless interaction with LinkedIn using Rod library
- **Anti-Detection Mechanisms**: 8+ stealth techniques to simulate human behavior
- **Clean Go Architecture**: Modular, maintainable code following best practices
- **State Persistence**: SQLite database for tracking activities
- **Intelligent Rate Limiting**: Respect daily and hourly quotas
- **Activity Scheduling**: Operate during business hours only

## 📋 Table of Contents

- [Features](#-features)
- [Architecture](#-architecture)
- [Anti-Detection Techniques](#-anti-detection-techniques)
- [Installation](#-installation)
- [Configuration](#-configuration)
- [Usage](#-usage)
- [Project Structure](#-project-structure)
- [Development](#-development)
- [Troubleshooting](#-troubleshooting)
- [License](#-license)

## ✨ Features

### Core Functionality

#### Authentication System
- Login using credentials from environment variables
- Detect and handle login failures gracefully
- Identify security checkpoints (2FA, CAPTCHA)
- Persist session cookies for seamless reuse

#### Search & Targeting
- Search users by job title, company, location, keywords
- Parse and collect profile URLs efficiently
- Handle pagination across search results
- Implement duplicate profile detection

#### Connection Requests
- Navigate to user profiles programmatically
- Click Connect button with precise targeting
- Send personalized notes within character limits
- Track sent requests and enforce daily limits

#### Messaging System
- Detect newly accepted connections
- Send follow-up messages automatically
- Support templates with dynamic variables
- Maintain comprehensive message tracking

## 🏗 Architecture

The project follows a clean, modular architecture:

```
linkedin-automation/
├── cmd/
│   └── linkedin-automation/    # Main application entry point
│       └── main.go
├── internal/
│   ├── auth/                   # Authentication logic
│   ├── config/                 # Configuration management
│   ├── connection/             # Connection request handling
│   ├── logger/                 # Structured logging
│   ├── messaging/              # Messaging functionality
│   ├── persistence/            # Database operations
│   ├── search/                 # Search functionality
│   └── stealth/                # Anti-detection mechanisms
├── data/                       # Database and cookies (generated)
├── logs/                       # Log files (generated)
├── config.yaml                 # Configuration file
├── .env.example                # Environment variables template
├── go.mod                      # Go module dependencies
└── README.md                   # This file
```

### Package Responsibilities

- **auth**: Handles LinkedIn authentication, session management, security challenge detection
- **config**: Configuration loading from YAML and environment variables
- **connection**: Manages connection requests, status tracking, quota enforcement
- **logger**: Structured logging with multiple output formats
- **messaging**: Message sending, template rendering, follow-up automation
- **persistence**: SQLite database operations for state tracking
- **search**: Profile search, pagination, result extraction
- **stealth**: Anti-detection techniques, fingerprint masking, rate limiting

## 🛡 Anti-Detection Techniques

This project implements **8+ sophisticated stealth techniques**:

### ✅ Mandatory Techniques

1. **Human-like Mouse Movement** (Bézier Curves)
   - Implements Bézier curves with variable speed
   - Natural overshoot and micro-corrections
   - Avoids straight-line trajectories

2. **Randomized Timing Patterns**
   - Realistic, randomized delays between actions
   - Variable think time and scroll speed
   - Mimics human cognitive processing

3. **Browser Fingerprint Masking**
   - Modifies user agent strings
   - Adjusts viewport dimensions
   - Disables automation flags (`navigator.webdriver`)
   - Randomizes browser properties

### ✅ Additional Techniques

4. **Random Scrolling Behavior**
   - Variable scroll speeds with acceleration/deceleration
   - Occasional scroll-back movements
   - Viewport-aware scrolling patterns

5. **Realistic Typing Simulation**
   - Variable keystroke intervals
   - Occasional typos with corrections
   - Backspace patterns and rhythm variations

6. **Mouse Hovering & Movement**
   - Random hover events over elements
   - Natural cursor wandering
   - Realistic movement patterns during interactions

7. **Activity Scheduling**
   - Operates only during business hours (Mon-Fri, 9 AM - 5 PM)
   - Implements realistic break patterns
   - Varies daily activity windows

8. **Rate Limiting & Throttling**
   - Enforces connection request quotas
   - Spaces out messaging intervals
   - Implements cooldown periods
   - Tracks daily/hourly action limits

## 🚀 Installation

### Prerequisites

- Go 1.21 or higher
- Google Chrome or Chromium browser
- Git

### Step 1: Clone the Repository

```bash
git clone <your-repository-url>
cd new_project
```

### Step 2: Install Dependencies

```bash
go mod download
```

### Step 3: Setup Environment

1. Copy the environment template:
```bash
cp .env.example .env
```

2. Edit `.env` with your credentials:
```env
LINKEDIN_EMAIL=your-email@example.com
LINKEDIN_PASSWORD=your-password
```

⚠️ **Never commit the `.env` file to version control!**

### Step 4: Create Required Directories

```bash
mkdir -p data logs
```

## ⚙ Configuration

### Configuration File (`config.yaml`)

The main configuration file controls all aspects of the tool:

```yaml
browser:
  headless: false              # Set to true for headless mode
  user_agent: "..."            # Custom user agent string
  viewport:
    width: 1920
    height: 1080

stealth:
  mouse_movement:
    bezier_points: 4
    speed_variance: 0.3
    overshoot_probability: 0.2
  
  typing:
    typo_probability: 0.05
    backspace_delay_min: 100
    backspace_delay_max: 300
  
  scrolling:
    speed_min: 100
    speed_max: 500
    scroll_back_probability: 0.15

limits:
  daily_connections: 50
  hourly_connections: 10
  daily_messages: 30
  hourly_messages: 5

timing:
  action_delay_min: 2000
  action_delay_max: 5000
  typing_delay_min: 50
  typing_delay_max: 200

persistence:
  db_path: "./data/automation.db"
  cookie_path: "./data/cookies.json"

logging:
  level: "info"
  file: "./logs/automation.log"
  format: "json"
```

### Environment Variables

Environment variables override configuration file settings:

| Variable | Description | Example |
|----------|-------------|---------|
| `LINKEDIN_EMAIL` | LinkedIn email address | `user@example.com` |
| `LINKEDIN_PASSWORD` | LinkedIn password | `your-password` |
| `HEADLESS` | Run browser in headless mode | `true` or `false` |
| `LOG_LEVEL` | Logging level | `debug`, `info`, `warn`, `error` |
| `DAILY_CONNECTION_LIMIT` | Max connections per day | `50` |

## 📖 Usage

### Build the Application

```bash
go build -o linkedin-automation ./cmd/linkedin-automation
```

### Command-Line Options

```bash
./linkedin-automation [options]

Options:
  -action string
        Action to perform: search, connect, message, auto (default "search")
  -config string
        Path to configuration file (default "config.yaml")
  -keyword string
        Search keyword
  -title string
        Job title to search
  -company string
        Company to search
  -location string
        Location to search
  -pages int
        Maximum number of search pages to process (default 1)
  -note string
        Personalized note for connection requests
  -message string
        Message content
  -version
        Show version information
```

### Usage Examples

#### 1. Search for Profiles

```bash
./linkedin-automation -action search \
  -keyword "Software Engineer" \
  -location "United States" \
  -pages 3
```

#### 2. Send Connection Requests

```bash
./linkedin-automation -action connect \
  -title "Data Scientist" \
  -location "New York" \
  -note "Hi! I'm impressed by your work in ML. Would love to connect!" \
  -pages 2
```

#### 3. Send Messages to New Connections

```bash
./linkedin-automation -action message
```

#### 4. Full Automation Mode

```bash
./linkedin-automation -action auto \
  -title "Product Manager" \
  -location "San Francisco"
```

### Running with Custom Config

```bash
./linkedin-automation -config /path/to/custom-config.yaml -action search
```

### Development Mode (with detailed logs)

```bash
LOG_LEVEL=debug ./linkedin-automation -action search -keyword "DevOps"
```

## 📁 Project Structure

```
linkedin-automation/
│
├── cmd/
│   └── linkedin-automation/
│       └── main.go                 # Application entry point, CLI handling
│
├── internal/
│   ├── auth/
│   │   └── auth.go                 # Authentication, login, session management
│   │
│   ├── config/
│   │   └── config.go               # Configuration loading and validation
│   │
│   ├── connection/
│   │   └── connection.go           # Connection request management
│   │
│   ├── logger/
│   │   └── logger.go               # Structured logging setup
│   │
│   ├── messaging/
│   │   └── messaging.go            # Messaging and template system
│   │
│   ├── persistence/
│   │   └── database.go             # SQLite database operations
│   │
│   ├── search/
│   │   └── search.go               # Profile search functionality
│   │
│   └── stealth/
│       ├── stealth.go              # Core stealth behaviors
│       └── fingerprint.go          # Browser fingerprint masking
│
├── data/                           # Runtime data (generated)
│   ├── automation.db               # SQLite database
│   └── cookies.json                # Session cookies
│
├── logs/                           # Log files (generated)
│   └── automation.log
│
├── config.yaml                     # Main configuration file
├── .env.example                    # Environment variables template
├── .env                            # Actual environment variables (not in git)
├── .gitignore                      # Git ignore rules
├── go.mod                          # Go module dependencies
├── go.sum                          # Go dependency checksums
└── README.md                       # This file
```

## 🛠 Development

### Adding Custom Message Templates

Edit [cmd/linkedin-automation/main.go](cmd/linkedin-automation/main.go):

```go
func setupMessageTemplates(messenger *messaging.Messenger) {
    messenger.AddTemplate("my_template", `Hi {name},

Your custom message here with {variable}.

Best regards`, []string{"name", "variable"})
}
```

### Extending Stealth Techniques

Add new methods to [internal/stealth/stealth.go](internal/stealth/stealth.go):

```go
func (s *StealthEngine) MyNewStealthTechnique() error {
    // Implementation
    return nil
}
```

### Database Schema

The SQLite database includes three main tables:

- **connections**: Tracks sent connection requests
- **messages**: Stores message history
- **activity_log**: Logs all automation activities

### Testing

Run the tool in a controlled environment:

```bash
# Test search only (safe)
./linkedin-automation -action search -keyword "test" -pages 1

# Test with headless mode
HEADLESS=true ./linkedin-automation -action search -keyword "test"
```

## 🔧 Troubleshooting

### Common Issues

#### 1. Browser Not Found

**Error**: `Failed to launch browser`

**Solution**: Install Chrome/Chromium or specify browser path:
```bash
BROWSER_PATH=/path/to/chrome ./linkedin-automation -action search
```

#### 2. Login Failed

**Error**: `Authentication failed`

**Solutions**:
- Verify credentials in `.env`
- Check for 2FA (not supported - manual intervention required)
- Review logs: `tail -f logs/automation.log`

#### 3. Elements Not Found

**Error**: `failed to find element`

**Solutions**:
- LinkedIn may have updated their UI
- Increase delays in `config.yaml`
- Check if headless mode is causing issues (set `headless: false`)

#### 4. Database Locked

**Error**: `database is locked`

**Solution**: Ensure only one instance is running:
```bash
pkill -f linkedin-automation
rm data/automation.db-journal
```

#### 5. Rate Limit Reached

**Error**: `rate limit reached`

**Solution**: Wait for limits to reset or adjust in `config.yaml`:
```yaml
limits:
  daily_connections: 30  # Reduce limits
  hourly_connections: 5
```

### Debug Mode

Enable detailed logging:

```bash
LOG_LEVEL=debug LOG_FILE="" ./linkedin-automation -action search
```

### Viewing Database

```bash
sqlite3 data/automation.db

# Useful queries:
SELECT * FROM connections;
SELECT * FROM messages;
SELECT * FROM activity_log ORDER BY timestamp DESC LIMIT 10;
```

## 📊 Features Summary

| Feature | Status | Description |
|---------|--------|-------------|
| Authentication | ✅ | Email/password login with cookie persistence |
| Search | ✅ | Multi-criteria profile search with pagination |
| Connections | ✅ | Automated connection requests with notes |
| Messaging | ✅ | Template-based messaging system |
| Stealth | ✅ | 8+ anti-detection techniques |
| Rate Limiting | ✅ | Daily and hourly quotas |
| Scheduling | ✅ | Business hours operation |
| Persistence | ✅ | SQLite database tracking |
| Logging | ✅ | Structured JSON/text logging |
| Configuration | ✅ | YAML + environment variables |

## 🎓 Educational Value

This project demonstrates:

1. **Browser Automation Patterns**: Using Rod library for complex web automation
2. **Anti-Detection Engineering**: Implementing human-like behavior patterns
3. **Go Best Practices**: Modular architecture, error handling, interfaces
4. **State Management**: Persistent storage with SQLite
5. **Configuration Management**: Multi-source configuration loading
6. **Concurrent Processing**: Safe goroutine usage and synchronization
7. **Testing Strategies**: Testable code structure and dependency injection

## ⚖ Legal & Ethical Considerations

### Educational Purpose Only

This tool is provided for:
- Technical demonstration
- Educational purposes
- Skill evaluation
- Automation concept learning

### What NOT to Do

❌ Use on real LinkedIn accounts  
❌ Deploy in production environments  
❌ Automate actual outreach campaigns  
❌ Violate LinkedIn Terms of Service  
❌ Use for spam or unsolicited messages  

### What You Can Do

✅ Study the code architecture  
✅ Learn anti-detection techniques  
✅ Understand browser automation  
✅ Practice Go programming  
✅ Explore stealth mechanisms  

## 📝 License

This project is provided for educational purposes only. The author assumes no responsibility for misuse or violations of third-party terms of service.

## 🤝 Contributing

This is an educational project. Contributions that enhance the technical demonstration are welcome:

- Improve anti-detection techniques
- Add comprehensive tests
- Enhance documentation
- Refine code architecture

## 📞 Support

For technical questions or issues:

1. Check the [Troubleshooting](#-troubleshooting) section
2. Review logs in `logs/automation.log`
3. Ensure all dependencies are installed
4. Verify configuration settings

## 🎯 Assignment Deliverables Checklist

- [x] GitHub Repository with complete source code
- [x] Modular architecture with logical packages
- [x] Authentication system with session persistence
- [x] Search functionality with pagination
- [x] Connection request automation
- [x] Messaging system with templates
- [x] 8+ anti-detection techniques (3 mandatory + 5 additional)
- [x] SQLite state persistence
- [x] Structured logging (JSON/text)
- [x] YAML + environment configuration
- [x] Comprehensive error handling
- [x] Rate limiting and throttling
- [x] Activity scheduling (business hours)
- [x] .env.example template
- [x] Detailed README with setup instructions
- [ ] Demonstration video (to be recorded)

## 🔗 References

- [Rod Library Documentation](https://go-rod.github.io/)
- [LinkedIn API Guidelines](https://docs.microsoft.com/en-us/linkedin/)
- [Go Best Practices](https://golang.org/doc/effective_go)
- [Browser Automation Patterns](https://www.browserstack.com/guide/browser-automation)

---

**Remember**: This is a technical demonstration for educational purposes only. Always respect platform terms of service and privacy regulations.
