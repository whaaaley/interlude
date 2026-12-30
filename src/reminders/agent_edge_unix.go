//go:build !windows

package reminders

import "os"

// watch gives the check whether the agent that started this program still runs. Once it ends, the program gets another parent.
func watch() (func() bool, error) {
	parent := os.Getppid()
	return func() bool { return os.Getppid() == parent }, nil
}
