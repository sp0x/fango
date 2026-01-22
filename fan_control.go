package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	// PWM14_M1 on PIN 7 (GPIO4_A4)
	pwmChip    = 14
	pwmChannel = 0

	// PWM frequency for PC fans (25kHz is standard)
	pwmPeriod = 40000 // nanoseconds (25kHz)
)

func printUsage() {
	fmt.Println("Rock 5B+ Fan Controller")
	fmt.Println("=======================\n")
	fmt.Println("Usage:")
	fmt.Println("  fan_control -c <chipNum>             - Run temperature-based fan control")
	fmt.Println("  fan_control scan         - Scan for available PWM devices")
	fmt.Println("  fan_control test         - Test fan at different speeds")
	fmt.Println("  fan_control set <speed>  - Set fan to specific speed (0-100%)")
	fmt.Println("  fan_control help         - Show this help message")
	fmt.Println("\nExamples:")
	fmt.Println("  sudo ./fan_control scan")
	fmt.Println("  sudo ./fan_control test")
	fmt.Println("  sudo ./fan_control set 75")
	fmt.Println("  sudo ./fan_control")
}

func readTemperature() (int, error) {
	data, err := os.ReadFile("/sys/class/thermal/thermal_zone0/temp")
	if err != nil {
		return 0, err
	}
	temp, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		return 0, err
	}
	return temp / 1000, nil // Convert millidegrees to degrees
}

type FanController struct {
	pwmPath    string
	pwmChip    int
	pwmChannel int
}

// scanPWMChips scans for available PWM chips
func scanPWMChips() (int, error) {
	pwmDir := "/sys/class/pwm"
	entries, err := os.ReadDir(pwmDir)
	if err != nil {
		return -1, fmt.Errorf("cannot read %s: %v (try running with sudo)", pwmDir, err)
	}

	for _, entry := range entries {
		if entry.Name()[:7] == "pwmchip" {
			chipNumStr := strings.TrimPrefix(entry.Name(), "pwmchip")
			chipNum, err := strconv.Atoi(chipNumStr)
			if err == nil {
				return chipNum, nil
			}
		}
	}

	return -1, fmt.Errorf("no PWM chips found - you may need to enable PWM in device tree overlay")
}

func getChipNumFromArg() int {
	// Use arguments and filter for "-c <chipNum>"
	for i, arg := range os.Args {
		if arg == "-c" && i+1 < len(os.Args) {
			chipNum, err := strconv.Atoi(os.Args[i+1])
			if err == nil {
				return chipNum
			}
		}
	}

	return -1 // Auto-detect
}

func NewFanController(chipNum int, channel int) (*FanController, error) {
	if chipNum < 0 {
		var err error
		chipNum, err = scanPWMChips()
		if err != nil {
			return nil, err
		}
		fmt.Printf("Auto-detected PWM chip: %d\n", chipNum)
	}

	fc := &FanController{
		pwmChip:    chipNum,
		pwmChannel: channel,
		pwmPath:    fmt.Sprintf("/sys/class/pwm/pwmchip%d", chipNum),
	}

	fmt.Printf("Using PWM chip %d, channel %d\n", chipNum, channel)
	// Export PWM channel if not already exported
	if err := fc.exportPWM(); err != nil {
		return nil, err
	}

	// Set the period
	if err := fc.setPeriod(pwmPeriod); err != nil {
		return nil, err
	}

	// Enable PWM
	if err := fc.enable(); err != nil {
		return nil, err
	}

	return fc, nil
}

func (fc *FanController) exportPWM() error {
	exportPath := fc.pwmPath + "/export"

	// Check if already exported
	pwmNPath := fmt.Sprintf("%s/pwm%d", fc.pwmPath, pwmChannel)
	if _, err := os.Stat(pwmNPath); err == nil {
		return nil // Already exported
	}

	return os.WriteFile(exportPath, []byte(strconv.Itoa(pwmChannel)), 0644)
}

func (fc *FanController) setPeriod(period int) error {
	periodPath := fmt.Sprintf("%s/pwm%d/period", fc.pwmPath, pwmChannel)
	return os.WriteFile(periodPath, []byte(strconv.Itoa(period)), 0644)
}

func (fc *FanController) setDutyCycle(dutyCycle int) error {
	dutyCyclePath := fmt.Sprintf("%s/pwm%d/duty_cycle", fc.pwmPath, pwmChannel)
	return os.WriteFile(dutyCyclePath, []byte(strconv.Itoa(dutyCycle)), 0644)
}

func (fc *FanController) enable() error {
	enablePath := fmt.Sprintf("%s/pwm%d/enable", fc.pwmPath, pwmChannel)
	return os.WriteFile(enablePath, []byte("1"), 0644)
}

func (fc *FanController) disable() error {
	enablePath := fmt.Sprintf("%s/pwm%d/enable", fc.pwmPath, pwmChannel)
	return os.WriteFile(enablePath, []byte("0"), 0644)
}

// SetSpeed sets fan speed as percentage (0-100)
func (fc *FanController) SetSpeed(percent int) error {
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}

	dutyCycle := (pwmPeriod * percent) / 100
	return fc.setDutyCycle(dutyCycle)
}

func (fc *FanController) Close() error {
	// Set to 0% before disabling
	fc.SetSpeed(0)
	return fc.disable()
}

func testFanSpeeds(fan *FanController) {
	fmt.Println("Testing fan speeds...")
	speeds := []int{0, 25, 50, 75, 100}

	for _, speed := range speeds {
		fmt.Printf("Setting fan speed to %d%%...\n", speed)
		if err := fan.SetSpeed(speed); err != nil {
			log.Printf("Error setting speed to %d%%: %v\n", speed, err)
			continue
		}
		time.Sleep(3 * time.Second)
	}
}

func runSet() {
	if len(os.Args) < 3 {
		fmt.Println("Error: Please specify a speed (0-100)")
		fmt.Println("Usage: fan_control set <speed>")
		fmt.Println("Example: fan_control set 75")
		os.Exit(1)
	}

	speed, err := strconv.Atoi(os.Args[2])
	if err != nil || speed < 0 || speed > 100 {
		fmt.Println("Error: Speed must be a number between 0 and 100")
		os.Exit(1)
	}

	fan, err := NewFanController(-1, 0)
	if err != nil {
		log.Fatalf("Failed to initialize fan controller: %v\n", err)
	}
	defer fan.Close()

	fmt.Printf("Setting fan speed to %d%%...\n", speed)
	if err := fan.SetSpeed(speed); err != nil {
		log.Fatalf("Error setting speed: %v\n", err)
	}
	fmt.Println("Done!")
}

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "help", "--help", "-h":
			printUsage()
			return
		case "scan":
			runPwmFinder()
			return
		case "test":
			fan, err := NewFanController(-1, 0)
			if err != nil {
				log.Fatalf("Failed to initialize fan controller: %v\n\nRun 'fan_control scan' to check available PWM devices\n", err)
			}
			defer fan.Close()

			fmt.Println("Fan Controller Initialized Successfully!")
			testFanSpeeds(fan)
			return
		case "set":
			runSet()
			return
		}
	}

	// Initialize fan controller with auto-detection
	// Use -1 for auto-detect chip, 0 for channel
	fan, err := NewFanController(getChipNumFromArg(), 0)
	if err != nil {
		log.Fatalf("Failed to initialize fan controller: %v\n\nTroubleshooting:\n1. Run with sudo\n2. Enable PWM overlay in /boot/armbianEnv.txt or equivalent\n3. Run the scan command to check available PWM devices\n", err)
	}
	defer fan.Close()

	fmt.Println("Fan Controller Initialized")
	fmt.Println("Starting fan speed test...")

	// Test different fan speeds
	speeds := []int{0, 25, 50, 75, 100}

	for _, speed := range speeds {
		fmt.Printf("Setting fan speed to %d%%...\n", speed)
		if err := fan.SetSpeed(speed); err != nil {
			log.Printf("Error setting speed to %d%%: %v\n", speed, err)
			continue
		}
		time.Sleep(5 * time.Second)
	}

	// Example: Temperature-based control loop
	fmt.Println("\nStarting temperature-based control (simulated)...")
	for i := 0; i < 10; i++ {
		// In real use, read actual temperature here
		// temp := readTemperature()
		simulatedTemp := 30 + (i * 5) // Simulated rising temperature

		var fanSpeed int
		switch {
		case simulatedTemp < 40:
			fanSpeed = 20
		case simulatedTemp < 50:
			fanSpeed = 40
		case simulatedTemp < 60:
			fanSpeed = 60
		case simulatedTemp < 70:
			fanSpeed = 80
		default:
			fanSpeed = 100
		}

		fmt.Printf("Temperature: %d°C -> Fan Speed: %d%%\n", simulatedTemp, fanSpeed)
		if err := fan.SetSpeed(fanSpeed); err != nil {
			log.Printf("Error setting speed: %v\n", err)
		}

		time.Sleep(2 * time.Second)
	}

	// Graceful shutdown
	fmt.Println("\nShutting down...")
	fan.SetSpeed(0)
}
