function parseBool(value) {
    return ["true", "1", "yes", "on"].includes(
        String(value).toLowerCase()
    );
}

let backgroundColor = new Color("#ffffff");
let populationColor = new Color("#000000");
let birthsColor = new Color("#0ec80e");
let deathsColor = new Color("#ff0000");
let changesColor = new Color("#06cccc");
let plotPopulation = parseBool(variable("plotPopulation"));
let plotChanges = parseBool(variable("plotChanges"));
let plotBirths = parseBool(variable("plotBirths"));
let plotDeaths = parseBool(variable("plotDeaths"));
const width = 1000;
const height = 200;
let topMost = false;
const title = "Live Statistics";
// create the live image...
let image = new Image(width, height);
let onStep = -1;

const dialog = new Dialog(title, [
    {
        type: "init",
        onChange: (res, dlg) => {
            switch (res["name"]) {
                case "plotPopulation":
                    plotPopulation = res["value"];
                    variable("plotPopulation", plotPopulation);
                    plotInitial();
                    break;
                case "plotChanges":
                    plotChanges = res["value"];
                    variable("plotChanges", plotChanges);
                    plotInitial();
                    break;
                case "plotBirths":
                    plotBirths = res["value"];
                    variable("plotBirths", plotBirths);
                    plotInitial();
                    break;
                case "plotDeaths":
                    plotDeaths = res["value"];
                    variable("plotDeaths", plotDeaths);
                    plotInitial();
                    break;
            }
        }
    },
    {
        type: "group",
        horizontal: true,
        gap: 4,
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
        type: "image",
        name: "plotImage",
        image: image,
        relHeight: 5.0,
        proportionate: true,
        border: true,
        onClick: (res, dlg) => {
            const ctrl = dlg.Control("plotImage");
            let relH = ctrl.RelHeight();
            relH++;
            if (relH > 10) {
                relH = 5;
            }
            ctrl.RelHeight(relH);
        },
        when: (res, dlg) => {
            const step = stepCount();
            if (onStep !== step) {
                onStep = step;
                plotUpdate();
            }
            return true;
        }
    },
    {
        type: "group",
        horizontal: true,
        items: [
            {
                type: "check",
                name: "plotPopulation",
                options: ["Population"],
                initial: plotPopulation
            },
            {
                type: "check",
                name: "plotChanges",
                options: ["Changes"],
                initial: plotChanges
            },
            {
                type: "check",
                name: "plotBirths",
                options: ["Births"],
                initial: plotBirths
            },
            {
                type: "check",
                name: "plotDeaths",
                options: ["Deaths"],
                initial: plotDeaths
            },
            {
                type: "label",
                label: "   "
            },
            {
                type: "button",
                label: "Reset",
                onClick: (res, dlg) => {
                    const wasRunning = running();
                    statistics(true);
                    plotInitial();
                    if (wasRunning) {
                        run();
                    }
                }
            }
        ]
    }
]);

let last = null;

function plotInitial() {
    last = null;
    const si = statisticsInstrument();
    if (si) {
        image.FillRect(0, 0, width, height, backgroundColor);
        const size = gridWidth() * gridHeight();
        const stats = si.Last(width);
        let lastPop = 0, lastChange = 0, lastBirth = 0, lastDeath = 0;
        var popY, changeY, birthY, deathY;
        let step = -1, x = 0;
        for (const [index, stat] of stats.entries()) {
            x = index;
            popY = height - ((stat.Population / size) * height);
            changeY = height - ((stat.Changes / size) * height);
            birthY = height - ((stat.Births / size) * height);
            deathY = height - ((stat.Deaths / size) * height);
            step = stat.Step;
            if (index > 0) {
                if (plotPopulation) {
                    image.Line(index - 1, lastPop, index, popY, populationColor);
                }
                if (plotChanges) {
                    image.Line(index - 1, lastChange, index, changeY, changesColor);
                }
                if (plotBirths) {
                    image.Line(index - 1, lastBirth, index, birthY, birthsColor);
                }
                if (plotDeaths) {
                    image.Line(index - 1, lastDeath, index, deathY, deathsColor);
                }
            }
            lastPop = popY, lastChange = changeY, lastBirth = birthY, lastDeath = deathY;
        }
        last = {
            step: step,
            x: x,
            population: lastPop,
            changes: lastChange,
            births: lastBirth,
            deaths: lastDeath,
        };
    }
}

function plotUpdate() {
    if (last) {
        const si = statisticsInstrument();
        if (si) {
            const stats = si.Since(last.step, width);
            if (stats.length > 0) {
                let xs = width - (last.x + stats.length);
                if (xs < 0) {
                    image.Shift(0,0,width, height, xs, 0, backgroundColor);
                    last.x += xs;
                }
                const size = gridWidth() * gridHeight();
                let lastPop = last.population,
                    lastChange = last.changes,
                    lastBirth = last.births,
                    lastDeath = last.deaths;
                var popY, changeY, birthY, deathY;
                let step = -1;
                let x = last.x;
                for (const stat of stats) {
                    popY = height - ((stat.Population / size) * height);
                    changeY = height - ((stat.Changes / size) * height);
                    birthY = height - ((stat.Births / size) * height);
                    deathY = height - ((stat.Deaths / size) * height);
                    step = stat.Step;
                    if (plotPopulation) {
                        image.Line(x, lastPop, x + 1, popY, populationColor);
                    }
                    if (plotBirths) {
                        image.Line(x, lastBirth, x + 1, birthY, birthsColor);
                    }
                    if (plotDeaths) {
                        image.Line(x, lastDeath, x + 1, deathY, deathsColor);
                    }
                    if (plotChanges) {
                        image.Line(x, lastChange, x + 1, changeY, changesColor);
                    }
                    lastPop = popY, lastChange = changeY, lastBirth = birthY, lastDeath = deathY;
                    x++;
                }
                last = {
                    step: step,
                    x: x,
                    population: lastPop,
                    changes: lastChange,
                    births: lastBirth,
                    deaths: lastDeath,
                };
            } else if (si.Step() < last.step) {
                plotInitial();
            }
        }
    } else {
        plotInitial();
    }
}

function ShowWindow() {
    if (!statistics()) {
        // statistics is currently off - turn them on...
        statistics(true);
    }
    plotInitial();
    dialog.ShowWindow({padding: 4, top: topMost, autoSize: true, titleBar: false});
}

// is this called by require()?
if (typeof module === "undefined") {
    // not required
    exceptions = true;
    ShowWindow();
} else {
    // required - set exports...
    module.exports = {
        ShowWindow,
    };
}
