pragma ComponentBehavior: Bound

import QtQuick
import Quickshell
import Quickshell.Wayland

// Scratch probe for the pink ribbon overlay: verifies (1) that a Region with a
// subtractive hole works as a click-through mask, (2) that a pointer enter
// carries exact window-local coordinates, (3) the latency from mask change to
// enter, and (4) that a hole around the known position stays silent.

ShellRoot {
    id: root

    property bool probeOn: false
    property bool haveFix: false
    property real holeX: 0
    property real holeY: 0
    property real holeR: 40
    property real probeStart: 0
    property int cycle: 0
    property int enters: 0

    function say(text: string): void {
        console.log("[proto " + Date.now() + "] " + text);
    }

    Timer {
        interval: 2500
        running: true
        repeat: true

        onTriggered: {
            root.cycle += 1;
            if (root.haveFix && root.cycle % 2 === 1) {
                root.holeR = 40;
                root.say("probe " + root.cycle + " silent-guess hole at " + root.holeX + "," + root.holeY);
            } else {
                root.holeX = root.winW / 2;
                root.holeY = root.winH / 2;
                root.holeR = 40;
                root.say("probe " + root.cycle + " center hole at " + root.holeX + "," + root.holeY);
            }
            root.probeOn = true;
            root.probeStart = Date.now();
            probeStop.start();
        }
    }

    property real winW: 0
    property real winH: 0

    Timer {
        id: probeStop

        interval: 600

        onTriggered: {
            root.probeOn = false;
            root.say("probe " + root.cycle + " ended WITHOUT enter after " + (Date.now() - root.probeStart) + "ms");
        }
    }

    Variants {
        model: Quickshell.screens

        delegate: PanelWindow {
            id: win

            required property var modelData

            screen: modelData
            visible: true
            color: "transparent"

            WlrLayershell.namespace: "systemnix:pink-ribbon-proto"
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
                    width: root.probeOn ? 0 : win.width
                    height: root.probeOn ? 0 : win.height
                }
                Region {
                    intersection: Intersection.Subtract
                    x: Math.round(root.holeX - root.holeR)
                    y: Math.round(root.holeY - root.holeR)
                    width: root.probeOn ? Math.round(root.holeR * 2) : 0
                    height: root.probeOn ? Math.round(root.holeR * 2) : 0
                }
            }

            onWidthChanged: root.winW = width
            onHeightChanged: root.winH = height

            Component.onCompleted: {
                root.say("window screen=" + modelData.name + " xy=" + modelData.x + "," + modelData.y + " size=" + modelData.width + "x" + modelData.height + " dpr=" + modelData.devicePixelRatio + " win=" + win.width + "x" + win.height + " winDpr=" + win.devicePixelRatio);
            }

            MouseArea {
                anchors.fill: parent
                hoverEnabled: true
                acceptedButtons: Qt.AllButtons

                onEntered: mouse => {
                    root.enters += 1;
                    root.say("ENTER after " + (Date.now() - root.probeStart) + "ms local=" + mouse.x + "," + mouse.y + " screen=" + modelData.name);
                    root.holeX = mouse.x;
                    root.holeY = mouse.y;
                    root.haveFix = true;
                    root.probeOn = false;
                    probeStop.stop();
                }

                onPositionChanged: mouse => {
                    if (root.enters < 6)
                        root.say("MOVE local=" + mouse.x + "," + mouse.y);
                }

                onExited: {
                    root.say("EXIT");
                }

                onPressed: mouse => {
                    root.say("PRESS (would be lost) button=" + mouse.button + " local=" + mouse.x + "," + mouse.y);
                }
            }
        }
    }
}
