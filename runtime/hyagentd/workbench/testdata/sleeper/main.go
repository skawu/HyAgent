// Command sleeper is a daemon stand-in used by the Workbench tests: it accepts
// the sibling layout and the launch arguments but never publishes an endpoint,
// so StartRuntime's bounded wait and its reaping path can be exercised without
// changing the real daemon.
package main

import (
	"os"
	"time"
)

func main() {
	_ = os.Args
	time.Sleep(10 * time.Minute)
}
