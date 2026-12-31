#import <Cocoa/Cocoa.h>
#include <assert.h>

#ifndef FTE_TRAY_INTEGRATION
static NSArray<NSString *> *received;
static int lastAction;
static NSString *responseID;
static int accepted;
void fteTrayRespond(char *id, int accept) {
    responseID = [NSString stringWithUTF8String:id];
    accepted = accept;
}
void fteTrayAction(int action) { lastAction = action; }
void fteTrayDrop(char *payload) {
    NSData *data = [[NSString stringWithUTF8String:payload] dataUsingEncoding:NSUTF8StringEncoding];
    received = [[NSJSONSerialization JSONObjectWithData:data options:0 error:NULL] copy];
}
#endif

#include "../tray_native_darwin.m"

@interface FTEDragFixture : NSObject
@property(retain) NSPasteboard *draggingPasteboard;
@property NSDragOperation draggingSourceOperationMask;
@end
@implementation FTEDragFixture
@end

// Hit-test AppKit's real status item, including the screen edge above its button.
static FTETrayDropView *destinationAtTopEdge(void) {
    NSView *host = item.button.window.contentView;
    NSRect frame = host.frame;
    assert(NSWidth(frame) > 0 && NSHeight(frame) > 0);
    for (CGFloat y = 0.5; y < NSHeight(frame); y++) {
        assert([host hitTest:NSMakePoint(NSMidX(frame), NSMinY(frame) + y)] == drop);
    }
    assert([drop.registeredDraggedTypes containsObject:NSPasteboardTypeFileURL]);
    return (FTETrayDropView *)[host hitTest:NSMakePoint(NSMidX(frame), NSMaxY(frame) - 0.5)];
}

static FTEDragFixture *fileDrag(NSArray<NSString *> *paths) {
    FTEDragFixture *fixture = [[[FTEDragFixture alloc] init] autorelease];
    fixture.draggingPasteboard = [NSPasteboard pasteboardWithUniqueName];
    assert(([fixture.draggingPasteboard writeObjects:@[
        [NSURL fileURLWithPath:paths[0]], [NSURL fileURLWithPath:paths[1] isDirectory:YES],
        [NSURL fileURLWithPath:paths[0]], [NSURL URLWithString:@"https://example.com/archivo"]
    ]]));
    fixture.draggingSourceOperationMask = NSDragOperationCopy | NSDragOperationMove;
    return fixture;
}

static void performDrop(FTETrayDropView *view, id<NSDraggingInfo> drag) {
    assert([view draggingEntered:drag] == NSDragOperationCopy);
    assert([view draggingUpdated:drag] == NSDragOperationCopy);
    assert(item.button.image == dropIcon);
    assert([view prepareForDragOperation:drag]);
    assert([view performDragOperation:drag]);
    [view concludeDragOperation:drag];
    [view draggingEnded:drag];
    assert(!view.accepting);
}

#ifdef FTE_TRAY_INTEGRATION
static void checkDockIcon(void) {
    // Measure the icon Wails actually handed to AppKit after startup.
    NSBitmapImageRep *icon = [NSBitmapImageRep imageRepWithData:NSApp.applicationIconImage.TIFFRepresentation];
    NSInteger width = icon.pixelsWide, mid = icon.pixelsHigh / 2;
    assert(width > 0 && width == icon.pixelsHigh);
    NSInteger left = 0, right = width;
    while (left < width && [icon colorAtX:left y:mid].alphaComponent < 0.5) left++;
    while (right > left && [icon colorAtX:right - 1 y:mid].alphaComponent < 0.5) right--;
    fprintf(stderr, "Dock icon: %ld of %ld pixels visible\n", (long)(right - left), (long)width);
    assert(fabs((double)left / width - 0.10) < 0.01);
    assert(fabs((double)(width - right) / width - 0.10) < 0.01);
}

int fteTestTrayApproval(void) {
    // A click outside the app can dismiss a transient popover between
    // broadcasts. The status menu must reopen the same request.
    if (!popover || ![requestName.stringValue isEqualToString:@"María"]) return 0;
    if (!popover.shown) [controller showApproval:nil];
    if (!popover.shown) return 0;
    assert([requestIP.stringValue isEqualToString:@"192.0.2.77"]);
    assert([acceptButton.title isEqualToString:@"Accept"]);
    [acceptButton performClick:nil];
    return 1;
}

void fteTestTrayDrop(void) {
    checkDockIcon();
    NSDictionary *env = NSProcessInfo.processInfo.environment;
    FTEDragFixture *fixture = fileDrag(@[env[@"FTE_TEST_FILE"], env[@"FTE_TEST_FOLDER"]]);
    performDrop(destinationAtTopEdge(), (id<NSDraggingInfo>)fixture);
    [fixture.draggingPasteboard releaseGlobally];
}
#else
int main(void) {
    @autoreleasepool {
        [NSApplication sharedApplication];
        [NSApp setActivationPolicy:NSApplicationActivationPolicyAccessory];
        [NSApp finishLaunching];
        NSData *bytes = [NSData dataWithContentsOfFile:@"build/icons/tray-template.png"];
        assert(bytes.length > 0);
        fteTrayCreate(bytes.bytes, bytes.length);
        [NSRunLoop.currentRunLoop runUntilDate:[NSDate dateWithTimeIntervalSinceNow:.15]];
        FTETrayDropView *view = destinationAtTopEdge();
        assert(view == drop && view.window == item.button.window);
        assert(item.button.image == idleIcon && idleIcon.template);
        assert(!copyItem.enabled && !openItem.enabled && localItem.hidden && stopItem.hidden);
        assert(!view.isAccessibilityElement && item.button.accessibilityLabel.length > 0);
        puts("PASS status item covers the full menu bar height and keeps the native button accessible");

        fteTrayLabels("{\"Abrir el enlace\":\"Open link\",\"Compartir\":\"Share\"}");
        fteTrayUpdate("Ready", "Stopped", FTETrayStart);
        assert([openItem.title isEqualToString:@"Open link"] && [startItem.title isEqualToString:@"Share"]);
        fteTrayApproval("{\"ID\":\"one\",\"IP\":\"192.0.2.1\",\"Name\":\"\",\"Title\":\"Access request\",\"Accept\":\"Accept\",\"Reject\":\"Reject\"}");
        assert(popover.shown && !approvalItem.hidden && !requestName.stringValue.length);
        fteTrayUpdate("Ready", "Stopped", FTETrayStart);
        assert(item.button.image == requestIcon && [drop.toolTip containsString:@"192.0.2.1"]);
        assert([requestIP.stringValue isEqualToString:@"192.0.2.1"]);
        NSPopover *original = popover;
        fteTrayApproval("{\"ID\":\"one\",\"IP\":\"192.0.2.1\",\"Name\":\"María\",\"Title\":\"Access request\",\"Accept\":\"Accept\",\"Reject\":\"Reject\"}");
        assert(original == popover && [requestName.stringValue isEqualToString:@"María"]);
        [acceptButton performClick:nil];
        assert(accepted && [responseID isEqualToString:@"one"] && !popover.shown);
        fteTrayApproval("{\"ID\":\"two\",\"IP\":\"2001:db8::1\",\"Name\":\"\",\"Title\":\"Access request\",\"Accept\":\"Accept\",\"Reject\":\"Reject\"}");
        assert(popover.shown && [requestIP.stringValue isEqualToString:@"2001:db8::1"]);
        [popover close];
        [controller showApproval:nil];
        assert(popover.shown);
        lastDecision = 0;
        [rejectButton performClick:nil];
        assert(!accepted && [responseID isEqualToString:@"two"]);
        fteTrayApproval("{\"ID\":\"\"}");
        assert(approvalItem.hidden && !popover);
        fteTrayLabels("{}");
        fteTrayUpdate("Listo", "Detenido", 0);
        puts("PASS localized tray, live name, persistent IP, approve, next visitor, reopen and reject");

        NSString *root = [NSTemporaryDirectory() stringByAppendingPathComponent:NSUUID.UUID.UUIDString];
        NSFileManager *files = NSFileManager.defaultManager;
        assert([files createDirectoryAtPath:root withIntermediateDirectories:YES attributes:nil error:NULL]);
        NSArray<NSString *> *paths = @[[root stringByAppendingPathComponent:@"nota con ñ y \"comillas\".txt"],
            [root stringByAppendingPathComponent:@"Carpeta de prueba"]];
        assert([files createFileAtPath:paths[0] contents:[@"Prueba" dataUsingEncoding:NSUTF8StringEncoding] attributes:nil]);
        assert([files createDirectoryAtPath:paths[1] withIntermediateDirectories:NO attributes:nil error:NULL]);
        FTEDragFixture *fixture = fileDrag(paths);
        id<NSDraggingInfo> drag = (id<NSDraggingInfo>)fixture;
        performDrop(view, drag);
        assert(received.count == paths.count);
        for (NSUInteger i = 0; i < paths.count; i++) {
            assert([[received[i] precomposedStringWithCanonicalMapping] isEqualToString:paths[i]]);
            assert([files fileExistsAtPath:received[i]]);
        }
        [received release]; received = nil;

        fixture.draggingSourceOperationMask = NSDragOperationGeneric;
        assert([view draggingEntered:drag] == NSDragOperationGeneric);
        [view draggingExited:drag];
        assert(item.button.image == idleIcon);
        fixture.draggingSourceOperationMask = NSDragOperationLink;
        assert([view draggingEntered:drag] == NSDragOperationLink);
        fteTrayUpdate("Dos elementos", "Red local", FTETrayLive | FTETrayStop);
        assert(item.button.image == dropIcon);
        [view draggingEnded:drag];
        assert(item.button.image == liveIcon && copyItem.enabled && openItem.enabled);
        assert(localItem.hidden && !stopItem.hidden && startItem.hidden);
        assert([drop.toolTip containsString:@"Red local"]);

        fixture.draggingSourceOperationMask = NSDragOperationMove;
        assert([view draggingEntered:drag] == NSDragOperationNone);
        assert(![view performDragOperation:drag]);
        fixture.draggingSourceOperationMask = NSDragOperationCopy;
        for (id object in @[@"Texto sin archivos", [NSURL URLWithString:@"https://example.com/"]]) {
            [fixture.draggingPasteboard clearContents];
            [fixture.draggingPasteboard writeObjects:@[object]];
            assert([view draggingEntered:drag] == NSDragOperationNone);
            assert(![view performDragOperation:drag]);
        }
        assert(received == nil);
        [fixture.draggingPasteboard releaseGlobally];
        assert([files removeItemAtPath:root error:NULL]);
        puts("PASS native file/folder drops, Unicode, deduplication, cancellation, rejected moves and web links");

        fteTrayUpdate("Dos elementos", "Preparando", FTETrayStop | FTETrayPreparing);
        assert(item.button.image == preparingIcon && !copyItem.enabled && [stopItem.title containsString:@"Cancelar"]);
        fteTrayUpdate("Dos elementos", "Verificando el enlace", FTETrayPreparing | FTETrayCopyLocal | FTETrayStop);
        assert(item.button.image == preparingIcon && openItem.enabled && !copyItem.enabled && !localItem.hidden);
        fteTrayUpdate("Dos elementos", "Compartiendo", FTETrayLive | FTETrayCopyLocal | FTETrayStop);
        assert(item.button.image == liveIcon && copyItem.enabled && !localItem.hidden);
        fteTrayUpdate("Dos elementos", "Solo red local", FTETrayError | FTETrayCopyLocal | FTETrayStart | FTETrayStop);
        assert(item.button.image == liveIcon && !copyItem.enabled && openItem.enabled && !localItem.hidden);
        assert(!startItem.hidden && !stopItem.hidden && [startItem.title isEqualToString:@"Reintentar"]);
        for (NSMenuItem *entry in item.menu.itemArray) {
            if (entry.tag > 0 && !entry.hidden && entry.enabled) {
                assert(entry.image);
                [item.menu performActionForItemAtIndex:[item.menu indexOfItem:entry]];
                assert(lastAction == entry.tag);
            }
        }
        fteTrayCopyFeedback(true);
        assert(item.button.image == copiedIcon);
        fteTrayUpdate("Dos elementos", "Detenido", FTETrayStart);
        assert(item.button.image == copiedIcon && !startItem.hidden && stopItem.hidden);
        [NSRunLoop.currentRunLoop runUntilDate:[NSDate dateWithTimeIntervalSinceNow:1.4]];
        assert(item.button.image == idleIcon && [startItem.title isEqualToString:@"Compartir"]);
        [[NSStatusBar systemStatusBar] removeStatusItem:item];
        puts("PASS native menu actions, LAN fallback, start/retry, live indicator and copy confirmation");
    }
    return 0;
}
#endif
