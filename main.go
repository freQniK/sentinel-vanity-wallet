package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"sentinelwallet/wallet"
)

func formatDuration(d time.Duration) string {
	days := d / (24 * time.Hour)
	d -= days * 24 * time.Hour
	hours := d / time.Hour
	d -= hours * time.Hour
	mins := d / time.Minute
	d -= mins * time.Minute
	secs := d / time.Second
	return fmt.Sprintf("%dd %02dh %02dm %02ds", days, hours, mins, secs)
}

func main() {
	fmt.Println("🛡️ Vanity Sentinel Wallet Generator")
	fmt.Println("------------------------------------")

	reader := bufio.NewReader(os.Stdin)

	// Prompt for vanity string
	fmt.Print("Enter desired vanity string (3–7 alphanumerics, after 'sent1'): ")
	input, err := reader.ReadString('\n')
	if err != nil {
		log.Fatalf("Failed to read input: %v", err)
	}
	input = strings.ToLower(strings.TrimSpace(input))

	valid := regexp.MustCompile(`^[a-z0-9]{3,7}$`)
	if !valid.MatchString(input) {
		log.Fatalf("❌ Invalid input. Must be 3–7 alphanumeric characters.")
	}

	// Prompt for number of threads
	maxCPU := runtime.NumCPU()
	fmt.Printf("Enter number of threads to use (1–%d): ", maxCPU)
	threadStr, err := reader.ReadString('\n')
	if err != nil {
		log.Fatalf("Failed to read thread count: %v", err)
	}
	threadStr = strings.TrimSpace(threadStr)

	numThreads, err := strconv.Atoi(threadStr)
	if err != nil || numThreads < 1 || numThreads > maxCPU {
		log.Fatalf("❌ Invalid thread count. Must be a number between 1 and %d.", maxCPU)
	}

	runtime.GOMAXPROCS(numThreads)

	fmt.Printf("\n🔍 Searching for address starting with: sent1%s using %d threads...\n", input, numThreads)

	// Setup context and counters
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	results := make(chan *wallet.WalletInfo)
	var attempts uint64 = 0
	start := time.Now()

	// Start progress display goroutine
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			default:
				elapsed := time.Since(start)
				count := atomic.LoadUint64(&attempts)
				fmt.Printf("\r⏱️ %s | 🚧 Wallets tried: %d", formatDuration(elapsed), count)
				time.Sleep(1 * time.Second)
			}
		}
	}()

	// Start worker goroutines
	for i := 0; i < numThreads; i++ {
		go func() {
			for {
				select {
				case <-ctx.Done():
					return
				default:
					w, err := wallet.GenerateSentinelWallet()
					if err != nil {
						continue
					}
					atomic.AddUint64(&attempts, 1)
					if strings.HasPrefix(w.Address, "sent1"+input) {
						results <- w
						return
					}
				}
			}
		}()
	}

	// Wait for result and cancel workers
	match := <-results
	cancel()
	elapsed := time.Since(start)
	total := atomic.LoadUint64(&attempts)

	// Move to next line after last progress update
	fmt.Println()

	fmt.Println("\n🎉 Vanity Wallet Found!")
	fmt.Println("-----------------------------")
	fmt.Printf("Address:     %s\n", match.Address)
	fmt.Printf("Mnemonic:    %s\n", match.Mnemonic)
	fmt.Printf("Private Key: %s\n", match.PrivateKey)
	fmt.Printf("⏱️ Time taken: %s using %d threads\n", formatDuration(elapsed), numThreads)
	fmt.Printf("🔢 Total wallets tried: %d\n", total)
}

