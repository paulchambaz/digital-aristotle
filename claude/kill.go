package claude

import (
	"os"
	"strconv"
	"strings"
	"syscall"
)

// kill stops a process of Claude Code and everything it started. Its process group is not enough:
// the commands Claude leaves running in the background are put in sessions of their own, so they
// are found by their parents, before the process they hang from is gone.
func kill(pid int) error {
	all := append(descendants(pid), pid)
	err := syscall.Kill(-pid, syscall.SIGKILL)
	for _, p := range all {
		_ = syscall.Kill(p, syscall.SIGKILL)
	}
	return err
}

// descendants are the processes started by pid, at any depth, as /proc tells them.
func descendants(pid int) []int {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil
	}
	children := map[int][]int{}
	for _, e := range entries {
		p, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		stat, err := os.ReadFile("/proc/" + e.Name() + "/stat")
		if err != nil {
			continue
		}
		// pid (comm) state ppid …: comm may hold spaces and parentheses.
		_, rest, ok := strings.Cut(string(stat[strings.LastIndexByte(string(stat), ')')+1:]), " ")
		if !ok {
			continue
		}
		fields := strings.Fields(rest)
		if len(fields) < 2 {
			continue
		}
		if parent, err := strconv.Atoi(fields[1]); err == nil {
			children[parent] = append(children[parent], p)
		}
	}
	var out []int
	queue := []int{pid}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		for _, c := range children[p] {
			out = append(out, c)
			queue = append(queue, c)
		}
	}
	return out
}
