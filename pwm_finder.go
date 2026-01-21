package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func runPwmFinder() {
	fmt.Println("Scanning for PWM devices on Rock 5B+...")
	fmt.Println("=========================================\n")

	// Check /sys/class/pwm directory
	pwmDir := "/sys/class/pwm"

	entries, err := os.ReadDir(pwmDir)
	if err != nil {
		fmt.Printf("Error reading %s: %v\n", pwmDir, err)
		fmt.Println("\nPWM subsystem may not be available or you need to run with sudo")
		return
	}

	if len(entries) == 0 {
		fmt.Println("No PWM chips found!")
		fmt.Println("\nTroubleshooting steps:")
		fmt.Println("1. Make sure you're running as root: sudo ./pwm_finder")
		fmt.Println("2. Check if PWM is enabled in device tree")
		fmt.Println("3. Load PWM kernel module: sudo modprobe pwm-rockchip")
		return
	}

	for _, entry := range entries {
		if entry.IsDir() && len(entry.Name()) > 7 && entry.Name()[:7] == "pwmchip" {
			chipPath := filepath.Join(pwmDir, entry.Name())
			fmt.Printf("Found: %s\n", entry.Name())

			// Try to read npwm (number of PWM channels)
			npwmPath := filepath.Join(chipPath, "npwm")
			if data, err := os.ReadFile(npwmPath); err == nil {
				fmt.Printf("  Channels: %s", string(data))
			}

			// Check for device symlink to get more info
			devicePath := filepath.Join(chipPath, "device")
			if target, err := os.Readlink(devicePath); err == nil {
				fmt.Printf("  Device: %s\n", filepath.Base(target))
			}

			fmt.Println()
		}
	}

	// Also check GPIO chip info
	fmt.Println("\nGPIO Information:")
	fmt.Println("=================")
	gpioDir := "/sys/class/gpio"
	if entries, err := os.ReadDir(gpioDir); err == nil {
		for _, entry := range entries {
			if entry.IsDir() && len(entry.Name()) > 8 && entry.Name()[:8] == "gpiochip" {
				fmt.Printf("Found: %s\n", entry.Name())
			}
		}
	}

	fmt.Println("\n\nAlternative: Check device tree overlays")
	fmt.Println("=======================================")
	fmt.Println("Run these commands to check PWM configuration:")
	fmt.Println("  ls -la /boot/dtbs/rockchip/overlay/")
	fmt.Println("  cat /boot/armbianEnv.txt | grep overlay")
	fmt.Println("  dmesg | grep -i pwm")
}
