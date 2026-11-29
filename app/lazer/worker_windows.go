package lazer

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Host the runtime shipped with lazer in a short-lived process. This keeps
// its native library search path and CLR state out of the renderer process.
func runBridge(install, bridge, database string) (int, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	clr, err := windows.LoadLibraryEx(filepath.Join(install, "coreclr.dll"), 0,
		windows.LOAD_LIBRARY_SEARCH_DLL_LOAD_DIR|windows.LOAD_LIBRARY_SEARCH_DEFAULT_DIRS)
	if err != nil {
		return 0, fmt.Errorf("load osu!lazer runtime: %w", err)
	}
	initialize, err := windows.GetProcAddress(clr, "coreclr_initialize")
	if err != nil {
		return 0, err
	}
	execute, err := windows.GetProcAddress(clr, "coreclr_execute_assembly")
	if err != nil {
		return 0, err
	}
	entries, err := os.ReadDir(install)
	if err != nil {
		return 0, err
	}
	var assemblies []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.EqualFold(filepath.Ext(entry.Name()), ".dll") {
			assemblies = append(assemblies, filepath.Join(install, entry.Name()))
		}
	}
	const listSeparator = ";"
	keys := utf8Pointers("TRUSTED_PLATFORM_ASSEMBLIES", "APP_PATHS", "NATIVE_DLL_SEARCH_DIRECTORIES")
	values := utf8Pointers(strings.Join(assemblies, listSeparator), filepath.Dir(bridge), install+listSeparator)
	arguments := utf8Pointers(install+string(filepath.Separator)+"osu!.exe", "DanserLazerLibrary", bridge, database)
	var host uintptr
	var domain uint32
	result, _, _ := syscall.SyscallN(initialize, uintptr(unsafe.Pointer(arguments[0])), uintptr(unsafe.Pointer(arguments[1])),
		uintptr(len(keys)), uintptr(unsafe.Pointer(&keys[0])), uintptr(unsafe.Pointer(&values[0])), uintptr(unsafe.Pointer(&host)), uintptr(unsafe.Pointer(&domain)))
	runtime.KeepAlive(keys)
	runtime.KeepAlive(values)
	if int32(result) < 0 {
		return 0, fmt.Errorf("initialize osu!lazer runtime: 0x%08x", uint32(result))
	}
	var code uint32
	result, _, _ = syscall.SyscallN(execute, host, uintptr(domain), 1, uintptr(unsafe.Pointer(&arguments[3])), uintptr(unsafe.Pointer(arguments[2])), uintptr(unsafe.Pointer(&code)))
	runtime.KeepAlive(arguments)
	if int32(result) < 0 {
		return 0, fmt.Errorf("run osu!lazer library reader: 0x%08x", uint32(result))
	}
	return int(code), nil
}

func utf8Pointers(values ...string) []*byte {
	result := make([]*byte, 0, len(values))
	for _, value := range values {
		b := append([]byte(value), 0)
		result = append(result, &b[0])
	}
	return result
}
