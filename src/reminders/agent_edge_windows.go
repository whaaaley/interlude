package reminders

import (
	"fmt"
	"os"
	"syscall"
)

// watch gives the check whether the agent that started this program still runs. Its number stays when it ends, so Windows is asked.
func watch() (func() bool, error) {
	agent, err := syscall.OpenProcess(syscall.SYNCHRONIZE, false, uint32(os.Getppid()))
	if err != nil {
		return nil, fmt.Errorf("can't see whether the agent still runs: %w", err)
	}
	return func() bool {
		state, failed := syscall.WaitForSingleObject(agent, 0)
		return failed == nil && state == syscall.WAIT_TIMEOUT
	}, nil
}
