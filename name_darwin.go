//go:build darwin

package main

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Foundation
#include <Foundation/Foundation.h>
#include <stdlib.h>

static void setProcessName(const char *name) {
	NSString *value = [NSString stringWithUTF8String:name];
	[[NSProcessInfo processInfo] setProcessName:value];
	// 未打包运行时主 bundle 没有 CFBundleName，菜单栏会退回可执行文件名。
	id info = [[NSBundle mainBundle] infoDictionary];
	if ([info respondsToSelector:@selector(setObject:forKey:)]) {
		[(NSMutableDictionary *)info setObject:value forKey:@"CFBundleName"];
		[(NSMutableDictionary *)info setObject:value forKey:@"CFBundleDisplayName"];
	}
}
*/
import "C"

import "unsafe"

// setDisplayName 让未打包运行时的菜单栏也显示 Travisher。
func setDisplayName(name string) {
	cName := C.CString(name)
	defer C.free(unsafe.Pointer(cName))
	C.setProcessName(cName)
}
