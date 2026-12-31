//go:build !linux

// Non-Linux no-ops for the Linux page-cache hints (Phase 8C-2). Keeps the
// same API everywhere with zero platform-specific overhead.
package fsopt

import "os"

// AdviseSequential is a no-op on non-Linux systems.
func AdviseSequential(*os.File) {}

// AdviseDontNeed is a no-op on non-Linux systems.
func AdviseDontNeed(*os.File) {}
