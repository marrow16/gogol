/*
    populationControl.js
    A shortcut script to display a dialog that enables manipulation of the grid population
 */
// turn exceptions on...
exceptions = true;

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
    ctrlRandomization = "randomization",
    ctrlChanges = "changes",
    ctrlAdditions = "additions",
    ctrlCull = "cull",
    ctrlAdjacents = "adjacents",
    showPruned = "show-pruned";


function initial(name, def) {
    let result = parseInt(variable(name), 10);
    if (Number.isNaN(result)) {
        result = def;
    }
    return result;
}
function updateCurrent(dlg) {
    const pop = population();
    const size = gridWidth() * gridHeight();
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
        hide: ["cancel"],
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
                    updateCurrent(dlg);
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
        label: " ",
        horizontal: true,
        items: [
            {
                // the population may have changed outside the dialog - this button enables seeing that...
                type: "button",
                label: "Update",
                onClick: function (res, dlg) {
                    dlg.Set(showPruned, false);
                    updateCurrent(dlg);
                }
            },
            {
                type: "button",
                label: "Stop",
                when: (res, dlg) => {
                    if (running()) {
                        updateCurrent(dlg);
                        dlg.Set(showPruned, false);
                        return true;
                    }
                    return false;
                },
                onClick: (res, dlg) => {
                    stop();
                    dlg.Set(showPruned, false);
                    updateCurrent(dlg);
                }
            },
            {
                type: "button",
                label: "Run",
                when: (res, dlg) => {
                    return !running();
                },
                onClick: (res, dlg) => {
                    updateCurrent(dlg);
                    dlg.Set(showPruned, false);
                    run();
                }
            },
            {
                type: "button",
                label: "Step",
                when: (res, dlg) => {
                    return !running();
                },
                onClick: (res, dlg) => {
                    step();
                    dlg.Set(showPruned, false);
                    updateCurrent(dlg);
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
                    updateCurrent(dlg);
                }
            },
            {
                type: "button",
                label: "Population",
                onClick: function (res, dlg) {
                    dlg.Set(showPruned, false);
                    randomizePopulation(res[ctrlRandomization]);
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
    }
];
promptDialog("Population Control", dialog);
