//go:build darwin

package main

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework AppKit
#import <AppKit/AppKit.h>

// The presses of the left and right buttons since the last take.
static int ekDowns[2];
static id ekMonitor;

// ekWatch starts counting presses, once the application exists. The game's
// window library takes events from the application, which shows each to
// this monitor first; the monitor passes it on unchanged.
static void ekWatch(void) {
	if (ekMonitor != nil || NSApp == nil) return;
	ekMonitor = [[NSEvent addLocalMonitorForEventsMatchingMask:(NSEventMaskLeftMouseDown | NSEventMaskRightMouseDown)
		handler:^NSEvent *(NSEvent *event) {
			if ([event type] == NSEventTypeLeftMouseDown) ekDowns[0]++;
			else ekDowns[1]++;
			return event;
		}] retain];
}

static int ekTake(int button) {
	ekWatch();
	int n = ekDowns[button];
	ekDowns[button] = 0;
	return n;
}
*/
import "C"

// osClicks gives the presses macOS saw since the last call. The window
// library on macOS keeps only whether a button is down, so a click that is
// pressed and let go between two frames, as a trackpad tap often is, would
// be lost (#280).
func osClicks() (left, right bool) { return C.ekTake(0) > 0, C.ekTake(1) > 0 }
