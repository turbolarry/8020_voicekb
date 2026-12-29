import QtQuick 2.6
import Sailfish.Silica 1.0
import Nemo.Configuration 1.0

ApplicationWindow {
    id: app
    allowedOrientations: Orientation.Portrait
    ConfigurationValue {
        id: enabledLayouts
        key: "/sailfish/text_input/enabled_layouts"
        defaultValue: []
    }
    ConfigurationValue {
        id: activeLayout
        key: "/sailfish/text_input/active_layout"
        defaultValue: ""
    }
    readonly property bool available: {
        var list = enabledLayouts.value
        for (var i = 0; list && i < list.length; ++i)
            if (list[i] === "callback_compact.qml") return true
        return false
    }
    readonly property bool selected: available && activeLayout.value === "callback_compact.qml"
    initialPage: Component {
        Page {
            id: page
            SilicaFlickable {
                anchors.fill: parent
                contentHeight: content.height + Theme.paddingLarge
                Column {
                    id: content
                    width: page.width
                    spacing: Theme.paddingMedium
                    PageHeader { title: "8020 Voice KB" }
                    Image {
                        anchors.horizontalCenter: parent.horizontalCenter
                        width: 86
                        height: width
                        source: "/usr/share/icons/hicolor/108x108/apps/callback-compact.png"
                    }
                    Label {
                        anchors.horizontalCenter: parent.horizontalCenter
                        width: parent.width - 2 * Theme.horizontalPageMargin
                        horizontalAlignment: Text.AlignHCenter
                        color: Theme.highlightColor
                        wrapMode: Text.Wrap
                        text: app.selected ? "Compact selected" : app.available ? "Compact enabled" : "Compact disabled"
                    }
                    Repeater {
                        model: [
                            {title:"Keyboard settings", detail:"Open Settings → Text input → Keyboards. Keep English on. Turn English · Compact on or off there. Use Active keyboard to select it."},
                            {title:"Typing", detail:"Hold space to switch keyboards. Drag a finger to select a letter. Tap the down arrow to hide. Two quick spaces add a period. Backspace undoes a correction."},
                            {title:"Offline dictation", detail:"Tap the mic in a regular text field. Pause for 1.5 seconds or tap Stop. Tap × to cancel. Each recording lasts up to 30 seconds. Audio stays on this phone."},
                            {title:"Uninstall", detail:"Select English and turn off Compact in Text input, then remove 8020 Voice KB from the app list."},
                            {title:"Credits", detail:"Independent, modified Sailfish integration using the FUTO voice engine. Free for noncommercial use. No affiliation with FUTO, Jolla or Commodore."}
                        ]
                        Column {
                            width: content.width
                            SectionHeader { text: modelData.title }
                            Label {
                                width: parent.width - 2 * Theme.horizontalPageMargin
                                anchors.horizontalCenter: parent.horizontalCenter
                                wrapMode: Text.Wrap
                                font.pixelSize: Theme.fontSizeSmall
                                text: modelData.detail
                            }
                        }
                    }
                }
                VerticalScrollDecorator {}
            }
        }
    }
}
