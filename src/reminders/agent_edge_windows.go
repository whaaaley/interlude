package reminders

import (
	"os"
	"syscall"
)

// watch gives the check whether the agent that started this program still runs. Its number stays when it ends, so Windows is asked.
func watch() func() bool {
	agent, err := syscall.OpenProcess(syscall.SYNCHRONIZE, false, uint32(os.Getppid()))
	return func() bool {
		if err != nil {
			return false
		}
		state, failed := syscall.WaitForSingleObject(agent, 0)
		return failed == nil && state == syscall.WAIT_TIMEOUT
	}
}
