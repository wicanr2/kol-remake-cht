package game

/*
#cgo LDFLAGS: -framework CoreFoundation
#include <CoreFoundation/CoreFoundation.h>
#include <string.h>

static int kol_preferred_languages(char *buffer, int capacity) {
    CFArrayRef languages = CFLocaleCopyPreferredLanguages();
    if (!languages) return 0;
    int used = 0;
    for (CFIndex i = 0; i < CFArrayGetCount(languages) && used + 2 < capacity; ++i) {
        CFTypeRef value = CFArrayGetValueAtIndex(languages, i);
        if (CFGetTypeID(value) != CFStringGetTypeID()) continue;
        if (CFStringGetCString((CFStringRef)value, buffer + used, capacity - used - 1, kCFStringEncodingUTF8)) {
            used += (int)strlen(buffer + used);
            buffer[used++] = '\n';
        }
    }
    CFRelease(languages);
    return used;
}
*/
import "C"

import (
	"strings"
	"unsafe"
)

// https://developer.apple.com/documentation/corefoundation/cflocalecopypreferredlanguages()
func nativeSystemLanguages() []string {
	buffer := make([]byte, 4096)
	n := C.kol_preferred_languages((*C.char)(unsafe.Pointer(&buffer[0])), C.int(len(buffer)))
	if n <= 0 {
		return nil
	}
	return strings.Split(string(buffer[:int(n)]), "\n")
}
