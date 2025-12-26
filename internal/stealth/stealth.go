package stealth

import (
	"math"
	"math/rand"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/input"
	"github.com/sirupsen/logrus"
)

// Point represents a 2D coordinate
type Point struct {
	X, Y float64
}

// StealthEngine implements anti-detection techniques
type StealthEngine struct {
	page   *rod.Page
	logger *logrus.Logger
	config StealthConfig
}

type StealthConfig struct {
	MouseMovement MouseMovementConfig
	Typing        TypingConfig
	Scrolling     ScrollingConfig
	Timing        TimingConfig
}

type MouseMovementConfig struct {
	BezierPoints         int
	SpeedVariance        float64
	OvershootProbability float64
}

type TypingConfig struct {
	TypoProbability    float64
	BackspaceDelayMin  int
	BackspaceDelayMax  int
	KeystrokeDelayMin  int
	KeystrokeDelayMax  int
}

type ScrollingConfig struct {
	SpeedMin              int
	SpeedMax              int
	ScrollBackProbability float64
}

type TimingConfig struct {
	ActionDelayMin int
	ActionDelayMax int
}

// NewStealthEngine creates a new stealth engine
func NewStealthEngine(page *rod.Page, logger *logrus.Logger, config StealthConfig) *StealthEngine {
	rand.Seed(time.Now().UnixNano())
	return &StealthEngine{
		page:   page,
		logger: logger,
		config: config,
	}
}

// HumanClick performs a human-like click with mouse movement
func (s *StealthEngine) HumanClick(element *rod.Element) error {
	s.logger.Debug("Performing human-like click")
	
	// Get element position
	box, err := element.Box()
	if err != nil {
		return err
	}

	// Calculate target point with randomness
	targetX := box.X + box.Width/2 + (rand.Float64()-0.5)*box.Width*0.3
	targetY := box.Y + box.Height/2 + (rand.Float64()-0.5)*box.Height*0.3

	// Get current mouse position (approximate)
	currentX, currentY := s.getRandomStartPosition()

	// Move mouse along Bézier curve
	if err := s.moveMouse(currentX, currentY, targetX, targetY); err != nil {
		return err
	}

	// Random delay before click
	s.randomDelay(50, 150)

	// Perform click
	if err := element.Click(input.Left, 1); err != nil {
		return err
	}

	s.logger.Debug("Click completed")
	return nil
}

// moveMouse moves the mouse along a Bézier curve
func (s *StealthEngine) moveMouse(startX, startY, endX, endY float64) error {
	// Generate Bézier control points
	controlPoints := s.generateBezierControlPoints(
		Point{X: startX, Y: startY},
		Point{X: endX, Y: endY},
	)

	// Calculate points along the curve
	steps := 20 + rand.Intn(10) // 20-30 steps
	points := s.calculateBezierCurve(controlPoints, steps)

	// Move mouse along the curve with variable speed
	for i, point := range points {
		if err := s.page.Mouse.Move(point.X, point.Y, 1); err != nil {
			return err
		}

		// Variable delay to simulate human speed variation
		if i < len(points)-1 {
			delay := 10 + rand.Intn(20)
			time.Sleep(time.Duration(delay) * time.Millisecond)
		}
	}

	// Implement overshoot and correction
	if rand.Float64() < s.config.MouseMovement.OvershootProbability {
		overshootX := endX + (rand.Float64()-0.5)*10
		overshootY := endY + (rand.Float64()-0.5)*10
		s.page.Mouse.Move(overshootX, overshootY, 1)
		s.randomDelay(50, 100)
		s.page.Mouse.Move(endX, endY, 1)
	}

	return nil
}

// generateBezierControlPoints creates control points for a Bézier curve
func (s *StealthEngine) generateBezierControlPoints(start, end Point) []Point {
	points := []Point{start}

	// Add random control points
	numControls := s.config.MouseMovement.BezierPoints - 2
	for i := 0; i < numControls; i++ {
		t := float64(i+1) / float64(numControls+1)
		x := start.X + (end.X-start.X)*t + (rand.Float64()-0.5)*100
		y := start.Y + (end.Y-start.Y)*t + (rand.Float64()-0.5)*100
		points = append(points, Point{X: x, Y: y})
	}

	points = append(points, end)
	return points
}

// calculateBezierCurve calculates points along a Bézier curve
func (s *StealthEngine) calculateBezierCurve(controlPoints []Point, steps int) []Point {
	var curve []Point
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		point := s.bezierPoint(controlPoints, t)
		curve = append(curve, point)
	}
	return curve
}

// bezierPoint calculates a point on a Bézier curve at parameter t
func (s *StealthEngine) bezierPoint(points []Point, t float64) Point {
	n := len(points) - 1
	x, y := 0.0, 0.0

	for i, p := range points {
		coefficient := binomialCoefficient(n, i) * math.Pow(1-t, float64(n-i)) * math.Pow(t, float64(i))
		x += coefficient * p.X
		y += coefficient * p.Y
	}

	return Point{X: x, Y: y}
}

// HumanType simulates human-like typing with variations
func (s *StealthEngine) HumanType(element *rod.Element, text string) error {
	s.logger.Debugf("Typing text with human-like behavior: %s", text)

	// Focus element
	if err := element.Focus(); err != nil {
		return err
	}

	s.randomDelay(100, 300)

	runes := []rune(text)
	for i := 0; i < len(runes); i++ {
		char := runes[i]

		// Simulate typos
		if rand.Float64() < s.config.Typing.TypoProbability && i < len(runes)-1 {
			// Type wrong character
			wrongChar := s.getRandomChar()
			element.Input(string(wrongChar))
			s.randomDelay(s.config.Typing.KeystrokeDelayMin, s.config.Typing.KeystrokeDelayMax)

			// Pause (user realizes mistake)
			s.randomDelay(200, 500)

			// Backspace
			element.Type(input.Backspace)
			s.randomDelay(s.config.Typing.BackspaceDelayMin, s.config.Typing.BackspaceDelayMax)
		}

		// Type correct character
		element.Input(string(char))

		// Variable keystroke delay
		if i < len(runes)-1 {
			s.randomDelay(s.config.Typing.KeystrokeDelayMin, s.config.Typing.KeystrokeDelayMax)
		}
	}

	s.logger.Debug("Typing completed")
	return nil
}

// HumanScroll performs human-like scrolling
func (s *StealthEngine) HumanScroll(distance int) error {
	s.logger.Debugf("Scrolling %d pixels with human-like behavior", distance)

	// Determine number of scroll chunks
	chunks := 5 + rand.Intn(5) // 5-10 chunks
	chunkSize := distance / chunks

	for i := 0; i < chunks; i++ {
		// Scroll chunk
		scrollAmount := chunkSize
		if i == chunks-1 {
			scrollAmount = distance - (chunkSize * (chunks - 1))
		}

		// Add acceleration/deceleration
		speed := s.calculateScrollSpeed(i, chunks)
		
		if err := s.page.Mouse.Scroll(0, float64(scrollAmount), 1); err != nil {
			return err
		}

		// Variable delay
		delay := int(float64(s.config.Scrolling.SpeedMin+rand.Intn(s.config.Scrolling.SpeedMax-s.config.Scrolling.SpeedMin)) / speed)
		time.Sleep(time.Duration(delay) * time.Millisecond)
	}

	// Occasionally scroll back a bit
	if rand.Float64() < s.config.Scrolling.ScrollBackProbability {
		s.randomDelay(300, 700)
		backScroll := -(50 + rand.Intn(100))
		s.page.Mouse.Scroll(0, float64(backScroll), 1)
		s.randomDelay(200, 400)
	}

	s.logger.Debug("Scrolling completed")
	return nil
}

// calculateScrollSpeed calculates scroll speed with acceleration/deceleration
func (s *StealthEngine) calculateScrollSpeed(current, total int) float64 {
	// Start slow, accelerate, then decelerate
	progress := float64(current) / float64(total)
	if progress < 0.3 {
		return 0.5 + progress // Accelerate
	} else if progress > 0.7 {
		return 1.5 - progress // Decelerate
	}
	return 1.0 // Constant speed in middle
}

// RandomHover performs random hovering movements
func (s *StealthEngine) RandomHover(element *rod.Element) error {
	box, err := element.Box()
	if err != nil {
		return err
	}

	// Hover at random positions within element
	hoverCount := 1 + rand.Intn(3)
	for i := 0; i < hoverCount; i++ {
		x := box.X + rand.Float64()*box.Width
		y := box.Y + rand.Float64()*box.Height

		if err := s.page.Mouse.Move(x, y, 1); err != nil {
			return err
		}

		s.randomDelay(100, 500)
	}

	return nil
}

// RandomPageActivity simulates random page activity
func (s *StealthEngine) RandomPageActivity() error {
	activities := []func() error{
		func() error {
			// Random small scroll
			return s.page.Mouse.Scroll(0, float64(-50+rand.Intn(100)), 1)
		},
		func() error {
			// Move mouse to random position
			width, height := s.getPageDimensions()
			x := rand.Float64() * float64(width)
			y := rand.Float64() * float64(height)
			return s.page.Mouse.Move(x, y, 1)
		},
	}

	activity := activities[rand.Intn(len(activities))]
	return activity()
}

// randomDelay adds a random delay between min and max milliseconds
func (s *StealthEngine) randomDelay(min, max int) {
	delay := min + rand.Intn(max-min)
	time.Sleep(time.Duration(delay) * time.Millisecond)
}

// RandomActionDelay adds a random delay for actions
func (s *StealthEngine) RandomActionDelay() {
	s.randomDelay(s.config.Timing.ActionDelayMin, s.config.Timing.ActionDelayMax)
}

// Helper functions

func (s *StealthEngine) getRandomStartPosition() (float64, float64) {
	width, height := s.getPageDimensions()
	return rand.Float64() * float64(width), rand.Float64() * float64(height) * 0.3
}

func (s *StealthEngine) getPageDimensions() (int, int) {
	// Default dimensions, can be updated
	return 1920, 1080
}

func (s *StealthEngine) getRandomChar() rune {
	chars := "qwertyuiopasdfghjklzxcvbnm"
	return rune(chars[rand.Intn(len(chars))])
}

func binomialCoefficient(n, k int) float64 {
	if k > n {
		return 0
	}
	if k == 0 || k == n {
		return 1
	}
	
	result := 1.0
	for i := 0; i < k; i++ {
		result *= float64(n - i)
		result /= float64(i + 1)
	}
	return result
}
