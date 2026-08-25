//go:build windows

package pipeline_test

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"unsafe"

	"github.com/winezer0/parser/languages/golang"
)

const fullPipelinePeakHelperEnv = "MG_FULL_PIPELINE_PEAK_HELPER"

type processMemoryCounters struct {
	cb                         uint32
	pageFaultCount             uint32
	peakWorkingSetSize         uintptr
	workingSetSize             uintptr
	quotaPeakPagedPoolUsage    uintptr
	quotaPagedPoolUsage        uintptr
	quotaPeakNonPagedPoolUsage uintptr
	quotaNonPagedPoolUsage     uintptr
	pagefileUsage              uintptr
	peakPagefileUsage          uintptr
}

func currentPeakWorkingSet() (uint64, error) {
	psapi := syscall.NewLazyDLL("psapi.dll")
	getProcessMemoryInfo := psapi.NewProc("GetProcessMemoryInfo")
	counters := processMemoryCounters{cb: uint32(unsafe.Sizeof(processMemoryCounters{}))}
	handle, err := syscall.GetCurrentProcess()
	if err != nil {
		return 0, err
	}
	result, _, callErr := getProcessMemoryInfo.Call(
		uintptr(handle),
		uintptr(unsafe.Pointer(&counters)),
		uintptr(unsafe.Sizeof(counters)),
	)
	if result == 0 {
		return 0, callErr
	}
	return uint64(counters.peakWorkingSetSize), nil
}

func TestFullParserPeakWorkingSetWindows(t *testing.T) {
	if os.Getenv(fullPipelinePeakHelperEnv) == "1" {
		result, err := golang.NewGoExtractor().Extract("large.go", fullPipelineLargeGoSource(), nil)
		if err != nil {
			fmt.Fprintf(os.Stderr, "full parser extraction failed: %v\n", err)
			os.Exit(1)
		}
		if result == nil || result.FileFactIndex == nil {
			fmt.Fprintln(os.Stderr, "full parser extraction returned incomplete facts")
			os.Exit(1)
		}
		peak, err := currentPeakWorkingSet()
		if err != nil {
			fmt.Fprintf(os.Stderr, "peak working set query failed: %v\n", err)
			os.Exit(1)
		}
		var memory runtime.MemStats
		runtime.ReadMemStats(&memory)
		fmt.Printf("FULL_PIPELINE_PEAK_WORKING_SET=%d\n", peak)
		fmt.Printf("FULL_PIPELINE_HEAP_ALLOC=%d\n", memory.HeapAlloc)
		return
	}

	command := exec.Command(os.Args[0], "-test.run=^TestFullParserPeakWorkingSetWindows$", "-test.v")
	command.Env = append(os.Environ(), fullPipelinePeakHelperEnv+"=1")
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("full parser peak helper failed: %v\n%s", err, output)
	}
	peak := parsePeakMetric(t, string(output), "FULL_PIPELINE_PEAK_WORKING_SET")
	heap := parsePeakMetric(t, string(output), "FULL_PIPELINE_HEAP_ALLOC")
	t.Logf("full parser peak working set: %d bytes; heap alloc at completion: %d bytes", peak, heap)
}

func parsePeakMetric(t *testing.T, output, key string) uint64 {
	t.Helper()
	prefix := key + "="
	for _, line := range strings.Split(output, "\n") {
		if strings.HasPrefix(line, prefix) {
			value, err := strconv.ParseUint(strings.TrimSpace(strings.TrimPrefix(line, prefix)), 10, 64)
			if err != nil {
				t.Fatalf("invalid %s metric: %v", key, err)
			}
			return value
		}
	}
	t.Fatalf("missing %s metric in helper output:\n%s", key, output)
	return 0
}
