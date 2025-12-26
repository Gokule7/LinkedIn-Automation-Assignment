# Quick Start Guide

Get up and running with LinkedIn Automation Tool in 5 minutes!

## Prerequisites Check

Before starting, ensure you have:
- [ ] Go 1.21 or higher installed (`go version`)
- [ ] Git installed
- [ ] Chrome or Chromium browser
- [ ] A test/burner LinkedIn account (DO NOT use real account)

## Step 1: Install Go (if not installed)

### Windows
1. Download from: https://go.dev/dl/
2. Run the installer
3. Verify: `go version`

### Linux/macOS
```bash
# macOS with Homebrew
brew install go

# Linux
wget https://go.dev/dl/go1.21.0.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.21.0.linux-amd64.tar.gz
export PATH=$PATH:/usr/local/go/bin
```

## Step 2: Setup Project

```bash
# Navigate to project directory
cd d:\new_project

# Download dependencies
go mod download

# Create required directories
mkdir data logs

# Setup environment file
copy .env.example .env
# Edit .env with your test credentials
```

## Step 3: Configure

Edit `.env`:
```env
LINKEDIN_EMAIL=your-test-account@example.com
LINKEDIN_PASSWORD=your-test-password
HEADLESS=false
LOG_LEVEL=info
```

⚠️ **Use a test account only! Not your real LinkedIn account!**

## Step 4: Build

### Windows
```powershell
go build -o linkedin-automation.exe .\cmd\linkedin-automation
```

### Linux/macOS
```bash
go build -o linkedin-automation ./cmd/linkedin-automation
```

Or use build scripts:
```bash
# Windows
build.bat

# Linux/macOS
chmod +x build.sh
./build.sh
```

## Step 5: Run

### Test Search (Safe)
```bash
# Windows
.\linkedin-automation.exe -action search -keyword "Software Engineer" -pages 1

# Linux/macOS
./linkedin-automation -action search -keyword "Software Engineer" -pages 1
```

### Expected Output
```
╔═══════════════════════════════════════════════════════════════════════════╗
║                          CRITICAL DISCLAIMER                              ║
║  ⚠️  EDUCATIONAL PURPOSE ONLY - DO NOT USE ON REAL ACCOUNTS               ║
╚═══════════════════════════════════════════════════════════════════════════╝

Starting LinkedIn Automation Tool...
Setting up browser...
Navigating to LinkedIn login page...
...
```

## Common First-Run Issues

### Issue: "go: command not found"
**Solution**: Go is not installed or not in PATH. Install Go first.

### Issue: "Browser not found"
**Solution**: Install Chrome or specify path:
```bash
BROWSER_PATH="C:\Program Files\Google\Chrome\Application\chrome.exe" .\linkedin-automation.exe -action search
```

### Issue: "Login failed"
**Solution**: 
- Check credentials in `.env`
- Ensure account doesn't have 2FA enabled
- Use a test account

### Issue: "Database locked"
**Solution**: Only run one instance at a time
```bash
# Kill existing processes
pkill linkedin-automation  # Linux/Mac
taskkill /F /IM linkedin-automation.exe  # Windows
```

## Available Actions

### 1. Search Only (Safest)
```bash
.\linkedin-automation.exe -action search -title "Developer" -location "Remote"
```

### 2. Connect (Use test account only!)
```bash
.\linkedin-automation.exe -action connect -title "Engineer" -note "Hello!" -pages 1
```

### 3. Message (Use test account only!)
```bash
.\linkedin-automation.exe -action message
```

### 4. Auto Mode (Full automation - test account only!)
```bash
.\linkedin-automation.exe -action auto -title "Developer"
```

## Viewing Logs

### Real-time
```bash
# Windows
Get-Content logs\automation.log -Wait

# Linux/macOS
tail -f logs/automation.log
```

### View Database
```bash
sqlite3 data/automation.db

# In SQLite shell:
.tables
SELECT * FROM connections LIMIT 5;
SELECT * FROM activity_log ORDER BY timestamp DESC LIMIT 10;
.quit
```

## Safety Checklist

Before running with any real actions:

- [ ] Using a test/burner LinkedIn account
- [ ] Not using your professional account
- [ ] Understand this violates LinkedIn ToS
- [ ] Running in a safe environment
- [ ] Have read the disclaimer
- [ ] Logs are being captured
- [ ] Rate limits are configured appropriately

## Next Steps

1. **Test Search**: Run a few searches to verify everything works
2. **Read Documentation**: Check README.md for full details
3. **Customize Config**: Edit config.yaml for your needs
4. **Record Video**: Follow VIDEO_GUIDE.md for demonstration
5. **Submit**: Complete submission form

## Makefile Commands (if Make is installed)

```bash
make setup      # Create directories and .env
make install    # Download dependencies
make build      # Build application
make run        # Run with default settings
make test       # Run tests
make clean      # Clean up
```

## Getting Help

- Check README.md for detailed documentation
- Review logs in `logs/automation.log`
- Check PROJECT_SUMMARY.md for feature overview
- See CONTRIBUTING.md for development guidelines

## ⚠️ Final Warning

This tool is for **educational purposes only**. Using it on real LinkedIn accounts:
- Violates LinkedIn Terms of Service
- Can result in permanent account bans
- May have legal consequences

**Only use test/burner accounts for demonstration!**

---

Happy learning! 🎓
