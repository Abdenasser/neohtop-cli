package monitor

// Windows includes idle time in the kernel counter (System).
func windowsCPUUsage(prev, current cpuTimes) float32 {
	total := int64(current.System+current.User) - int64(prev.System+prev.User)
	idle := int64(current.Idle) - int64(prev.Idle)
	if total <= 0 || idle < 0 || idle >= total {
		return 0
	}
	return float32(total-idle) / float32(total) * 100
}
