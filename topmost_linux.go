//go:build linux && cgo

package main

/*
#cgo pkg-config: x11
#include <stdlib.h>
#include <string.h>
#include <X11/Xatom.h>
#include <X11/Xlib.h>

static int set_window_above(unsigned long window, int enabled) {
	Display *display = XOpenDisplay(NULL);
	if (display == NULL) {
		return 1;
	}

	Atom wm_state = XInternAtom(display, "_NET_WM_STATE", False);
	Atom wm_above = XInternAtom(display, "_NET_WM_STATE_ABOVE", False);
	Atom wm_stays_on_top = XInternAtom(display, "_NET_WM_STATE_STAYS_ON_TOP", False);

	XEvent event;
	memset(&event, 0, sizeof(event));
	event.xclient.type = ClientMessage;
	event.xclient.serial = 0;
	event.xclient.send_event = True;
	event.xclient.display = display;
	event.xclient.window = (Window)window;
	event.xclient.message_type = wm_state;
	event.xclient.format = 32;
	event.xclient.data.l[0] = enabled ? 1 : 0;
	event.xclient.data.l[1] = wm_above;
	event.xclient.data.l[2] = wm_stays_on_top;
	event.xclient.data.l[3] = 1;
	event.xclient.data.l[4] = 0;

	Window root = DefaultRootWindow(display);
	Status sent = XSendEvent(display, root, False, SubstructureRedirectMask|SubstructureNotifyMask, &event);
	XFlush(display);
	XCloseDisplay(display);
	return sent ? 0 : 2;
}
*/
import "C"

import (
	"errors"
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver"
)

func setAlwaysOnTop(window fyne.Window, enabled bool) error {
	native, ok := window.(driver.NativeWindow)
	if !ok {
		return errors.New("当前窗口不支持原生扩展")
	}

	var nativeErr error
	native.RunNative(func(context any) {
		x11, ok := context.(driver.X11WindowContext)
		if !ok || x11.WindowHandle == 0 {
			nativeErr = errors.New("当前窗口环境不是 X11")
			return
		}
		enabledFlag := C.int(0)
		if enabled {
			enabledFlag = 1
		}
		if code := C.set_window_above(C.ulong(x11.WindowHandle), enabledFlag); code != 0 {
			nativeErr = fmt.Errorf("X11 置顶失败：%d", int(code))
		}
	})
	return nativeErr
}
