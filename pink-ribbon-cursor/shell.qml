pragma ComponentBehavior: Bound

import QtQuick
import Quickshell
import Quickshell.Io
import Quickshell.Wayland

// Pink ribbon pointer decoration. This is a second Quickshell instance: one
// transparent layer window per screen on the overlay layer, which draws a
// bow beside the pointer and keeps a "hole probe" on it.
//
// The probe: the window's input region is the whole screen minus a hole
// around the estimated pointer position. While the estimate is right, the
// pointer sits in the hole and nothing is captured. When the estimate is
// wrong, the compositor hands this surface pointer focus, the exact position
// arrives in onEntered, and the hole moves under the pointer again. The
// tracker process behind it integrates the pointer deltas and owns the state.

ShellRoot {
    id: root

    // ----- configuration, all of it from the unit's environment
    readonly property string artworkDir: Quickshell.env("PINK_RIBBON_ARTWORK")
    readonly property var meta: JSON.parse(Quickshell.env("PINK_RIBBON_META"))
    readonly property real bowWidth: Number(Quickshell.env("PINK_RIBBON_SIZE"))
    readonly property real anchorX: Number(Quickshell.env("PINK_RIBBON_ANCHOR_X"))
    readonly property real anchorY: Number(Quickshell.env("PINK_RIBBON_ANCHOR_Y"))
    readonly property real holeRadius: Number(Quickshell.env("PINK_RIBBON_HOLE_RADIUS"))
    readonly property real fadeMs: Number(Quickshell.env("PINK_RIBBON_FADE_MS"))
    readonly property bool verbose: Quickshell.env("PINK_RIBBON_DEBUG") === "1"

    readonly property real scaleFactor: bowWidth / meta.width
    readonly property real bowHeight: meta.height * scaleFactor
    readonly property real hotspotX: meta.hotspotX * scaleFactor
    readonly property real hotspotY: meta.hotspotY * scaleFactor

    // ----- tracker state
    property real pointerX: 0
    property real pointerY: 0
    property string pointerScreen: ""
    property bool known: false
    property string probe: "off"
    property int ribbonState: 0
    property int frame: 0
    property real holdUntil: 0
    property real lastFixAt: 0
    property int restarts: 0

    readonly property bool shown: ribbonState !== 0 && known

    onRibbonStateChanged: root.log("state " + ribbonState + " probe " + probe + " known " + known + " at " + Math.round(pointerX) + "," + Math.round(pointerY) + " screen " + pointerScreen)

    function log(message: string): void {
        if (verbose)
            console.log("[pink-ribbon " + Date.now() + "] " + message);
    }

    function sendOutputs(): void {
        const outputs = Quickshell.screens.map(screen => ({
            name: screen.name,
            x: screen.x,
            y: screen.y,
            width: screen.width,
            height: screen.height
        }));
        tracker.write(JSON.stringify({
            type: "outputs",
            outputs: outputs
        }) + "\n");
    }

    function onTrackerLine(line: string): void {
        let report;
        try {
            report = JSON.parse(line);
        } catch (error) {
            console.warn("[pink-ribbon] unreadable tracker line: " + line);
            return;
        }
        if (report.type !== "pos")
            return;
        // A fix we just sent is newer than anything the tracker had: for a
        // moment its own lines still carry the stale position.
        const holding = Date.now() < root.holdUntil;
        if (!holding) {
            root.pointerX = report.x;
            root.pointerY = report.y;
        }
        root.pointerScreen = report.output ?? "";
        root.known = report.known === true;
        root.probe = report.probe ?? "off";
        root.ribbonState = report.state ?? 0;
    }

    // fix() forwards an exact pointer position to the tracker and adopts it
    // right away, so that the hole moves before the tracker answers.
    function fix(screenName: string, globalX: real, globalY: real): void {
        root.pointerX = globalX;
        root.pointerY = globalY;
        root.pointerScreen = screenName;
        root.known = true;
        root.holdUntil = Date.now() + 60;
        root.lastFixAt = Date.now();
        tracker.write(JSON.stringify({
            type: "fix",
            x: globalX,
            y: globalY,
            output: screenName
        }) + "\n");
    }

    Connections {
        target: Quickshell

        function onScreensChanged(): void {
            root.sendOutputs();
        }
    }

    Process {
        id: tracker

        command: [Quickshell.env("PINK_RIBBON_TRACKER")].concat(JSON.parse(Quickshell.env("PINK_RIBBON_TRACKER_ARGS")))
        stdinEnabled: true

        stdout: SplitParser {
            onRead: line => root.onTrackerLine(line)
        }

        stderr: SplitParser {
            onRead: line => console.log("[pink-ribbon] tracker: " + line)
        }

        onStarted: {
            root.restarts = 0;
            root.sendOutputs();
        }

        onExited: (code, status) => {
            console.warn("[pink-ribbon] tracker exited with code " + code + ", restarting");
            root.known = false;
            root.ribbonState = 0;
            root.restarts += 1;
            restartTimer.interval = Math.min(30000, 1000 * Math.pow(2, Math.min(root.restarts, 5)));
            restartTimer.start();
        }
    }

    Timer {
        id: restartTimer

        onTriggered: tracker.running = true
    }

    Timer {
        id: frameTimer

        interval: root.ribbonState === 2 ? root.meta.frameMs : root.meta.idleFrameMs
        running: root.shown
        repeat: true

        onTriggered: root.frame = (root.frame + 1) % root.meta.frames
    }

    Component.onCompleted: tracker.running = true

    Timer {
        interval: 2000
        running: root.verbose
        repeat: true

        onTriggered: root.log("tick shown " + root.shown + " state " + root.ribbonState + " probe " + root.probe + " known " + root.known + " at " + Math.round(root.pointerX) + "," + Math.round(root.pointerY) + " screen " + root.pointerScreen)
    }

    Variants {
        model: Quickshell.screens

        delegate: PanelWindow {
            id: win

            required property var modelData

            readonly property bool isPointerScreen: modelData.name === root.pointerScreen
            readonly property real localX: root.pointerX - modelData.x
            readonly property real localY: root.pointerY - modelData.y
            readonly property bool holeHere: root.probe === "hole" && isPointerScreen
            readonly property bool fullHere: root.probe === "full"

            screen: modelData
            visible: true
            color: "transparent"

            WlrLayershell.namespace: "pink-ribbon:cursor"
            WlrLayershell.layer: WlrLayer.Overlay
            WlrLayershell.exclusionMode: ExclusionMode.Ignore
            WlrLayershell.keyboardFocus: WlrKeyboardFocus.None

            anchors {
                top: true
                bottom: true
                left: true
                right: true
            }

            mask: Region {
                Region {
                    x: 0
                    y: 0
                    width: win.width
                    height: win.height
                }
                Region {
                    intersection: Intersection.Subtract
                    x: 0
                    y: 0
                    width: win.holeHere || win.fullHere ? 0 : win.width
                    height: win.holeHere || win.fullHere ? 0 : win.height
                }
                Region {
                    intersection: Intersection.Subtract
                    x: Math.round(win.localX - root.holeRadius)
                    y: Math.round(win.localY - root.holeRadius)
                    width: win.holeHere ? Math.round(root.holeRadius * 2) : 0
                    height: win.holeHere ? Math.round(root.holeRadius * 2) : 0
                }
            }

            MouseArea {
                id: area

                anchors.fill: parent
                hoverEnabled: true
                acceptedButtons: Qt.AllButtons

                onEntered: {
                    root.log("enter on " + win.modelData.name + " at " + area.mouseX + "," + area.mouseY + " (estimate " + Math.round(win.localX) + "," + Math.round(win.localY) + ")");
                    root.fix(win.modelData.name, area.mouseX + win.modelData.x, area.mouseY + win.modelData.y);
                }

                onPositionChanged: mouse => {
                    const now = Date.now();
                    if (now - root.lastFixAt >= 12)
                        root.fix(win.modelData.name, mouse.x + win.modelData.x, mouse.y + win.modelData.y);
                }

                onPressed: mouse => {
                    console.warn("[pink-ribbon] a click reached the overlay while it probed the pointer (button " + mouse.button + ")");
                }
            }

            Item {
                id: ribbon

                x: win.localX + root.anchorX
                y: win.localY + root.anchorY
                visible: opacity > 0.01
                opacity: root.shown && win.isPointerScreen ? 1 : 0
                scale: root.shown && win.isPointerScreen ? 1 : 0.6

                onOpacityChanged: root.log("ribbon opacity " + opacity.toFixed(2) + " visible " + visible + " at " + Math.round(x) + "," + Math.round(y) + " pointer screen " + win.isPointerScreen)

                Behavior on opacity {
                    NumberAnimation {
                        duration: root.fadeMs
                        easing.type: Easing.OutCubic
                    }
                }

                Behavior on scale {
                    NumberAnimation {
                        duration: root.fadeMs
                        easing.type: Easing.OutBack
                    }
                }

                Repeater {
                    model: root.meta.frames

                    Image {
                        required property int index

                        x: -root.hotspotX
                        y: -root.hotspotY
                        width: root.bowWidth
                        height: root.bowHeight
                        source: root.artworkDir + "/frames/frame-" + String(index).padStart(2, "0") + "@2x.png"
                        smooth: true
                        mipmap: true
                        visible: index === root.frame
                        onStatusChanged: {
                            if (status === Image.Error)
                                console.warn("[pink-ribbon] cannot load frame " + index + " from " + root.artworkDir);
                        }
                    }
                }
            }
        }
    }
}
