/*
    populationControl2.js
    A shortcut script to display a dialog that enables manipulation of the grid population
    Also shows a plot of statistics
 */
// turn exceptions on...
exceptions = true;

const ps = require('./plotStatistics.js');
// restore show plot settings...
ps.plotPopulation(parseBool(variable("plotPopulation")));
ps.plotChanges(parseBool(variable("plotChanges")));
ps.plotBirths(parseBool(variable("plotBirths")));
ps.plotDeaths(parseBool(variable("plotDeaths")));
function parseBool(value) {
    return ["true", "1", "yes", "on"].includes(
        String(value).toLowerCase()
    );
}

let imageLiveHeatMap = null;
let heatmapAvailable = false;
let showHeatMapType = heatMap();
let hmtLabel = "";
if (showHeatMapType) {
    heatmapAvailable = true;
    imageLiveHeatMap = new Image(gridWidth(), gridHeight());
    imageLiveHeatMap.FillRect(0, 0, gridWidth(), gridHeight(), "#ffffff");
    if (showHeatMapType === "All") {
        showHeatMapType = "Activity"
    } else {
        hmtLabel = " (" + showHeatMapType + ")";
    }
}
function updateHeatMap() {
    if (heatmapAvailable) {
        imageLiveHeatMap.DrawImage(0, 0, heatMapImage({cellSize: 1}, showHeatMapType));
    }
}
updateHeatMap();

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
    ctrlPlot= "plot",
    ctrlPlotPopulation = "plotPopulation",
    ctrlPlotChanges = "plotChanges",
    ctrlPlotBirths = "plotBirths",
    ctrlPlotDeaths = "plotDeaths",
    ctrlLiveHeatmap = "liveHeatmap",
    ctrlHeatmapType = "heatMapType",
    ctrlHeatmapDecay = "heatMapDecay",
    showPruned = "show-pruned",
    showStepped = "show-stepped";
// restore show plot settings...
ps.plotPopulation(parseBool(variable(ctrlPlotPopulation)));
ps.plotChanges(parseBool(variable(ctrlPlotChanges)));
ps.plotBirths(parseBool(variable(ctrlPlotBirths)));
ps.plotDeaths(parseBool(variable(ctrlPlotDeaths)));
function parseBool(value) {
    return ["true", "1", "yes", "on"].includes(
        String(value).toLowerCase()
    );
}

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

const heatMapTypes = [
    "Activity",
    "Age",
    "Longevity",
    "Occupancy",
    "Births",
    "Freshness",
    "Phase Parity"
];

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
                case ctrlPlot:
                    const wasRunning = running();
                    const stats = statistics(res["value"]);
                    if (stats) {
                        ps.refresh();
                    }
                    if (wasRunning) {
                        run();
                    }
                    break;
                case ctrlPlotPopulation:
                    ps.plotPopulation(res["value"]);
                    variable(ctrlPlotPopulation, res["value"]);
                    ps.refresh();
                    break;
                case ctrlPlotChanges:
                    ps.plotChanges(res["value"]);
                    variable(ctrlPlotChanges, res["value"]);
                    ps.refresh();
                    break;
                case ctrlPlotBirths:
                    ps.plotBirths(res["value"]);
                    variable(ctrlPlotBirths, res["value"]);
                    ps.refresh();
                    break;
                case ctrlPlotDeaths:
                    ps.plotDeaths(res["value"]);
                    variable(ctrlPlotDeaths, res["value"]);
                    ps.refresh();
                    break;
                case ctrlLiveHeatmap:
                    variable("popLiveHeatMap", res["value"]);
                    break;
                case ctrlHeatmapType:
                    showHeatMapType = heatMapTypes[res["value"]];
                    updateHeatMap();
                    break;
                case ctrlHeatmapDecay:
                    const v = heatMapDecay(res["value"]);
                    dlg.Set(ctrlHeatmapDecay, v);
                    const wasRunning2 = running();
                    heatMap(heatMap());
                    updateHeatMap();
                    if (wasRunning2) {
                        run();
                    }
                    break;
            }
            dlg.Set(showPruned, false);
        }
    },
    {
        type: "ok",
        label: "Done"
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
                    ps.refresh();
                    updateHeatMap();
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
                    updateHeatMap();
                }
            }
        ]
    },
    {
        type: "group",
        gap: 4,
        items: [
            {
                type: "check",
                name: ctrlPlot,
                options: ["Plot statistics"],
                initial: statistics()
            },
            {
                type: "group",
                gap: 0,
                when: (res, dlg) => {
                    if (res[ctrlPlot]) {
                        if (running() && statistics()) {
                            ps.refresh();
                        }
                        return true;
                    }
                    return false;
                },
                items: [
                    {
                        type: "image",
                        name: "plotImage",
                        image: ps.init(1000, 200, "#ffffff", "#808080"),
                        relHeight: 5.0,
                        proportionate: true,
                        when: (res, dlg) => {
                            return res[ctrlPlot];
                        },
                        onClick: (res, dlg) => {
                            const ctrl = dlg.Control("plotImage");
                            let relH = ctrl.RelHeight();
                            relH++;
                            if (relH > 10) {
                                relH = 5;
                            }
                            ctrl.RelHeight(relH);
                        }
                    },
                    {
                        type: "group",
                        horizontal: true,
                        items: [
                            {
                                type: "label",
                                label: "        " // indent the checkboxes
                            },
                            {
                                type: "check",
                                name: ctrlPlotPopulation,
                                options: ["Population"],
                                initial: ps.plotPopulation()
                            },
                            {
                                type: "check",
                                name: ctrlPlotChanges,
                                options: ["Changes"],
                                initial: ps.plotChanges()
                            },
                            {
                                type: "check",
                                name: ctrlPlotBirths,
                                options: ["Births"],
                                initial: ps.plotBirths()
                            },
                            {
                                type: "check",
                                name: ctrlPlotDeaths,
                                options: ["Deaths"],
                                initial: ps.plotDeaths()
                            },
                        ]
                    }
                ]
            },
        ]
    },
    {
        type: "group",
        gap: 2,
        when: (res, dlg) => {
            return heatmapAvailable;
        },
        items: [
            {
                type: "check",
                name: ctrlLiveHeatmap,
                options: ["Live Heat Map"+hmtLabel],
                initial: parseBool(variable("popLiveHeatMap"))
            },
            {
                type: "image",
                name: "liveHeatmapImage",
                relWidth: 16,
                proportionate: true,
                image: imageLiveHeatMap,
                when: (res, dlg) => {
                    if (running()) {
                        updateHeatMap();
                    }
                    return res[ctrlLiveHeatmap];
                },
                onClick: (res, dlg) => {
                    const ctrl = dlg.Control("liveHeatmapImage");
                    let relW = ctrl.RelWidth();
                    relW++;
                    if (relW > 30) {
                        relW = 16;
                    }
                    ctrl.RelWidth(relW);
                }
            },
            {
                type: "group",
                horizontal: true,
                when: (res, dlg) => {
                    return res[ctrlLiveHeatmap];
                },
                items: [
                    {
                        type: "button",
                        label: "Reset",
                        onClick: (res, dlg) => {
                            const wasRunning = running();
                            heatMapDecay(9960);
                            dlg.Set(ctrlHeatmapDecay, 9960);
                            heatMap(heatMap());
                            if (wasRunning) {
                                run();
                            }
                        }
                    },
                    {
                        type: "int",
                        label: "λ:",
                        name: ctrlHeatmapDecay,
                        min: 1,
                        max: 9999,
                        spinner: true,
                        maxLen: 4,
                        initial: heatMapDecay()
                    },
                    {
                        type: "select",
                        name: ctrlHeatmapType,
                        options: heatMapTypes,
                        wrap: true,
                        when: (res, dlg) => {
                            return heatMap() === "All";
                        }
                    }
                ]
            },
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
                    ps.refresh();
                    updateHeatMap();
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
                    ps.refresh();
                    updateHeatMap();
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
                    ps.refresh();
                    updateHeatMap();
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
                    ps.refresh();
                    updateHeatMap();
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
                    ps.refresh();
                    updateHeatMap();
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
                    ps.refresh();
                    updateHeatMap();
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
                    ps.refresh();
                    updateHeatMap();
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
    },
    {
        type: "separator",
        width: 25
    },
    {
        type: "button",
        label: "Done",
        onClick: (res, dlg) => {
            dlg.Cancel();
        }
    }
];
promptDialog("Population Control", dialog);
