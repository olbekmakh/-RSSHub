package cli

import (
	"fmt"
	"time"
)

func PrintFeeds(feeds []interface{}) {
	for _, f := range feeds {
		fmt.Println(f)
	}
}

func ParseDurationArg(arg string) (time.Duration, error) {
	return time.ParseDuration(arg)
}
