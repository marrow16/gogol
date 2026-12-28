/*
    populationControl.js
    A shortcut script to display a dialog that enables manipulation of the grid population
    Also shows windows for:
    * Live Statistics (using liveStatistics.js)
    * Live Heat Map (using liveHeatMap.js)
 */
// turn exceptions on...
exceptions = true;

const lsw = require("./liveStatistics.js");
const lhmw = require("./liveHeatMap.js");
const title = "Population Control";
const asWindow = true;
let topMost = false;

// shortcut variable names...
const varPrefix = "pop_";
const varRandomization = varPrefix + "rand",
    varChanges = varPrefix + "changes",
    varAdditions = varPrefix + "additions",
    varCull = varPrefix + "cull",
    varAdjacents = varPrefix + "adjacents";
// control names...
const ctrlCurrent = "current",
    ctrlCurrentProgress = "currentProgress",
    ctrlCurrentPercent = "currentPercent",
    ctrlCurrentChanges = "currentChanges",
    ctrlCurrentChangesLabel = "ctrlCurrentChangesLabel",
    ctrlRandomization = "randomization",
    ctrlChanges = "changes",
    ctrlAdditions = "additions",
    ctrlCull = "cull",
    ctrlAdjacents = "adjacents",
    showPruned = "show-pruned",
    showStepped = "show-stepped";

const size = gridWidth() * gridHeight();

function initial(name, def) {
    let result = parseInt(variable(name), 10);
    if (Number.isNaN(result)) {
        result = def;
    }
    return result;
}
function updateCurrent(dlg) {
    const pop = population();
    const txt = formatNumber(pop) + " / " + formatNumber(size);
    dlg.Set(ctrlCurrent, txt);
    const perc = (pop / size) * 100;
    dlg.Set(ctrlCurrentProgress, perc);
    dlg.Set(ctrlCurrentPercent, perc.toFixed(2) + "%");
}
function formatNumber(n) {
    return Math.round(n).toString().replace(/\B(?=(\d{3})+(?!\d))/g, ",");
}

const dialog = [
    {
        type: "init",
        hide: ["ok", "cancel"],
        func: (res, dlg) => {
            updateCurrent(dlg);
        },
        onChange: function (res, dlg) {
            // update shortcut variables with changed values...
            switch (res["name"]) {
                case ctrlRandomization:
                    variable(varRandomization, res["value"]);
                    break;
                case ctrlChanges:
                    variable(varChanges, res["value"]);
                    break;
                case ctrlAdditions:
                    variable(varAdditions, res["value"]);
                    break;
                case ctrlCull:
                    variable(varCull, res["value"]);
                    break;
                case ctrlAdjacents:
                    variable(varAdjacents, res["value"]);
                    break;
            }
            dlg.Set(showPruned, false);
        }
    },
    {
        type: "group",
        horizontal: true,
        gap: 4,
        when: (res, dlg) => {
            return asWindow;
        },
        items: [
            {
                type: "iconButton",
                image: "close",
                onClick: (res, dlg) => {
                    dlg.Close();
                }
            },
            {
                type: "label",
                label: title,
                when: (res, dlg) => {
                    return !dlg.WindowFocused();
                }
            },
            {
                type: "label",
                label: title,
                bold: true,
                when: (res, dlg) => {
                    return dlg.WindowFocused();
                }
            },
            {
                type: "iconButton",
                image: "pin",
                when: (res, dlg) => {
                    return !topMost;
                },
                onClick: (res, dlg) => {
                    topMost = true;
                    dlg.Top();
                }
            }
        ]
    },
    {
        type: "group",
        horizontal: true,
        label: "Current:",
        items: [
            {
                name: ctrlCurrent,
                type: "label",
            }
        ]
    },
    {
        type: "group",
        label: " ",
        horizontal: true,
        items: [
            {
                type: "progress",
                name: ctrlCurrentProgress,
                lineHeight: 1.0,
                width: 12,
                radius: 0,
                color: cellDeadColor(),
                progressColor: cellAliveColor(),
                when: (res, dlg) => {
                    // not really checking when to show - just using refresh to update
                    if (running()) {
                        updateCurrent(dlg);
                    }
                    return true;
                }
            },
            {
                type: "label",
                name: ctrlCurrentPercent,
                label: "??.??%"
            }
        ]
    },
    {
        type: "group",
        label: "Changes:",
        horizontal: true,
        when: (res, dlg) => {
            if (running() || res[showStepped]) {
                const chgs = changes();
                if (chgs === 0 && !res[showStepped]) {
                    return false;
                }
                const perc = (chgs / size) * 100;
                dlg.Set(ctrlCurrentChanges, perc);
                dlg.Set(ctrlCurrentChangesLabel, perc.toFixed(4) + "%");
                return true;
            }
            return false;
        },
        items: [
            {
                type: "progress",
                name: ctrlCurrentChanges,
                lineHeight: 1.0,
                width: 12,
                radius: 0,
                color: cellDeadColor(),
                progressColor: cellAliveColor()
            },
            {
                type: "label",
                name: ctrlCurrentChangesLabel,
                label: "??.??%",
            }
        ]
    },
    {
        type: "group",
        label: " ",
        horizontal: true,
        gap: 4,
        items: [
            {
                // the population may have changed outside the dialog - this button enables seeing that...
                type: "iconButton",
                image: "refresh",
                focusable: true,
                border: true,
                borderColor: "#000000",
                borderThickness: 1,
                padding: 2,
                width: 24,
                height: 24,
                onClick: function (res, dlg) {
                    dlg.Set(showPruned, false);
                    updateCurrent(dlg);
                }
            },
            {
                type: "iconButton",
                image: "pause",
                focusable: true,
                width: 24,
                height: 24,
                when: (res, dlg) => {
                    return running();
                },
                onClick: (res, dlg) => {
                    stop();
                    dlg.Set(showPruned, false);
                    updateCurrent(dlg);
                }
            },
            {
                type: "iconButton",
                image: "play",
                focusable: true,
                width: 24,
                height: 24,
                when: (res, dlg) => {
                    return !running();
                },
                onClick: (res, dlg) => {
                    updateCurrent(dlg);
                    dlg.Set(showPruned, false);
                    dlg.Set(showStepped, false);
                    run();
                }
            },
            {
                type: "iconButton",
                image: "step",
                name: "step",
                focusable: true,
                width: 24,
                height: 24,
                when: (res, dlg) => {
                    return !running();
                },
                onClick: (res, dlg) => {
                    dlg.SetFocused("step");
                    step();
                    dlg.Set(showStepped, true);
                    dlg.Set(showPruned, false);
                    updateCurrent(dlg);
                }
            }
        ]
    },
    {
        type: "group",
        horizontal: true,
        label: " ",
        items: [
            {
                type: "button",
                label: "Live Statistics",
                onClick: (res, dlg) => {
                    lsw.ShowWindow();
                }
            },
            {
                type: "button",
                label: "Live Heat Map",
                onClick: (res, dlg) => {
                    lhmw.ShowWindow();
                }
            }
        ]
    },
    {
        type: "separator",
        width: 25
    },
    {
        type: "group",
        horizontal: true,
        label: "Randomize %:",
        items: [
            {
                type: "int",
                name: ctrlRandomization,
                min: 0,
                max: 100,
                maxLen: 3,
                spinner: true,
                initial: initial(varRandomization, randomization())
            },
            {
                type: "button",
                label: "Overall",
                onClick: function (res, dlg) {
                    dlg.Set(showPruned, false);
                    randomize(res[ctrlRandomization]);
                    dlg.Set(showStepped, false);
                    updateCurrent(dlg);
                }
            },
            {
                type: "button",
                label: "Population",
                onClick: function (res, dlg) {
                    dlg.Set(showPruned, false);
                    randomizePopulation(res[ctrlRandomization]);
                    dlg.Set(showStepped, false);
                    updateCurrent(dlg);
                }
            },
            {
                type: "button",
                label: "Clear",
                onClick: function (res, dlg) {
                    dlg.Set(showPruned, false);
                    clear();
                    dlg.Set(showStepped, false);
                    updateCurrent(dlg);
                }
            }
        ]
    },
    {
        type: "group",
        horizontal: true,
        label: "Changes %:",
        items: [
            {
                type: "int",
                name: ctrlChanges,
                min: 0,
                max: 100,
                maxLen: 3,
                spinner: true,
                initial: initial(varChanges, randomization())
            },
            {
                type: "button",
                label: "Change",
                onClick: function (res, dlg) {
                    dlg.Set(showPruned, false);
                    randomChanges(res[ctrlChanges]);
                    dlg.Set(showStepped, false);
                    updateCurrent(dlg);
                }
            }
        ]
    },
    {
        type: "group",
        horizontal: true,
        label: "Additions %:",
        items: [
            {
                type: "int",
                name: ctrlAdditions,
                min: 0,
                max: 100,
                maxLen: 3,
                spinner: true,
                initial: initial(varAdditions, randomization())
            },
            {
                type: "button",
                label: "Add",
                onClick: function (res, dlg) {
                    dlg.Set(showPruned, false);
                    randomAdditions(res[ctrlAdditions]);
                    dlg.Set(showStepped, false);
                    updateCurrent(dlg);
                }
            }
        ]
    },
    {
        type: "group",
        horizontal: true,
        label: "Cull %:",
        items: [
            {
                type: "int",
                name: ctrlCull,
                min: 0,
                max: 100,
                maxLen: 3,
                spinner: true,
                initial: initial(varCull, randomization())
            },
            {
                type: "button",
                label: "Cull",
                onClick: function (res, dlg) {
                    dlg.Set(showPruned, false);
                    randomCull(res[ctrlCull]);
                    dlg.Set(showStepped, false);
                    updateCurrent(dlg);
                }
            }
        ]
    },
    {
        type: "group",
        horizontal: true,
        label: "Max Adjacents:",
        items: [
            {
                type: "int",
                name: ctrlAdjacents,
                min: 0,
                max: 8,
                initial: initial(varAdjacents, 4),
                maxLen: 1,
                spinner: true
            },
            {
                type: "label",
                label: "  " // align-ish button with % buttons
            },
            {
                type: "button",
                label: "Limit",
                onClick: function (res, dlg) {
                    const wasPop = population();
                    maxAdjacents(res[ctrlAdjacents]);
                    updateCurrent(dlg);
                    dlg.Set("pruned", "(Pruned "+formatNumber(wasPop - population())+")");
                    dlg.Set(showPruned, true);
                    dlg.Set(showStepped, false);
                }
            },
            {
                type: "label",
                label: "(Pruned ?)",
                name: "pruned",
                when: function (res, dlg) {
                    return dlg.Get(showPruned);
                }
            }
        ]
    }
];
if (asWindow) {
    const dlg = new Dialog(title, dialog);
    dlg.ShowWindow({padding: 4, top: topMost, autoSize: true, titleBar: false});
} else {
    promptDialog(title, dialog);
}
