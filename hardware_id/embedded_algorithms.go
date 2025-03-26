package hardware_id

/*
#cgo linux LDFLAGS: -ldl
#cgo darwin LDFLAGS: -ldl
#cgo windows LDFLAGS: -lkernel32
#include <stdlib.h>
#ifdef _WIN32
#include <windows.h>
#include <stdio.h>
#else
#include <dlfcn.h>
#endif

// we have two ways of loading shared libraries without linking
//   - dlopen on Linux and macOS
//   - LoadLibraryA on Windows
// and we need to write a few lines of boilerplate C in a cgo block

// load the shared library using dlopen or LoadLibraryA
void* loadLibrary(const char* path) {
#ifdef _WIN32
    return (void*)LoadLibraryA(path);
#else
    return dlopen(path, RTLD_NOW);
#endif
}

// look up a symbol in the loaded library using dlsym or GetProcAddress
void* lookupSymbol(void* handle, const char* symbol) {
#ifdef _WIN32
    return (void*)GetProcAddress((HMODULE)handle, symbol);
#else
    return dlsym(handle, symbol);
#endif
}

// unload the loaded library using dlclose or FreeLibrary
int closeLibrary(void* handle) {
#ifdef _WIN32
    return (FreeLibrary((HMODULE)handle)) ? 0 : -1;
#else
    return dlclose(handle);
#endif
}

// return the error string from dlopen/dlsym or a Windows-specific message
#ifdef _WIN32
static char windowsErrorBuffer[512];

const char* getDlError() {
    DWORD err = GetLastError();
    if (err == 0) {
        return "";
    }

    DWORD result = FormatMessageA(
        FORMAT_MESSAGE_FROM_SYSTEM | FORMAT_MESSAGE_IGNORE_INSERTS,
        NULL,
        err,
        0, // default language
        windowsErrorBuffer,
        sizeof(windowsErrorBuffer),
        NULL
    );

    return windowsErrorBuffer;
}
#else
const char* getDlError() {
    return dlerror();
}
#endif

// we can't call function pointers returned by lookupSymbol before casting to correct types

// trampoline for get_version: signature: const char* get_version();
static inline const char* call_get_version(void *f) {
    return ((const char* (*)())f)();
}

// trampoline for get_hardware_id: signature: const char* get_hardware_id(int algorithm);
static inline const char* call_get_hardware_id(void *f, int algo) {
    return ((const char* (*)(int))f)(algo);
}

// trampoline for get_logs: signature: const char** get_logs(int* size);
static inline const char** call_get_logs(void *f, int* size) {
    return ((const char** (*)(int*))f)(size);
}
*/
import "C"

import (
	"embed"
	"fmt"
	"os"
	"path"
	"runtime"
	"unsafe"
)

// we use go:embed to embed all the binaries
//
//go:embed lib/**/*
var embeddedBinaries embed.FS

// enum for hardware ID algorithms
type HardwareIdAlgorithm int

const (
	Default HardwareIdAlgorithm = iota
	WindowsHardwareFingerprintId
	WindowsComputerSystemProductId
	WindowsCryptographyId
	LinuxMachineId
	CloudPlatformsId
)

// resolveEmbeddedPath uses runtime.GOOS and runtime.GOARCH to pick the correct version of the shared lib at runtime
func resolveEmbeddedPath() (string, error) {
	goos := runtime.GOOS     // "linux", "darwin", "windows"
	goarch := runtime.GOARCH // "amd64", "arm64", etc.

	var osName string
	var archName string
	var libVariant string
	var fileName string

	switch goos {
	case "windows":
		osName = "windows"
		switch goarch {
		case "amd64":
			archName = "x64"
		case "arm64":
			archName = "arm64"
		case "386":
			archName = "x86"
		default:
			return "", fmt.Errorf("unsupported Windows arch: %s", goarch)
		}
		fileName = "hardware_id_generator.dll"

	case "darwin":
		osName = "macos"
		switch goarch {
		case "amd64":
			archName = "x86_64"
		case "arm64":
			archName = "arm64"
		default:
			return "", fmt.Errorf("unsupported macOS arch: %s", goarch)
		}
		fileName = "libhardware_id_generator.so"

	case "linux":
		osName = "linux"

		// arch mapping
		switch goarch {
		case "amd64":
			archName = "x86_64"
		case "386":
			archName = "i686"
		case "arm":
			archName = "arm"
		case "arm64":
			archName = "aarch64"
		case "ppc64le", "riscv64", "s390x":
			archName = goarch
		default:
			return "", fmt.Errorf("unsupported Linux arch: %s", goarch)
		}
		libVariant = "glibc"
		fileName = "libhardware_id_generator.so"

	default:
		return "", fmt.Errorf("unsupported OS: %s", goos)
	}

	if goos == "linux" {
		return path.Join("lib", osName, archName, libVariant, fileName), nil
	}
	return path.Join("lib", osName, archName, fileName), nil
}

// lookupSymbol looks up a symbol by name in the loaded library.
func lookupSymbol(handle unsafe.Pointer, name string) unsafe.Pointer {
	cName := C.CString(name)
	defer C.free(unsafe.Pointer(cName))
	sym := C.lookupSymbol(handle, cName)
	if sym == nil {
		errStr := C.getDlError()
		fmt.Fprintf(os.Stderr, "dlsym error for symbol %s: %s\n", name, C.GoString(errStr))
		os.Exit(1)
	}
	return sym
}

// LoadLibrary writes the embedded binary to a temp file and calls the cgo loader
func LoadLibrary() (unsafe.Pointer, error) {
	libPath, err := resolveEmbeddedPath()
	if err != nil {
		return nil, err
	}

	// read the embedded shared lib binary
	data, err := embeddedBinaries.ReadFile(libPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read embedded file: %w", err)
	}

	// create temp file for writing the embedded shared lib binary
	tmpFile, err := os.CreateTemp("", path.Base(libPath))
	if err != nil {
		return nil, fmt.Errorf("failed to create temp file: %w", err)
	}

	// actually write the binary
	if _, err := tmpFile.Write(data); err != nil {
		return nil, fmt.Errorf("failed to write temp file: %w", err)
	}
	tmpFile.Close()

	// we need to set executable flag on Linux and macOS
	if runtime.GOOS != "windows" {
		_ = os.Chmod(tmpFile.Name(), 0755)
	}

	cPath := C.CString(tmpFile.Name())
	defer C.free(unsafe.Pointer(cPath))

	handle := C.loadLibrary(cPath)
	if handle == nil {
		errStr := C.getDlError()
		return nil, fmt.Errorf("failed to load library: %s", C.GoString(errStr))
	}

	return handle, nil
}

// CloseLibrary closes the loaded library
func CloseLibrary(handle unsafe.Pointer) error {
	if handle == nil {
		return nil
	}
	ret := C.closeLibrary(handle)
	if ret != 0 {
		errStr := C.getDlError()
		return fmt.Errorf("failed to close library: %s", C.GoString(errStr))
	}
	return nil
}

// GetVersion wraps the get_version function from the shared library
func GetVersion(handle unsafe.Pointer) (string, error) {
	cName := C.CString("get_version")
	defer C.free(unsafe.Pointer(cName))

	sym := C.lookupSymbol(handle, cName)
	if sym == nil {
		errStr := C.getDlError()
		return "", fmt.Errorf("failed to lookup get_version: %s", C.GoString(errStr))
	}

	versionC := C.call_get_version(sym)
	return C.GoString(versionC), nil
}

// GetHardwareId wraps the get_hardware_id function from the shared library.
// the 'algorithm' parameter specifies the hardware ID algorithm, see enum on top of file
func GetHardwareId(handle unsafe.Pointer, algorithm HardwareIdAlgorithm) (string, error) {
	cName := C.CString("get_hardware_id")
	defer C.free(unsafe.Pointer(cName))

	sym := C.lookupSymbol(handle, cName)
	if sym == nil {
		errStr := C.getDlError()
		return "", fmt.Errorf("failed to lookup get_hardware_id: %s", C.GoString(errStr))
	}

	hardwareIdC := C.call_get_hardware_id(sym, C.int(algorithm))
	return C.GoString(hardwareIdC), nil
}

// GetLogs wraps the get_logs function from the shared library and returns the log entries.
// WARNING: the log buffer gets deleted if you unload the library before fetching logs
func GetLogs(handle unsafe.Pointer) ([]string, error) {
	cName := C.CString("get_logs")
	defer C.free(unsafe.Pointer(cName))

	sym := C.lookupSymbol(handle, cName)
	if sym == nil {
		errStr := C.getDlError()
		return nil, fmt.Errorf("failed to lookup get_logs: %s", C.GoString(errStr))
	}

	var size C.int
	logsC := C.call_get_logs(sym, &size)
	n := int(size)
	logsSlice := (*[1 << 20]*C.char)(unsafe.Pointer(logsC))[:n:n]
	logs := make([]string, n)
	for i, cstr := range logsSlice {
		logs[i] = C.GoString(cstr)
	}
	return logs, nil
}
