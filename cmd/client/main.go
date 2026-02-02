package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/oziev02/cli/internal/application"
	"github.com/oziev02/cli/internal/domain"
	"github.com/oziev02/cli/internal/infrastructure/network"
)

func main() {
	var (
		pattern         = flag.String("pattern", "", "Pattern to search for (required)")
		servers        = flag.String("servers", "", "Comma-separated list of server addresses (e.g., localhost:8080,localhost:8081)")
		caseInsensitive = flag.Bool("i", false, "Case insensitive search")
		invertMatch     = flag.Bool("v", false, "Invert match")
		lineNumbers     = flag.Bool("n", false, "Show line numbers")
		countOnly       = flag.Bool("c", false, "Count only")
		timeout         = flag.Duration("timeout", 10*time.Second, "Request timeout")
	)
	flag.Parse()

	if *pattern == "" {
		fmt.Fprintf(os.Stderr, "Error: pattern is required\n")
		flag.Usage()
		os.Exit(1)
	}

	// Parse server addresses
	var serverAddresses []string
	if *servers != "" {
		serverAddresses = strings.Split(*servers, ",")
		for i := range serverAddresses {
			serverAddresses[i] = strings.TrimSpace(serverAddresses[i])
		}
	}

	// Create services
	grepService := application.NewGrepService()
	quorumService := domain.NewQuorumCalculator()
	serverConnector := network.NewNetworkClientConnector(serverAddresses, *timeout)
	clientService := application.NewClientService(serverConnector, quorumService, grepService)

	// Read input
	var input io.Reader = os.Stdin
	if flag.NArg() > 0 {
		file, err := os.Open(flag.Arg(0))
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error opening file: %v\n", err)
			os.Exit(1)
		}
		defer file.Close()
		input = file
	}

	// Create context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Execute grep
	options := domain.GrepOptions{
		CaseInsensitive: *caseInsensitive,
		InvertMatch:     *invertMatch,
		LineNumbers:     *lineNumbers,
		CountOnly:       *countOnly,
	}

	result, err := clientService.DistributeWork(ctx, input, *pattern, options)
	if err != nil {
		if errors.Is(err, domain.ErrQuorumNotReached) {
			fmt.Fprintf(os.Stderr, "Error: quorum not reached\n")
		} else {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		}
		os.Exit(1)
	}

	// Output results
	if options.CountOnly {
		fmt.Println(result.Count)
	} else {
		for _, match := range result.Matches {
			if options.LineNumbers {
				fmt.Printf("%d:%s\n", match.LineNumber, match.Line)
			} else {
				fmt.Println(match.Line)
			}
		}
	}
}

