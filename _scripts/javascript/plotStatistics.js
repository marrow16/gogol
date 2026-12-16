let backgroundColor = new Color("#ffffff");
let borderColor = new Color("#808080");
let populationColor = new Color("#000000");
let birthsColor = new Color("#0ec80e");
let deathsColor = new Color("#ff0000");
let changesColor = new Color("#06cccc");
let plotPopulation = true;
let plotBirths = true;
let plotDeaths = true;
let plotChanges = false;
let width = 2000;
let height = 200;
let bordered = true;
let image = null;
const size = gridWidth() * gridHeight();

function init(w, h, bg, bc) {
    width = w;
    height = h;
    backgroundColor = bg;
    borderColor = bc;
    bordered = !!borderColor;
    let aw = w, ah = h;
    if (bordered) {
        aw += 2;
        ah += 2;
    }
    image = new Image(aw, ah);
    plotInitial();
    drawBorders();
    return image;
}

let lastStep = -1;
function update() {
    if (image) {
        const si = statisticsInstrument();
        if (si) {
            const last = si.Latest();
            if (last) {
                if (last.Step !== lastStep) {
                    lastStep = last.Step;
                    plotInitial();
                    drawBorders();
                }
            }
        }
    }
}

function refresh() {
    if (image) {
        plotInitial();
        drawBorders();
    }
}

function plotInitial() {
    let offset = 0;
    if (bordered) {
        offset = 1;
    }
    image.FillRect(0,0,width+offset,height+offset, backgroundColor);
    const si = statisticsInstrument();
    if (si) {
        const stats = si.Last(width);
        let lastPop = 0, lastChange = 0, lastBirth = 0, lastDeath = 0;
        var popY, changeY, birthY, deathY;
        for (const [index, stat] of stats.entries()) {
            popY = height - ((stat.Population / size) * height);
            changeY = height - ((stat.Changes / size) * height);
            birthY = height - ((stat.Births / size) * height);
            deathY = height - ((stat.Deaths / size) * height);
            if (index > 0) {
                if (plotPopulation) {
                    image.Line(index - 1 + offset, lastPop + offset, index + offset, popY + offset, populationColor);
                }
                if (plotBirths) {
                    image.Line(index - 1 + offset, lastBirth + offset, index + offset, birthY + offset, birthsColor);
                }
                if (plotDeaths) {
                    image.Line(index - 1 + offset, lastDeath + offset, index + offset, deathY + offset, deathsColor);
                }
                if (plotChanges) {
                    image.Line(index - 1 + offset, lastChange + offset, index + offset, changeY + offset, changesColor);
                }
            }
            lastPop = popY, lastChange = changeY, lastBirth = birthY, lastDeath = deathY;
        }
    }
}

function drawBorders() {
    if (bordered) {
        const aw = width+1, ah = height+1;
        image.Line(0,0,0,ah,borderColor)
            .Line(0,0,aw,0,borderColor)
            .Line(0,ah,aw,ah,borderColor)
            .Line(aw,0,aw,ah,borderColor);
    }
}

module.exports = {
    init, refresh, update,
    plotPopulation: function (on) {
        if (arguments.length > 0) {
            plotPopulation = !!on;
        }
        return plotPopulation;
    },
    plotBirths: function (on) {
        if (arguments.length > 0) {
            plotBirths = !!on;
        }
        return plotBirths;
    },
    plotDeaths: function (on) {
        if (arguments.length > 0) {
            plotDeaths = !!on;
        }
        return plotDeaths;
    },
    plotChanges: function (on) {
        if (arguments.length > 0) {
            plotChanges = !!on;
        }
        return plotChanges;
    },
};