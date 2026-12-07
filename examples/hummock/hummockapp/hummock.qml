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

    // Simulated status bar. This is part of the custom artwork, not system chrome.
    Text { x: 32; y: 16; text: "10:08"; font.pixelSize: 15; font.weight: 700; color: "#11100E" }
    Rectangle { x: 132; y: 10; width: 126; height: 34; radius: 17; color: "#080809" }
    Rectangle { x: 242; y: 22; width: 8; height: 8; radius: 4; color: "#1C2636" }
    Rectangle { x: 292; y: 28; width: 3; height: 4; color: "#11100E" }
    Rectangle { x: 297; y: 25; width: 3; height: 7; color: "#11100E" }
    Rectangle { x: 302; y: 22; width: 3; height: 10; color: "#11100E" }
    Rectangle { x: 307; y: 19; width: 3; height: 13; color: "#11100E" }
    Text { x: 314; y: 15; text: "◔"; font.pixelSize: 16; color: "#11100E" }
    Rectangle { x: 338; y: 20; width: 24; height: 12; radius: 3; color: "#00000000"; border.width: 1.5; border.color: "#11100E" }
    Rectangle { x: 341; y: 23; width: 16; height: 6; radius: 1; color: "#11100E" }
    Rectangle { x: 363; y: 24; width: 2; height: 4; color: "#11100E" }

    Text { id: libraryTitle; x: 24; y: 70; width: 340; height: 48; text: "Library"; font.pixelSize: 38; font.weight: 700; color: "#11100E" }
    Text { x: 24; y: 132; text: "Recently played"; font.pixelSize: 17; font.weight: 700; color: "#11100E" }

    // Six album cards. The whole card is the click target.
    Rectangle {
      id: cardTidal
      x: 24; y: 190; width: 163; height: 208; color: "#00000000"; clickable: true; cursor: "pointing"
      Image { id: coverTidal; x: 0; y: 0; width: 163; height: 163 }
      Text { x: 0; y: 170; width: 163; height: 16; text: "Tidal Almanac"; elide: true; font.pixelSize: 12; font.weight: 700; color: "#11100E" }
      Text { x: 0; y: 189; width: 163; height: 14; text: "Low Orbit Choir"; elide: true; font.pixelSize: 10; color: "#6C6A63" }
    }
    Rectangle {
      id: cardArches
      x: 203; y: 190; width: 163; height: 208; color: "#00000000"; clickable: true; cursor: "pointing"
      Image { id: coverArches; x: 0; y: 0; width: 163; height: 163 }
      Text { x: 0; y: 170; width: 163; height: 16; text: "Weathervane Mornings"; elide: true; font.pixelSize: 12; font.weight: 700; color: "#11100E" }
      Text { x: 0; y: 189; width: 163; height: 14; text: "The Copper Kettle Society"; elide: true; font.pixelSize: 10; color: "#6C6A63" }
    }
    Rectangle {
      id: cardGears
      x: 24; y: 406; width: 163; height: 208; color: "#00000000"; clickable: true; cursor: "pointing"
      Image { id: coverGears; x: 0; y: 0; width: 163; height: 163 }
      Text { x: 0; y: 170; width: 163; height: 16; text: "Engine Room Hymns"; elide: true; font.pixelSize: 12; font.weight: 700; color: "#11100E" }
      Text { x: 0; y: 189; width: 163; height: 14; text: "Juniper & the Night Shift"; elide: true; font.pixelSize: 10; color: "#6C6A63" }
    }
    Rectangle {
      id: cardStripes
      x: 203; y: 406; width: 163; height: 208; color: "#00000000"; clickable: true; cursor: "pointing"
      Image { id: coverStripes; x: 0; y: 0; width: 163; height: 163 }
      Text { x: 0; y: 170; width: 163; height: 16; text: "Condensation"; elide: true; font.pixelSize: 12; font.weight: 700; color: "#11100E" }
      Text { x: 0; y: 189; width: 163; height: 14; text: "Aunt Fern's Radio"; elide: true; font.pixelSize: 10; color: "#6C6A63" }
    }
    Rectangle {
      id: cardLanterns
      x: 24; y: 622; width: 163; height: 208; color: "#00000000"; clickable: true; cursor: "pointing"
      Image { id: coverLanterns; x: 0; y: 0; width: 163; height: 163 }
      Text { x: 0; y: 170; width: 163; height: 16; text: "Lanterns on the Canal"; elide: true; font.pixelSize: 12; font.weight: 700; color: "#11100E" }
      Text { x: 0; y: 189; width: 163; height: 14; text: "Velvet Ferry Company"; elide: true; font.pixelSize: 10; color: "#6C6A63" }
    }
    Rectangle {
      id: cardMagnetic
      x: 203; y: 622; width: 163; height: 208; color: "#00000000"; clickable: true; cursor: "pointing"
      Image { id: coverMagnetic; x: 0; y: 0; width: 163; height: 163 }
      Text { x: 0; y: 170; width: 163; height: 16; text: "Magnetic North"; elide: true; font.pixelSize: 12; font.weight: 700; color: "#11100E" }
      Text { x: 0; y: 189; width: 163; height: 14; text: "Heron Cassette Club"; elide: true; font.pixelSize: 10; color: "#6C6A63" }
    }

    // Mini player is one large click target; its two controls are targets too.
    Rectangle {
      id: miniPlayer
      x: 24; y: 688; width: 342; height: 56; radius: 8; color: "#083963"; clickable: true; cursor: "pointing"
      Image { id: miniCover; x: 4; y: 6; width: 44; height: 44; }
      Text { x: 58; y: 11; width: 180; height: 16; text: "Sodium Lights"; elide: true; font.pixelSize: 13; font.weight: 700; color: "#FFFFFF" }
      Text { x: 58; y: 29; width: 180; height: 14; text: "Low Orbit Choir"; elide: true; font.pixelSize: 10; color: "#B8FFFFFF" }
      Rectangle {
        id: miniPlay
        x: 244; y: 10; width: 42; height: 36; color: "#00000000"; clickable: true; cursor: "pointing"
        Text { id: miniPlayIcon; x: 0; y: 0; width: 42; height: 36; text: "Ⅱ"; font.pixelSize: 18; font.weight: 700; color: "#FFFFFF"; horizontalAlignment: "center"; verticalAlignment: "center" }
      }
      Rectangle {
        id: miniNext
        x: 292; y: 10; width: 46; height: 36; color: "#00000000"; clickable: true; cursor: "pointing"
        Text { x: 0; y: 0; width: 46; height: 36; text: "▶|"; font.pixelSize: 16; font.weight: 700; color: "#FFFFFF"; horizontalAlignment: "center"; verticalAlignment: "center" }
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

    Text { x: 32; y: 16; text: "10:08"; font.pixelSize: 15; font.weight: 700; color: "#FFFFFF" }
    Rectangle { x: 132; y: 10; width: 126; height: 34; radius: 17; color: "#080809" }
    Rectangle { x: 292; y: 28; width: 3; height: 4; color: "#FFFFFF" }
    Rectangle { x: 297; y: 25; width: 3; height: 7; color: "#FFFFFF" }
    Rectangle { x: 302; y: 22; width: 3; height: 10; color: "#FFFFFF" }
    Rectangle { x: 307; y: 19; width: 3; height: 13; color: "#FFFFFF" }
    Text { x: 314; y: 15; text: "◔"; font.pixelSize: 16; color: "#FFFFFF" }
    Rectangle { x: 338; y: 20; width: 24; height: 12; radius: 3; color: "#00000000"; border.width: 1.5; border.color: "#FFFFFF" }
    Rectangle { x: 341; y: 23; width: 16; height: 6; radius: 1; color: "#FFFFFF" }
    Rectangle { x: 363; y: 24; width: 2; height: 4; color: "#FFFFFF" }

    Rectangle {
      id: playingBack
      x: 12; y: 42; width: 52; height: 44; color: "#00000000"; clickable: true; cursor: "pointing"
      Text { x: 0; y: 0; width: 52; height: 44; text: "⌄"; font.pixelSize: 28; color: "#FFFFFF"; horizontalAlignment: "center"; verticalAlignment: "center" }
    }
    Rectangle {
      id: playingSource
      x: 118; y: 48; width: 154; height: 38; color: "#00000000"; clickable: true; cursor: "pointing"
      Text { x: 0; y: 0; width: 154; height: 14; text: "Playing from"; font.pixelSize: 10; color: "#B8FFFFFF"; horizontalAlignment: "center" }
      Text { x: 0; y: 15; width: 154; height: 20; text: "Tidal Almanac"; font.pixelSize: 13; font.weight: 700; color: "#FFFFFF"; horizontalAlignment: "center" }
    }
    Rectangle { id: playingCoverBox; x: 24; y: 112; width: 342; height: 300; color: "#00000000"; clickable: true; cursor: "pointing"
      Image { id: playingCover; x: 0; y: 0; width: 342; height: 300; }
    }
    Rectangle {
      id: playingTitle
      x: 20; y: 420; width: 290; height: 70; color: "#00000000"; clickable: true; cursor: "pointing"
      Text { x: 4; y: 2; width: 286; height: 38; text: "Sodium Lights"; font.pixelSize: 30; font.weight: 700; color: "#FFFFFF" }
      Text { x: 4; y: 42; width: 286; height: 18; text: "Low Orbit Choir"; font.pixelSize: 12; color: "#B8FFFFFF" }
    }
    Rectangle {
      id: heartPlaying
      x: 310; y: 420; width: 58; height: 52; color: "#00000000"; clickable: true; cursor: "pointing"
      Text { id: heartPlayingIcon; x: 0; y: 0; width: 58; height: 52; text: "♡"; font.pixelSize: 28; color: "#FFFFFF"; horizontalAlignment: "center"; verticalAlignment: "center" }
    }
    Rectangle {
      id: seekBar
      x: 20; y: 522; width: 350; height: 62; color: "#00000000"; clickable: true; cursor: "pointing"
      Rectangle { x: 4; y: 22; width: 342; height: 4; radius: 2; color: "#59FFFFFF" }
      Rectangle { x: 4; y: 22; width: 140; height: 4; radius: 2; color: "#A9CFE8" }
      Text { x: 4; y: 44; width: 100; height: 14; text: "1:18"; font.pixelSize: 10; color: "#B8FFFFFF" }
      Text { x: 246; y: 44; width: 100; height: 14; text: "-2:25"; font.pixelSize: 10; color: "#B8FFFFFF"; horizontalAlignment: "right" }
    }
    Rectangle {
      id: prevTrack
      x: 54; y: 612; width: 70; height: 96; color: "#00000000"; clickable: true; cursor: "pointing"
      Text { x: 0; y: 0; width: 70; height: 96; text: "◀◀"; font.pixelSize: 24; color: "#FFFFFF"; horizontalAlignment: "center"; verticalAlignment: "center" }
    }
    Rectangle {
      id: playPause
      x: 145; y: 610; width: 100; height: 100; radius: 50; color: "#FFFFFF"; clickable: true; cursor: "pointing"
      Text { id: playIcon; x: 0; y: 0; width: 100; height: 100; text: "Ⅱ"; font.pixelSize: 28; font.weight: 700; color: "#083963"; horizontalAlignment: "center"; verticalAlignment: "center" }
    }
    Rectangle {
      id: nextTrack
      x: 266; y: 612; width: 70; height: 96; color: "#00000000"; clickable: true; cursor: "pointing"
      Text { x: 0; y: 0; width: 70; height: 96; text: "▶▶"; font.pixelSize: 24; color: "#FFFFFF"; horizontalAlignment: "center"; verticalAlignment: "center" }
    }
    Rectangle {
      id: upNextPlaying
      x: 258; y: 726; width: 118; height: 56; radius: 28; color: "#145588"; clickable: true; cursor: "pointing"
      Text { x: 0; y: 0; width: 118; height: 56; text: "☰  Up next"; font.pixelSize: 11; font.weight: 700; color: "#FFFFFF"; horizontalAlignment: "center"; verticalAlignment: "center" }
    }
    Rectangle { x: 132; y: 832; width: 126; height: 5; radius: 2.5; color: "#FFFFFF" }
  }

  // Up Next queue.
  Rectangle {
    id: queueScreen
    anchors.fill: parent
    color: "#083963"
    visible: false

    Text { x: 32; y: 16; text: "10:08"; font.pixelSize: 15; font.weight: 700; color: "#FFFFFF" }
    Rectangle { x: 132; y: 10; width: 126; height: 34; radius: 17; color: "#080809" }
    Rectangle {
      id: queueBack
      x: 12; y: 42; width: 52; height: 44; color: "#00000000"; clickable: true; cursor: "pointing"
      Text { x: 0; y: 0; width: 52; height: 44; text: "⌄"; font.pixelSize: 28; color: "#FFFFFF"; horizontalAlignment: "center"; verticalAlignment: "center" }
    }
    Rectangle {
      id: queueSource
      x: 118; y: 48; width: 154; height: 38; color: "#00000000"; clickable: true; cursor: "pointing"
      Text { x: 0; y: 0; width: 154; height: 14; text: "Playing from"; font.pixelSize: 10; color: "#B8FFFFFF"; horizontalAlignment: "center" }
      Text { x: 0; y: 15; width: 154; height: 20; text: "Tidal Almanac"; font.pixelSize: 13; font.weight: 700; color: "#FFFFFF"; horizontalAlignment: "center" }
    }
    Rectangle {
      id: queueCurrent
      x: 24; y: 100; width: 342; height: 72; color: "#00000000"; clickable: true; cursor: "pointing"
      Image { id: queueCurrentCover; x: 0; y: 0; width: 54; height: 54; }
      Text { x: 68; y: 8; width: 240; height: 22; text: "Sodium Lights"; font.pixelSize: 16; font.weight: 700; color: "#FFFFFF" }
      Text { x: 68; y: 28; width: 240; height: 16; text: "Low Orbit Choir"; font.pixelSize: 10; color: "#B8FFFFFF" }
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

    Rectangle { id: queueRow1; x: 24; y: 228; width: 342; height: 60; color: "#00000000"; clickable: true; cursor: "pointing"
      Image { id: queueCover1; x: 0; y: 0; width: 48; height: 48; }
      Text { x: 62; y: 6; width: 250; height: 20; text: "Paper Harbour"; font.pixelSize: 14; font.weight: 700; color: "#FFFFFF" }
      Text { x: 62; y: 25; width: 250; height: 14; text: "The Copper Kettle Society"; elide: true; font.pixelSize: 10; color: "#B8FFFFFF" }
      Text { x: 318; y: 16; width: 24; height: 18; text: "≡"; font.pixelSize: 18; color: "#59FFFFFF" }
    }
    Rectangle { id: queueRow2; x: 24; y: 302; width: 342; height: 60; color: "#00000000"; clickable: true; cursor: "pointing"
      Image { id: queueCover2; x: 0; y: 0; width: 48; height: 48; }
      Text { x: 62; y: 6; width: 250; height: 20; text: "Slow Engine"; font.pixelSize: 14; font.weight: 700; color: "#FFFFFF" }
      Text { x: 62; y: 25; width: 250; height: 14; text: "Juniper & the Night Shift"; elide: true; font.pixelSize: 10; color: "#B8FFFFFF" }
      Text { x: 318; y: 16; width: 24; height: 18; text: "≡"; font.pixelSize: 18; color: "#59FFFFFF" }
    }
    Rectangle { id: queueRow3; x: 24; y: 376; width: 342; height: 60; color: "#00000000"; clickable: true; cursor: "pointing"
      Image { id: queueCover3; x: 0; y: 0; width: 48; height: 48; }
      Text { x: 62; y: 6; width: 250; height: 20; text: "Glasshouse Weather"; font.pixelSize: 14; font.weight: 700; color: "#FFFFFF" }
      Text { x: 62; y: 25; width: 250; height: 14; text: "Aunt Fern's Radio"; elide: true; font.pixelSize: 10; color: "#B8FFFFFF" }
      Text { x: 318; y: 16; width: 24; height: 18; text: "≡"; font.pixelSize: 18; color: "#59FFFFFF" }
    }
    Rectangle { id: queueRow4; x: 24; y: 450; width: 342; height: 60; color: "#00000000"; clickable: true; cursor: "pointing"
      Image { id: queueCover4; x: 0; y: 0; width: 48; height: 48; }
      Text { x: 62; y: 6; width: 250; height: 20; text: "Lanterns on the Canal"; font.pixelSize: 14; font.weight: 700; color: "#FFFFFF" }
      Text { x: 62; y: 25; width: 250; height: 14; text: "Velvet Ferry Company"; elide: true; font.pixelSize: 10; color: "#B8FFFFFF" }
      Text { x: 318; y: 16; width: 24; height: 18; text: "≡"; font.pixelSize: 18; color: "#59FFFFFF" }
    }
    Rectangle { id: queueRow5; x: 24; y: 524; width: 342; height: 60; color: "#00000000"; clickable: true; cursor: "pointing"
      Image { id: queueCover5; x: 0; y: 0; width: 48; height: 48; }
      Text { x: 62; y: 6; width: 250; height: 20; text: "Magnetic North"; font.pixelSize: 14; font.weight: 700; color: "#FFFFFF" }
      Text { x: 62; y: 25; width: 250; height: 14; text: "Heron Cassette Club"; elide: true; font.pixelSize: 10; color: "#B8FFFFFF" }
      Text { x: 318; y: 16; width: 24; height: 18; text: "≡"; font.pixelSize: 18; color: "#59FFFFFF" }
    }

    Rectangle { id: queueSeek; x: 20; y: 604; width: 350; height: 62; color: "#00000000"; clickable: true; cursor: "pointing"
      Rectangle { x: 4; y: 22; width: 342; height: 4; radius: 2; color: "#59FFFFFF" }
      Rectangle { x: 4; y: 22; width: 150; height: 4; radius: 2; color: "#A9CFE8" }
      Text { x: 4; y: 44; text: "1:20"; font.pixelSize: 10; color: "#B8FFFFFF" }
      Text { x: 246; y: 44; width: 100; height: 14; text: "-2:23"; font.pixelSize: 10; color: "#B8FFFFFF"; horizontalAlignment: "right" }
    }
    Rectangle { id: queuePrev; x: 54; y: 690; width: 70; height: 96; color: "#00000000"; clickable: true; cursor: "pointing"
      Text { x: 0; y: 0; width: 70; height: 96; text: "◀◀"; font.pixelSize: 24; color: "#FFFFFF"; horizontalAlignment: "center"; verticalAlignment: "center" }
    }
    Rectangle { id: queuePlay; x: 145; y: 688; width: 100; height: 100; radius: 50; color: "#FFFFFF"; clickable: true; cursor: "pointing"
      Text { id: queuePlayIcon; x: 0; y: 0; width: 100; height: 100; text: "Ⅱ"; font.pixelSize: 28; font.weight: 700; color: "#083963"; horizontalAlignment: "center"; verticalAlignment: "center" }
    }
    Rectangle { id: queueNext; x: 266; y: 690; width: 70; height: 96; color: "#00000000"; clickable: true; cursor: "pointing"
      Text { x: 0; y: 0; width: 70; height: 96; text: "▶▶"; font.pixelSize: 24; color: "#FFFFFF"; horizontalAlignment: "center"; verticalAlignment: "center" }
    }
    Rectangle { id: upNextQueue; x: 252; y: 774; width: 122; height: 42; radius: 21; color: "#145588"; clickable: true; cursor: "pointing"
      Text { x: 0; y: 0; width: 122; height: 42; text: "☰  Up next"; font.pixelSize: 10; font.weight: 700; color: "#FFFFFF"; horizontalAlignment: "center"; verticalAlignment: "center" }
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
