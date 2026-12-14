// This runs inside macOS's JavaScript for Automation bridge. It only queries
// CoreGraphics, including duplicate HiDPI modes hidden by the default listing.
ObjC.import("Foundation")
ObjC.import("CoreGraphics")

function pixels(mode) {
    return [Number($.CGDisplayModeGetPixelWidth(mode)), Number($.CGDisplayModeGetPixelHeight(mode))]
}

function run(argv) {
    const options = $.NSMutableDictionary.alloc.init
    options.setObjectForKey($.NSNumber.numberWithBool(true),
        ObjC.castRefToObject($.kCGDisplayShowDuplicateLowResolutionModes))

    const result = []
    for (const arg of argv) {
        const id = Number(arg)
        if (!$.CGDisplayIsOnline(id)) continue
        const current = ObjC.castRefToObject($.CGDisplayCopyDisplayMode(id))
        if (current.isNil()) continue

        const display = {
            id,
            pixels: pixels(current),
            looks_like: [Number($.CGDisplayModeGetWidth(current)), Number($.CGDisplayModeGetHeight(current))],
            hz: $.CGDisplayModeGetRefreshRate(current)
        }
        const modes = ObjC.castRefToObject($.CGDisplayCopyAllDisplayModes(id, options))
        if (!modes.isNil()) {
            display.modes = []
            for (let index = 0; index < Number(modes.count); index++) {
                const mode = modes.objectAtIndex(index)
                if ($.CGDisplayModeIsUsableForDesktopGUI(mode)) {
                    display.modes.push({pixels: pixels(mode), hz: $.CGDisplayModeGetRefreshRate(mode)})
                }
            }
        }
        result.push(display)
    }
    return JSON.stringify(result)
}
