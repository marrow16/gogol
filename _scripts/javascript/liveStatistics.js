// turn exceptions on...
exceptions = true;

const ps = require('./plotStatistics');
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
if (!statistics()) {
    statistics(true);
}

const dlgDef = [
    {
        type: "init",
        onChange: (res, dlg) => {
            switch (res["name"]) {
                case "plotPopulation":
                    ps.plotPopulation(res["value"]);
                    ps.refresh();
                    break;
                case "plotChanges":
                    ps.plotChanges(res["value"]);
                    ps.refresh();
                    break;
                case "plotBirths":
                    ps.plotBirths(res["value"]);
                    ps.refresh();
                    break;
                case "plotDeaths":
                    ps.plotDeaths(res["value"]);
                    ps.refresh();
                    break;
            }
        }
    },
    {
        type: "image",
        name: "plotImage",
        image: ps.init(1000, 200, "#ffffff", "#808080"),
        relHeight: 5.0,
        proportionate: true,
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
                type: "check",
                name: "plotPopulation",
                options: ["Population"],
                initial: ps.plotPopulation()
            },
            {
                type: "check",
                name: "plotChanges",
                options: ["Changes"],
                initial: ps.plotChanges()
            },
            {
                type: "check",
                name: "plotBirths",
                options: ["Births"],
                initial: ps.plotBirths()
            },
            {
                type: "check",
                name: "plotDeaths",
                options: ["Deaths"],
                initial: ps.plotDeaths()
            },
        ]
    }
];
const dlg = new Dialog("Live Statistics", dlgDef);
dlg.OnTimer(250, (res, dlg) => {
    ps.update();
    dlg.Invalidate();
});
dlg.ShowWindow({width: 500, height: 140, top: true, autoSize: true});
