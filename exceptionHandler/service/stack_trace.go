package service

import (
	"exceptionClass/domain"
	"runtime"
	"strings"
)

// CaptureStackTrace captures the current stack trace, skipping the specified number of frames
// skip=0 means start from the caller of CaptureStackTrace
func CaptureStackTrace(skip int) []domain.StackFrame {
	const maxDepth = 32
	var pcs [maxDepth]uintptr

	// skip+2: skip this function and runtime.Callers
	n := runtime.Callers(skip+2, pcs[:])
	if n == 0 {
		return nil
	}

	frames := make([]domain.StackFrame, 0, n)
	callFrames := runtime.CallersFrames(pcs[:n])

	for {
		frame, more := callFrames.Next()

		// Skip runtime internals
		if strings.Contains(frame.File, "runtime/") {
			if !more {
				break
			}
			continue
		}

		frames = append(frames, domain.StackFrame{
			File:     frame.File,
			Line:     frame.Line,
			Function: frame.Function,
		})

		if !more {
			break
		}
	}

	return frames
}

