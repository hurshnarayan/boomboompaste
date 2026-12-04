//go:build darwin

package clipboard

/*
#cgo darwin CFLAGS: -x objective-c -fobjc-arc
#cgo darwin LDFLAGS: -framework Cocoa

#import <Cocoa/Cocoa.h>
#include <stdlib.h>
#include <string.h>

static int bbpCopyFileToPasteboard(const char *cpath) {
	@autoreleasepool {
		if (!cpath) return 0;
		NSString *path = [NSString stringWithUTF8String:cpath];
		if (!path) return 0;
		NSURL *url = [NSURL fileURLWithPath:path];
		if (!url) return 0;
		NSPasteboard *pb = [NSPasteboard generalPasteboard];
		[pb clearContents];
		return [pb writeObjects:@[url]] ? 1 : 0;
	}
}

static int bbpReadClipboard(char **outPath, char **outName, void **outData, size_t *outLen) {
	@autoreleasepool {
		NSPasteboard *pb = [NSPasteboard generalPasteboard];

		NSArray *urls = [pb readObjectsForClasses:@[[NSURL class]]
		                                  options:@{NSPasteboardURLReadingFileURLsOnlyKey: @YES}];
		for (NSURL *url in urls) {
			NSString *p = [url path];
			if (p && [p length] > 0) {
				*outPath = strdup([p UTF8String]);
				break;
			}
		}

		NSString *name = nil;
		NSData *data = [pb dataForType:NSPasteboardTypePNG];
		if (data && [data length] > 0) {
			name = @"clipboard_capture.png";
		} else {
			data = [pb dataForType:@"public.jpeg"];
			if (data && [data length] > 0) {
				name = @"clipboard_capture.jpg";
			}
		}
		if (!data || [data length] == 0) {
			data = [pb dataForType:@"org.webmproject.webp"];
			if (data && [data length] > 0) {
				name = @"clipboard_capture.webp";
			}
		}
		if (!data || [data length] == 0) {
			NSData *tiff = [pb dataForType:NSPasteboardTypeTIFF];
			if (tiff && [tiff length] > 0) {
				NSBitmapImageRep *rep = [NSBitmapImageRep imageRepWithData:tiff];
				if (rep) {
					data = [rep representationUsingType:NSBitmapImageFileTypePNG properties:@{}];
					if (data && [data length] > 0) {
						name = @"clipboard_capture.png";
					}
				}
			}
		}

		if (data && [data length] > 0 && name) {
			size_t n = (size_t)[data length];
			void *buf = malloc(n);
			if (buf) {
				memcpy(buf, [data bytes], n);
				*outName = strdup([name UTF8String]);
				*outData = buf;
				*outLen = n;
			}
		}

		return (*outPath != NULL || *outData != NULL) ? 1 : 0;
	}
}
*/
import "C"

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unsafe"
)

// ClipboardImage holds raw image bytes read from the macOS pasteboard.
type ClipboardImage struct {
	FileName string
	Data     []byte
}

// CopyFile puts a file URL onto the macOS pasteboard so Cmd+V pastes the exact
// processed file into Finder, browsers, and upload forms.
func CopyFile(filePath string) error {
	absPath, err := filepath.Abs(filePath)
	if err != nil {
		return err
	}
	cpath := C.CString(absPath)
	defer C.free(unsafe.Pointer(cpath))
	if C.bbpCopyFileToPasteboard(cpath) == 0 {
		return fmt.Errorf("could not write file to macOS pasteboard")
	}
	return nil
}

// ReadImage reads either a copied image file URL or image data (PNG/JPEG/WebP/TIFF)
// from the macOS pasteboard.
func ReadImage() (ClipboardImage, error) {
	var cPath *C.char
	var cName *C.char
	var cData unsafe.Pointer
	var cLen C.size_t

	defer func() {
		if cPath != nil {
			C.free(unsafe.Pointer(cPath))
		}
		if cName != nil {
			C.free(unsafe.Pointer(cName))
		}
		if cData != nil {
			C.free(cData)
		}
	}()

	if C.bbpReadClipboard(&cPath, &cName, &cData, &cLen) == 0 {
		return ClipboardImage{}, fmt.Errorf("no image found in clipboard")
	}

	if cPath != nil {
		p := C.GoString(cPath)
		if isImageExt(p) {
			if data, err := os.ReadFile(p); err == nil {
				return ClipboardImage{
					FileName: filepath.Base(p),
					Data:     data,
				}, nil
			}
		}
	}

	if cData != nil && cLen > 0 {
		name := "clipboard_capture.png"
		if cName != nil {
			name = C.GoString(cName)
		}
		return ClipboardImage{
			FileName: name,
			Data:     C.GoBytes(cData, C.int(cLen)),
		}, nil
	}

	return ClipboardImage{}, fmt.Errorf("no image found in clipboard")
}

func isImageExt(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".jpg", ".jpeg", ".png", ".webp", ".bmp", ".gif":
		return true
	default:
		return false
	}
}
