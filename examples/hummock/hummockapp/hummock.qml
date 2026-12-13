// Hummock — the QML scene for the custom mobile player.
//
// Every screen is ordinary QML: Rectangles, Texts, Images and clickable
// regions. The album art PNGs are assets; the layout, buttons, cards and
// popups are real widgets. The same scene is used with both mobile idioms.
Window {
  id: root
  width: 390
  height: 844
  color: "#F7F3E9"

  Rectangle {
    id: libraryScreen
    anchors.fill: parent
    color: "#F7F3E9"


    Text { id: libraryTitle; x: 24; y: 70; width: 340; height: 48; text: "Library"; font.pixelSize: 38; font.weight: 700; color: "#11100E" }
    Text { x: 24; y: 132; text: "Recently played"; font.pixelSize: 17; font.weight: 700; color: "#11100E" }

    // Recently played: a model/delegate ListView. The delegate is instantiated
    // once per track and owns the row's artwork and labels.
    ListView {
      id: libraryList
      x: 24; y: 176; width: 342; height: 486
      model: __PLAYLIST__
      delegate: Rectangle {
        height: 92
        color: "#00000000"
        Image { x: 4; y: 12; width: 68; height: 68; radius: 5; source: model.cover; fillMode: "cover" }
        Text { x: 86; y: 16; width: 214; height: 20; text: model.title; elide: true; font.pixelSize: 14; font.weight: 700; color: "#11100E" }
        Text { x: 86; y: 38; width: 214; height: 16; text: model.artist; elide: true; font.pixelSize: 11; color: "#6C6A63" }
        Text { x: 86; y: 58; width: 214; height: 14; text: model.album; elide: true; font.pixelSize: 9; color: "#8A877F" }
        Text { x: 300; y: 14; width: 42; height: 14; text: model.badge; font.pixelSize: 8; font.weight: 700; color: "#083963"; horizontalAlignment: "right" }
        Text { x: 304; y: 34; width: 38; height: 28; text: "›"; font.pixelSize: 22; color: "#6C6A63"; horizontalAlignment: "right"; verticalAlignment: "center" }
        Rectangle { x: 4; y: 91; width: 334; height: 1; color: "#E5E0D3" }
      }
    }
    Rectangle { id: libraryCredits; x: 24; y: 664; width: 342; height: 16; color: "#00000000"; clickable: true; cursor: "pointing"
      Text { x: 0; y: 0; width: 342; height: 16; text: "Music: Jamendo · Openverse · CC BY/SA"; font.pixelSize: 9; color: "#8A877F" }
    }

    // Mini player is one large click target; its two controls are targets too.
    Rectangle {
      id: miniPlayer
      x: 24; y: 688; width: 342; height: 56; radius: 8; color: "#083963"; clickable: true; cursor: "pointing"
      Image { id: miniCover; x: 4; y: 6; width: 44; height: 44; }
      Text { id: miniTitle; x: 58; y: 11; width: 180; height: 16; text: "Sodium Lights"; elide: true; font.pixelSize: 13; font.weight: 700; color: "#FFFFFF" }
      Text { id: miniArtist; x: 58; y: 29; width: 180; height: 14; text: "Low Orbit Choir"; elide: true; font.pixelSize: 10; color: "#B8FFFFFF" }
      Rectangle {
        id: miniPlay
        x: 244; y: 10; width: 42; height: 36; color: "#00000000"; clickable: true; cursor: "pointing"
        Text { id: miniPlayIcon; x: 0; y: 0; width: 42; height: 36; text: "Ⅱ"; font.pixelSize: 18; font.weight: 700; color: "#FFFFFF"; horizontalAlignment: "center"; verticalAlignment: "center" }
      }
      Rectangle {
        id: miniNext
        x: 292; y: 10; width: 46; height: 36; color: "#00000000"; clickable: true; cursor: "pointing"
        Text { x: 0; y: 0; width: 46; height: 36; text: ">|"; font.pixelSize: 16; font.weight: 700; color: "#FFFFFF"; horizontalAlignment: "center"; verticalAlignment: "center" }
      }
    }

    // Tab bar: the third row is intentionally clipped behind this surface.
    Rectangle { x: 0; y: 750; width: 390; height: 94; color: "#F7F3E9" }
    Rectangle {
      id: tabHome
      x: 36; y: 760; width: 100; height: 58; color: "#00000000"; clickable: true; cursor: "pointing"
      Text { x: 0; y: 0; width: 100; height: 30; text: "⌂"; font.pixelSize: 24; color: "#6C6A63"; horizontalAlignment: "center"; verticalAlignment: "center" }
      Text { x: 0; y: 34; width: 100; height: 16; text: "Home"; font.pixelSize: 10; color: "#6C6A63"; horizontalAlignment: "center" }
    }
    Rectangle {
      id: tabDiscover
      x: 145; y: 760; width: 100; height: 58; color: "#00000000"; clickable: true; cursor: "pointing"
      Text { x: 0; y: 0; width: 100; height: 30; text: "◔"; font.pixelSize: 24; color: "#6C6A63"; horizontalAlignment: "center"; verticalAlignment: "center" }
      Text { x: 0; y: 34; width: 100; height: 16; text: "Discover"; font.pixelSize: 10; color: "#6C6A63"; horizontalAlignment: "center" }
    }
    Rectangle {
      id: tabLibrary
      x: 254; y: 760; width: 100; height: 58; color: "#00000000"; clickable: true; cursor: "pointing"
      Text { x: 0; y: 0; width: 100; height: 30; text: "|||"; font.pixelSize: 22; font.weight: 700; color: "#083963"; horizontalAlignment: "center"; verticalAlignment: "center" }
      Text { x: 0; y: 34; width: 100; height: 16; text: "Library"; font.pixelSize: 10; font.weight: 700; color: "#083963"; horizontalAlignment: "center" }
    }
    Rectangle { x: 132; y: 832; width: 126; height: 5; radius: 2.5; color: "#11100E" }
  }

  // Expanded-player transition: QML overlay above the library.
  Rectangle {
    id: expandedOverlay
    anchors.fill: parent
    color: "#99042A4E"
    visible: false
    clickable: true
    cursor: "pointing"
    Rectangle {
      x: 0; y: 390; width: 390; height: 454; radius: 30; color: "#083963"
      Image { id: expandedCover; x: 96; y: 54; width: 198; height: 198; }
    }
  }

  // Now Playing.
  Rectangle {
    id: playingScreen
    anchors.fill: parent
    color: "#083963"
    visible: false


    Rectangle {
      id: playingBack
      x: 12; y: 42; width: 52; height: 44; color: "#00000000"; clickable: true; cursor: "pointing"
      Text { x: 0; y: 0; width: 52; height: 44; text: "⌄"; font.pixelSize: 28; color: "#FFFFFF"; horizontalAlignment: "center"; verticalAlignment: "center" }
    }
    Rectangle {
      id: playingSource
      x: 118; y: 48; width: 154; height: 38; color: "#00000000"; clickable: true; cursor: "pointing"
      Text { x: 0; y: 0; width: 154; height: 14; text: "Playing from"; font.pixelSize: 10; color: "#B8FFFFFF"; horizontalAlignment: "center" }
      Text { id: playingSourceText; x: 0; y: 15; width: 154; height: 20; text: "Tidal Almanac"; font.pixelSize: 13; font.weight: 700; color: "#FFFFFF"; horizontalAlignment: "center" }
    }
    // Native video surface target. The Go host positions the Android
    // SurfaceView over this rectangle for video tracks.
    Rectangle { id: videoStage; x: 24; y: 112; width: 342; height: 300; color: "#000000"; visible: false }

    Rectangle { id: playingCoverBox; x: 24; y: 112; width: 342; height: 300; color: "#00000000"; clickable: true; cursor: "pointing"
      Image { id: playingCover; x: 0; y: 0; width: 342; height: 300; }
    }
    Rectangle {
      id: playingTitle
      x: 20; y: 420; width: 290; height: 70; color: "#00000000"; clickable: true; cursor: "pointing"
      Text { id: playingTitleText; x: 4; y: 2; width: 286; height: 38; text: "Sodium Lights"; font.pixelSize: 30; font.weight: 700; color: "#FFFFFF" }
      Text { id: playingArtistText; x: 4; y: 42; width: 286; height: 18; text: "Low Orbit Choir"; font.pixelSize: 12; color: "#B8FFFFFF" }
    }
    Rectangle {
      id: heartPlaying
      x: 310; y: 420; width: 58; height: 52; color: "#00000000"; clickable: true; cursor: "pointing"
      Text { id: heartPlayingIcon; x: 0; y: 0; width: 58; height: 52; text: "♡"; font.pixelSize: 28; color: "#FFFFFF"; horizontalAlignment: "center"; verticalAlignment: "center" }
    }
    Slider {
      id: seekBar
      x: 24; y: 520; width: 342; height: 30
      minimumValue: 0
      maximumValue: 1000
      value: 0
    }
    Text { id: seekCurrent; x: 28; y: 552; width: 100; height: 14; text: "0:00"; font.pixelSize: 10; color: "#B8FFFFFF" }
    Text { id: seekTotal; x: 246; y: 552; width: 116; height: 14; text: "0:00"; font.pixelSize: 10; color: "#B8FFFFFF"; horizontalAlignment: "right" }
    Rectangle {
      id: prevTrack
      x: 54; y: 612; width: 70; height: 96; color: "#00000000"; clickable: true; cursor: "pointing"
      Text { x: 0; y: 0; width: 70; height: 96; text: "|<"; font.pixelSize: 24; color: "#FFFFFF"; horizontalAlignment: "center"; verticalAlignment: "center" }
    }
    Rectangle {
      id: playPause
      x: 145; y: 610; width: 100; height: 100; radius: 50; color: "#FFFFFF"; clickable: true; cursor: "pointing"
      Text { id: playIcon; x: 0; y: 0; width: 100; height: 100; text: "Ⅱ"; font.pixelSize: 28; font.weight: 700; color: "#083963"; horizontalAlignment: "center"; verticalAlignment: "center" }
    }
    Rectangle {
      id: nextTrack
      x: 266; y: 612; width: 70; height: 96; color: "#00000000"; clickable: true; cursor: "pointing"
      Text { x: 0; y: 0; width: 70; height: 96; text: ">|"; font.pixelSize: 24; color: "#FFFFFF"; horizontalAlignment: "center"; verticalAlignment: "center" }
    }
    Rectangle {
      id: upNextPlaying
      x: 258; y: 726; width: 118; height: 56; radius: 28; color: "#145588"; clickable: true; cursor: "pointing"
      Text { x: 0; y: 0; width: 118; height: 56; text: "UP NEXT"; font.pixelSize: 11; font.weight: 700; color: "#FFFFFF"; horizontalAlignment: "center"; verticalAlignment: "center" }
    }
    Rectangle { x: 132; y: 832; width: 126; height: 5; radius: 2.5; color: "#FFFFFF" }
  }

  // Up Next queue.
  Rectangle {
    id: queueScreen
    anchors.fill: parent
    color: "#083963"
    visible: false

    Rectangle {
      id: queueBack
      x: 12; y: 42; width: 52; height: 44; color: "#00000000"; clickable: true; cursor: "pointing"
      Text { x: 0; y: 0; width: 52; height: 44; text: "⌄"; font.pixelSize: 28; color: "#FFFFFF"; horizontalAlignment: "center"; verticalAlignment: "center" }
    }
    Rectangle {
      id: queueSource
      x: 118; y: 48; width: 154; height: 38; color: "#00000000"; clickable: true; cursor: "pointing"
      Text { x: 0; y: 0; width: 154; height: 14; text: "Playing from"; font.pixelSize: 10; color: "#B8FFFFFF"; horizontalAlignment: "center" }
      Text { id: queueSourceText; x: 0; y: 15; width: 154; height: 20; text: "Tidal Almanac"; font.pixelSize: 13; font.weight: 700; color: "#FFFFFF"; horizontalAlignment: "center" }
    }
    Rectangle {
      id: queueCurrent
      x: 24; y: 100; width: 342; height: 72; color: "#00000000"; clickable: true; cursor: "pointing"
      Image { id: queueCurrentCover; x: 0; y: 0; width: 54; height: 54; }
      Text { id: queueTitleText; x: 68; y: 8; width: 240; height: 22; text: "Sodium Lights"; font.pixelSize: 16; font.weight: 700; color: "#FFFFFF" }
      Text { id: queueArtistText; x: 68; y: 28; width: 240; height: 16; text: "Low Orbit Choir"; font.pixelSize: 10; color: "#B8FFFFFF" }
    }
    Rectangle {
      id: heartQueue
      x: 314; y: 105; width: 56; height: 44; color: "#00000000"; clickable: true; cursor: "pointing"
      Text { id: heartQueueIcon; x: 0; y: 0; width: 56; height: 44; text: "♥"; font.pixelSize: 24; color: "#FFFFFF"; horizontalAlignment: "center"; verticalAlignment: "center" }
    }
    Rectangle {
      id: queueHeader
      x: 24; y: 184; width: 260; height: 30; color: "#00000000"; clickable: true; cursor: "pointing"
      Text { x: 0; y: 0; width: 200; height: 30; text: "Up next"; font.pixelSize: 18; font.weight: 700; color: "#FFFFFF" }
      Text { x: 170; y: 6; width: 160; height: 18; text: "Drag to reorder"; font.pixelSize: 10; color: "#B8FFFFFF"; horizontalAlignment: "right" }
    }

    // Up Next is the same delegate shape as the library, with a compact row.
    ListView {
      id: upNextList
      x: 24; y: 222; width: 342; height: 356
      model: __PLAYLIST__
      delegate: Rectangle {
        height: 86
        color: "#00000000"
        Image { x: 4; y: 14; width: 56; height: 56; radius: 4; source: model.cover; fillMode: "cover" }
        Text { x: 72; y: 16; width: 224; height: 20; text: model.title; elide: true; font.pixelSize: 14; font.weight: 700; color: "#FFFFFF" }
        Text { x: 72; y: 37; width: 224; height: 16; text: model.artist; elide: true; font.pixelSize: 10; color: "#B8FFFFFF" }
        Text { x: 72; y: 55; width: 224; height: 14; text: model.meta; elide: true; font.pixelSize: 9; color: "#8FB8D4" }
        Text { x: 300; y: 16; width: 42; height: 14; text: model.badge; font.pixelSize: 8; font.weight: 700; color: "#FFFFFF"; horizontalAlignment: "right" }
        Text { x: 304; y: 40; width: 34; height: 22; text: "≡"; font.pixelSize: 18; color: "#59FFFFFF"; horizontalAlignment: "right" }
        Rectangle { x: 4; y: 85; width: 334; height: 1; color: "#1E5A85" }
      }
    }
    Rectangle { id: queueCredits; x: 24; y: 582; width: 342; height: 16; color: "#00000000"; clickable: true; cursor: "pointing"
      Text { x: 0; y: 0; width: 342; height: 16; text: "Media: Jamendo / Openverse · Wikimedia Commons · CC"; font.pixelSize: 9; color: "#B8FFFFFF" }
    }
    Slider {
      id: queueSeek
      x: 24; y: 596; width: 342; height: 30
      minimumValue: 0
      maximumValue: 1000
      value: 0
    }
    Text { id: queueCurrentTime; x: 28; y: 628; width: 100; height: 14; text: "0:00"; font.pixelSize: 10; color: "#B8FFFFFF" }
    Text { id: queueTotalTime; x: 246; y: 628; width: 116; height: 14; text: "0:00"; font.pixelSize: 10; color: "#B8FFFFFF"; horizontalAlignment: "right" }
    Rectangle { id: queuePrev; x: 54; y: 690; width: 70; height: 96; color: "#00000000"; clickable: true; cursor: "pointing"
      Text { x: 0; y: 0; width: 70; height: 96; text: "|<"; font.pixelSize: 24; color: "#FFFFFF"; horizontalAlignment: "center"; verticalAlignment: "center" }
    }
    Rectangle { id: queuePlay; x: 145; y: 688; width: 100; height: 100; radius: 50; color: "#FFFFFF"; clickable: true; cursor: "pointing"
      Text { id: queuePlayIcon; x: 0; y: 0; width: 100; height: 100; text: "Ⅱ"; font.pixelSize: 28; font.weight: 700; color: "#083963"; horizontalAlignment: "center"; verticalAlignment: "center" }
    }
    Rectangle { id: queueNext; x: 266; y: 690; width: 70; height: 96; color: "#00000000"; clickable: true; cursor: "pointing"
      Text { x: 0; y: 0; width: 70; height: 96; text: ">|"; font.pixelSize: 24; color: "#FFFFFF"; horizontalAlignment: "center"; verticalAlignment: "center" }
    }
    Rectangle { id: upNextQueue; x: 252; y: 774; width: 122; height: 42; radius: 21; color: "#145588"; clickable: true; cursor: "pointing"
      Text { x: 0; y: 0; width: 122; height: 42; text: "UP NEXT"; font.pixelSize: 10; font.weight: 700; color: "#FFFFFF"; horizontalAlignment: "center"; verticalAlignment: "center" }
    }
    Rectangle { x: 132; y: 832; width: 126; height: 5; radius: 2.5; color: "#FFFFFF" }
  }

  // One popup for every control. Any click on the dim overlay dismisses it.
  Rectangle {
    id: popupOverlay
    anchors.fill: parent
    color: "#8C000000"
    visible: false
    clickable: true
    cursor: "pointing"
    Rectangle {
      x: 40; y: 340; width: 310; height: 164; radius: 16; color: "#F7F3E9"
      Text { x: 24; y: 20; text: "Hummock"; font.pixelSize: 11; font.weight: 700; color: "#6C6A63" }
      Text { id: popupMessage; x: 24; y: 54; width: 262; height: 50; text: ""; font.pixelSize: 17; font.weight: 700; color: "#11100E"; wrapMode: "word" }
      Text { x: 24; y: 118; text: "Tap anywhere to close"; font.pixelSize: 10; color: "#6C6A63" }
      Rectangle { id: popupClose; x: 272; y: 14; width: 26; height: 26; radius: 13; color: "#E7E1D4"; clickable: true; cursor: "pointing"
        Text { x: 0; y: 0; width: 26; height: 26; text: "×"; font.pixelSize: 16; color: "#11100E"; horizontalAlignment: "center"; verticalAlignment: "center" }
      }
    }
  }
}
