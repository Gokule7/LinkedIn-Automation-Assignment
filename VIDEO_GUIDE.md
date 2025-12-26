# Video Demonstration Script

## LinkedIn Automation Tool - Demo Video Outline

### Introduction (30 seconds)
1. Show project name and version
2. Display disclaimer warning
3. Brief overview of what the tool does

### Setup & Configuration (1 minute)
1. Show project structure:
   ```
   tree -L 2
   ```
2. Display `.env.example`:
   - Show configuration options
   - Explain key settings
3. Show `config.yaml`:
   - Browser settings
   - Stealth configurations
   - Rate limits

### Architecture Overview (1 minute)
1. Walk through key packages:
   - `internal/auth` - Authentication
   - `internal/stealth` - Anti-detection
   - `internal/search` - Search functionality
   - `internal/connection` - Connection management
   - `internal/messaging` - Messaging system
   - `internal/persistence` - Database

2. Highlight key files:
   - `stealth.go` - Human-like behavior
   - `fingerprint.go` - Browser masking

### Anti-Detection Techniques (2 minutes)
Show code snippets demonstrating:

1. **Bézier Curve Mouse Movement**:
   - Show `moveMouse()` function
   - Explain control points generation
   - Demo overshoot and correction

2. **Randomized Timing**:
   - Show `randomDelay()` function
   - Variable action delays

3. **Browser Fingerprint Masking**:
   - Show `hideWebDriver()` method
   - Navigator property randomization

4. **Realistic Typing**:
   - Show `HumanType()` with typo simulation
   - Variable keystroke delays

5. **Scrolling Behavior**:
   - Show `HumanScroll()` with acceleration
   - Scroll-back probability

6. **Rate Limiting**:
   - Show `RateLimiter` structure
   - Daily/hourly quota enforcement

7. **Activity Scheduling**:
   - Show `IsBusinessHours()` function
   - Business hours validation

### Running the Tool (2 minutes)

1. **Search Demo**:
   ```bash
   go run ./cmd/linkedin-automation -action search -keyword "Software Engineer" -pages 1
   ```
   - Show browser launching
   - Profile search results
   - Terminal output

2. **Connection Request Demo** (if safe test account available):
   ```bash
   go run ./cmd/linkedin-automation -action connect -title "Developer" -note "Test message"
   ```
   - Show human-like mouse movement
   - Realistic typing
   - Rate limit checks

3. **Database Inspection**:
   ```bash
   sqlite3 data/automation.db "SELECT * FROM connections LIMIT 5;"
   ```
   - Show tracked activities
   - Connection records

4. **Log Output**:
   ```bash
   tail -f logs/automation.log
   ```
   - Show structured logging
   - Debug information

### Code Quality Highlights (1 minute)
1. Error handling examples
2. Modular architecture
3. Configuration management
4. State persistence

### Conclusion (30 seconds)
1. Recap key features:
   - 8+ stealth techniques
   - Clean architecture
   - Production-ready patterns
2. Reiterate educational purpose
3. Show README documentation

## Recording Tips

- **Screen Resolution**: 1920x1080
- **Recording Tool**: OBS Studio, Loom, or similar
- **Duration**: Aim for 8-10 minutes total
- **Audio**: Clear narration explaining each section
- **Editing**: Cut any long waits or errors

## Pre-Recording Checklist

- [ ] Clean up terminal history
- [ ] Prepare test LinkedIn account (burner/test account)
- [ ] Clear previous database (`rm data/automation.db`)
- [ ] Test all commands beforehand
- [ ] Have code editor open with key files
- [ ] Browser ready for demonstration
- [ ] Screen recording software configured
- [ ] Microphone tested

## Video Upload

After recording:
1. Upload to YouTube (unlisted or private)
2. Add link to README.md
3. Include in repository submission

## Alternative: Screen Recording Commands

```bash
# Using OBS Studio (recommended)
# - Set up scene with terminal + browser
# - Start recording
# - Run demonstrations
# - Stop and save

# Using ffmpeg (Linux/Mac)
ffmpeg -video_size 1920x1080 -framerate 25 -f x11grab -i :0.0 \
  -f pulse -ac 2 -i default output.mp4

# Using Windows Game Bar
# Press Win + G to start recording
```

## Notes

- Keep video professional and focused
- Explain technical concepts clearly
- Show actual functionality working
- Emphasize educational nature
- DO NOT use real LinkedIn accounts in demo
