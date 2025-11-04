package cli

import (
	"flag"
	"fmt"
	"strconv"
	"strings"
	"time"
)

func ParseAddCommand(args []string) (name, url string, err error) {
	fs := flag.NewFlagSet("add", flag.ContinueOnError)
	nameFlag := fs.String("name", "", "Feed name")
	urlFlag := fs.String("url", "", "Feed URL")

	if err := fs.Parse(args); err != nil {
		return "", "", err
	}

	if *nameFlag == "" || *urlFlag == "" {
		return "", "", fmt.Errorf("both --name and --url are required")
	}

	return *nameFlag, *urlFlag, nil
}

func ParseListCommand(args []string) (int, error) {
	fs := flag.NewFlagSet("list", flag.ContinueOnError)
	numFlag := fs.Int("num", 0, "Number of feeds to show")

	if err := fs.Parse(args); err != nil {
		return 0, err
	}

	return *numFlag, nil
}

func ParseDeleteCommand(args []string) (string, error) {
	fs := flag.NewFlagSet("delete", flag.ContinueOnError)
	nameFlag := fs.String("name", "", "Feed name")

	if err := fs.Parse(args); err != nil {
		return "", err
	}

	if *nameFlag == "" {
		return "", fmt.Errorf("--name is required")
	}

	return *nameFlag, nil
}

func ParseArticlesCommand(args []string) (feedName string, num int, err error) {
	fs := flag.NewFlagSet("articles", flag.ContinueOnError)
	feedNameFlag := fs.String("feed-name", "", "Feed name")
	numFlag := fs.Int("num", 3, "Number of articles to show")

	if err := fs.Parse(args); err != nil {
		return "", 0, err
	}

	if *feedNameFlag == "" {
		return "", 0, fmt.Errorf("--feed-name is required")
	}

	return *feedNameFlag, *numFlag, nil
}

func ParseSetIntervalCommand(args []string) (time.Duration, error) {
	if len(args) == 0 {
		return 0, fmt.Errorf("duration argument is required")
	}

	durationStr := args[0]
	if strings.HasPrefix(durationStr, "--duration=") {
		durationStr = strings.TrimPrefix(durationStr, "--duration=")
	} else if durationStr == "--duration" && len(args) > 1 {
		durationStr = args[1]
	}

	minutes, err := parseDuration(durationStr)
	if err != nil {
		return 0, fmt.Errorf("invalid duration format: %w", err)
	}

	return time.Duration(minutes) * time.Minute, nil
}

func ParseSetWorkersCommand(args []string) (int, error) {
	if len(args) == 0 {
		return 0, fmt.Errorf("count argument is required")
	}

	countStr := args[0]
	if strings.HasPrefix(countStr, "--count=") {
		countStr = strings.TrimPrefix(countStr, "--count=")
	} else if countStr == "--count" && len(args) > 1 {
		countStr = args[1]
	}

	count, err := strconv.Atoi(countStr)
	if err != nil {
		return 0, fmt.Errorf("invalid count format: %w", err)
	}

	if count <= 0 {
		return 0, fmt.Errorf("count must be greater than 0")
	}

	return count, nil
}

func parseDuration(s string) (int, error) {
	s = strings.TrimSpace(s)
	if len(s) < 2 {
		return 0, fmt.Errorf("duration too short")
	}

	numStr := s[:len(s)-1]
	unit := s[len(s)-1]

	num, err := strconv.Atoi(numStr)
	if err != nil {
		return 0, err
	}

	switch unit {
	case 'm', 'M':
		return num, nil
	case 'h', 'H':
		return num * 60, nil
	default:
		return 0, fmt.Errorf("unknown time unit: %c (use 'm' or 'h')", unit)
	}
}
