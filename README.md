# GoGoL

**An interactive environment for exploring and experimenting with Life-like cellular automata.**

_Written in Go, with an extensible JavaScript API._

## Features

* **Life-like cellular automata**
  * Explore standard and custom B/S rules.
  * Configurable grid boundaries and wrapping modes.
  * Fast simulation and rendering.

* **Pattern exploration**
  * Load individual RLE patterns and entire pattern libraries.
  * Pattern preview and metadata inspection.
  * Interactive pattern capture and metadata editing.
  * Pattern placement, rotation and positioning.
  * Pattern identification, including phase matching.
  * Built-in patterns library (over 4600 curated patterns).

* **Grid construction and experimentation**
  * Grid Recipes (JSON descriptions of initial grid configurations).
  * Meta Rules for combining and exploring cellular automata rules.
  * Population manipulation, randomization and controlled grid changes.
  * Grid editing mode.
  * Snapshot and restore grid states.

* **Visualisation and instrumentation**
  * Heat maps for activity, age, births, freshness, longevity, occupancy and phase parity.
    * Configurable heat-map color gradients and decay.
  * Simulation statistics, including population, births, deaths and changes.
  * Repeat detect instrument.
  * Record instrument.
    * Allows back stepping and skipping.
    * Save animations.

* **Extensibility**
  * Simple shortcut action scripts.
  * JavaScript API for custom actions, dialogs, windows, menus & prompts.
  * Scripts can interact with the simulation, create visualizations and extend the GUI.
  * Example scripts provided as a starting point for custom extensions (see [examples](https://github.com/marrow16/gogol/tree/main/_scripts/javascript)).
  * Comprehensive documentation (see in-app help or [online docs](https://marrow16.github.io/gogol/Shortcuts%20Javascript%20Reference.html)).
  * Assign shortcut actions to keys and/or custom buttons.

* **Documentation**
  * Full in-app help system and reference.
  * Published docs at: [docs](https://marrow16.github.io/gogol/index.html)

## Builds

* [Download GoGoL for macOS (Intel)](https://github.com/marrow16/gogol/raw/refs/heads/main/_builds/gui/mac/amd64/GoGoL-amd64.dmg)
* [Download GoGoL for macOS (Apple Silicon)](https://github.com/marrow16/gogol/raw/refs/heads/main/_builds/gui/mac/arm64/GoGoL-arm64.dmg)
* [Download GoGoL for Windows (x64)](https://github.com/marrow16/gogol/raw/refs/heads/main/_builds/gui/windows/amd64/GoGoL.exe)
* [Download GoGoL for Windows (ARM64)](https://github.com/marrow16/gogol/raw/refs/heads/main/_builds/gui/windows/arm64/GoGoL.exe)

See also [all builds](https://github.com/marrow16/gogol/tree/main/_builds/gui)

## Screenshots

![screenshot](./_screenshots/screenshot_01.png)

![screenshot](./_screenshots/screenshot_02.png)

![screenshot](./_screenshots/screenshot_03.png)

![screenshot](./_screenshots/screenshot_04.png)

![screenshot](./_screenshots/screenshot_05.png)

![screenshot](./_screenshots/screenshot_06.png)

![screenshot](./_screenshots/screenshot_07.png)

![screenshot](./_screenshots/screenshot_08.png)

![screenshot](./_screenshots/screenshot_09.png)

![screenshot](./_screenshots/screenshot_10.png)

![screenshot](./_screenshots/screenshot_11.png)

![screenshot](./_screenshots/screenshot_12.png)

![screenshot](./_screenshots/screenshot_13.png)

Using JavaScript extension [animationSave.js](https://github.com/marrow16/gogol/tree/main/_scripts/javascript/animationSave.js)...<br>![screenshot](./_screenshots/screenshot_14.png)

Using JavaScript extensions [populationControl2.js](https://github.com/marrow16/gogol/tree/main/_scripts/javascript/populationControl2.js), [liveStatistics.js](https://github.com/marrow16/gogol/tree/main/_scripts/javascript/liveStatistics.js) & [liveHeatMap.js](https://github.com/marrow16/gogol/tree/main/_scripts/javascript/liveHeatMap.js)...<br>![screenshot](./_screenshots/screenshot_15.png)

![screenshot](./_screenshots/screenshot_16.png)

![screenshot](./_screenshots/screenshot_help.png)
